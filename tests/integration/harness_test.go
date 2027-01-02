//go:build integration

package integration

import (
	"encoding/json"
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	amqp "github.com/rabbitmq/amqp091-go"
)

// testName dipakai untuk database dan vhost. Keduanya dihapus di awal run, jadi jangan diisi nama milik dev.
const testName = "lockinspace_test"

var (
	env                                map[string]string
	gatewayURL, authURL, bookingURL    string
	rabbitURL                          string
	bookingDSN                         string // hanya untuk memundurkan jadwal booking
	schemaDSN                          func(schema string) string
	newStack                           func(dbURL func(schema string) string, rabbit string) (*stack, error)
	mailbox                            = &smtpSink{}
	webhookSecret                      = "webhook-khusus-integration-test"
	showLogs                           bool // log service hanya dicetak saat ada test yang gagal
	jwtSecret                          = "secret-khusus-integration-test-32-karakter"
)

func TestMain(m *testing.M) {
	code, err := run(m)
	if err != nil {
		fmt.Fprintln(os.Stderr, "integration test tidak bisa disiapkan:", err)
		code = 1
	}
	os.Exit(code)
}

func run(m *testing.M) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	root, err := filepath.Abs("../..")
	if err != nil {
		return 1, err
	}
	if env, err = readEnv(filepath.Join(root, ".env")); err != nil {
		return 1, err
	}
	dbURL, err := resetDatabase(ctx)
	if err != nil {
		return 1, fmt.Errorf("PostgreSQL (sudah menjalankan docker compose up -d postgres rabbitmq?): %w", err)
	}
	bookingDSN, schemaDSN = dbURL("booking"), dbURL
	if rabbitURL, err = resetVhost(ctx, testName); err != nil {
		return 1, fmt.Errorf("RabbitMQ: %w", err)
	}
	defer func() { _ = vhost(context.Background(), http.MethodDelete, testName) }()
	mailPort, err := mailbox.listen()
	if err != nil {
		return 1, err
	}
	stop, err := startServices(ctx, root, dbURL, mailPort)
	defer stop()
	if err != nil {
		return 1, err
	}
	// Bawaannya PPN mati; dinyalakan supaya perhitungan pajak tetap ikut teruji.
	if err := enablePPN(); err != nil {
		return 1, err
	}
	code := m.Run()
	if code != 0 {
		showLogs = true
	}
	return code, nil
}

// readEnv membaca .env; environment variable yang sudah ada diutamakan (misalnya di CI).
func readEnv(path string) (map[string]string, error) {
	out := map[string]string{"TEST_POSTGRES_ADDR": "127.0.0.1:5432", "TEST_RABBITMQ_ADDR": "127.0.0.1:5672", "TEST_RABBITMQ_API": "http://127.0.0.1:15672"}
	raw, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	for line := range strings.Lines(string(raw)) {
		if k, v, ok := strings.Cut(strings.TrimSpace(line), "="); ok && !strings.HasPrefix(k, "#") {
			out[k] = strings.Trim(v, `"'`)
		}
	}
	for _, kv := range os.Environ() {
		k, v, _ := strings.Cut(kv, "=")
		out[k] = v
	}
	for _, k := range []string{"POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_DB", "RABBITMQ_USER", "RABBITMQ_PASS",
		"ADMIN_SEED_EMAIL", "ADMIN_SEED_PASSWORD"} {
		if out[k] == "" {
			return nil, fmt.Errorf("%s belum diisi di .env", k)
		}
	}
	return out, nil
}

// resetDatabase membuat ulang database test. Tiap service memakai schema sendiri di dalamnya.
func resetDatabase(ctx context.Context) (func(schema string) string, error) {
	base := url.URL{Scheme: "postgres", User: url.UserPassword(env["POSTGRES_USER"], env["POSTGRES_PASSWORD"]), Host: env["TEST_POSTGRES_ADDR"]}
	at := func(db string, q url.Values) string {
		u := base
		u.Path = "/" + db
		q.Set("sslmode", "disable")
		u.RawQuery = q.Encode()
		return u.String()
	}
	if err := execAll(ctx, at(env["POSTGRES_DB"], url.Values{}),
		`DROP DATABASE IF EXISTS `+testName+` WITH (FORCE)`, `CREATE DATABASE `+testName); err != nil {
		return nil, err
	}
	if err := execAll(ctx, at(testName, url.Values{}),
		`CREATE EXTENSION btree_gist`, `CREATE SCHEMA auth`, `CREATE SCHEMA space`, `CREATE SCHEMA booking`, `CREATE SCHEMA inbox`); err != nil {
		return nil, err
	}
	return func(schema string) string { return at(testName, url.Values{"search_path": {schema + ",public"}}) }, nil
}

func execAll(ctx context.Context, dsn string, statements ...string) error {
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	for _, s := range statements {
		if _, err := conn.Exec(ctx, s); err != nil {
			return err
		}
	}
	return nil
}

func rabbitAPI(ctx context.Context, method, path, body string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, method, env["TEST_RABBITMQ_API"]+"/api/"+path, strings.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.SetBasicAuth(env["RABBITMQ_USER"], env["RABBITMQ_PASS"])
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	return res.StatusCode, res.Body.Close()
}

func vhost(ctx context.Context, method, name string) error {
	status, err := rabbitAPI(ctx, method, "vhosts/"+name, "{}")
	if err == nil && status >= 300 && !(method == http.MethodDelete && status == http.StatusNotFound) {
		err = fmt.Errorf("%s vhost: HTTP %d", method, status)
	}
	return err
}

// resetVhost memisahkan event test dari service dev, yang mendengarkan exchange bernama sama di vhost lain.
func resetVhost(ctx context.Context, name string) (string, error) {
	if err := vhost(ctx, http.MethodDelete, name); err != nil {
		return "", err
	}
	if err := vhost(ctx, http.MethodPut, name); err != nil {
		return "", err
	}
	status, err := rabbitAPI(ctx, http.MethodPut, "permissions/"+name+"/"+url.PathEscape(env["RABBITMQ_USER"]),
		`{"configure":".*","write":".*","read":".*"}`)
	if err != nil || status >= 300 {
		return "", fmt.Errorf("izin vhost: HTTP %d, %v", status, err)
	}
	u := url.URL{Scheme: "amqp", User: url.UserPassword(env["RABBITMQ_USER"], env["RABBITMQ_PASS"]), Host: env["TEST_RABBITMQ_ADDR"], Path: "/" + name}
	return u.String(), nil
}

type process struct {
	name, url string
	cmd       *exec.Cmd
	log       *bytes.Buffer
}

var serviceNames = []string{"auth-service", "space-service", "booking-service", "inbox-service", "payment-mock-service", "api-gateway"}

// stack adalah keenam service dengan database, vhost, dan port sendiri.
type stack struct {
	base    map[string]string // alamat tiap service
	environ func(name string) []string
	bin     func(name string) string
	root    string
	running []*process
}

func (s *stack) start(ctx context.Context, names ...string) error {
	from := len(s.running)
	for _, n := range names {
		p := &process{name: n, url: s.base[n], cmd: exec.Command(s.bin(n)), log: &bytes.Buffer{}}
		p.cmd.Stdout, p.cmd.Stderr = p.log, p.log
		p.cmd.Env = s.environ(n)
		if err := p.cmd.Start(); err != nil {
			return err
		}
		s.running = append(s.running, p)
	}
	for _, p := range s.running[from:] {
		if err := waitHealthy(ctx, p); err != nil {
			return err
		}
	}
	return nil
}

func (s *stack) stop() {
	for _, p := range s.running {
		_ = p.cmd.Process.Kill()
		_ = p.cmd.Wait()
		if showLogs {
			fmt.Fprintf(os.Stderr, "--- %s\n%s", p.name, p.log)
		}
	}
	s.running = nil
}

// seed menjalankan "server seed" seperti make seed.
func (s *stack) seed(service, file string) error {
	cmd := exec.Command(s.bin(service), "seed")
	cmd.Env = append(s.environ(service), "SEED_FILE="+filepath.Join(s.root, "docs", "seed", file))
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("seed %s: %w\n%s", service, err, out)
	}
	return nil
}

func startServices(ctx context.Context, root string, dbURL func(string) string, mailPort string) (stop func(), err error) {
	dir, err := os.MkdirTemp("", "lockinspace-it-")
	if err != nil {
		return func() {}, err
	}
	stop = func() { _ = os.RemoveAll(dir) }

	// Data zona waktu diambil dari instalasi Go, karena Windows tidak menyediakannya untuk binary.
	goroot, err := exec.CommandContext(ctx, "go", "env", "GOROOT").Output()
	if err != nil {
		return stop, err
	}
	zoneinfo := filepath.Join(strings.TrimSpace(string(goroot)), "lib", "time", "zoneinfo.zip")

	var wg sync.WaitGroup
	errs := make([]error, len(serviceNames))
	bin := func(n string) string {
		if runtime.GOOS == "windows" {
			n += ".exe"
		}
		return filepath.Join(dir, n)
	}
	for i, n := range serviceNames {
		wg.Go(func() {
			src := filepath.Join(root, "services", n)
			target := "."
			if _, err := os.Stat(filepath.Join(src, "cmd")); err == nil {
				target = "./cmd"
			}
			cmd := exec.CommandContext(ctx, "go", "build", "-o", bin(n), target)
			cmd.Dir = src
			if out, err := cmd.CombinedOutput(); err != nil {
				errs[i] = fmt.Errorf("build %s: %w\n%s", n, err, out)
			}
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return stop, err
	}

	newStack = func(dbURL func(string) string, rabbit string) (*stack, error) {
		ports, base := map[string]string{}, map[string]string{}
		for _, n := range serviceNames {
			port, err := freePort()
			if err != nil {
				return nil, err
			}
			ports[n], base[n] = port, "http://127.0.0.1:"+port
		}
		pay, gateway := base["payment-mock-service"], base["api-gateway"]
		common := map[string]string{
			"HOST": "127.0.0.1", "APP_ENV": "development", "KYC_AUTO_VERIFY": "false", "LOG_LEVEL": "info", "JWT_SECRET": jwtSecret, "RABBITMQ_URL": rabbit,
			"PAYMENT_WEBHOOK_SECRET": webhookSecret, "AUTH_SERVICE_URL": base["auth-service"], "SPACE_SERVICE_URL": base["space-service"],
			"BOOKING_SERVICE_URL": base["booking-service"], "INBOX_SERVICE_URL": base["inbox-service"],
			"APP_COUNTRY":         "ID", "APP_DEPLOYMENT_MODE": "global", // test-nya memakai akun dari tiga negara
			"TRUST_PROXY_HEADERS": "true", // getFrom meniru proxy; tanpa header, 127.0.0.1 dianggap Indonesia
			"PAYMENT_GATEWAY_URL": pay, "PUBLIC_PAYMENT_URL": pay, "PUBLIC_API_URL": gateway + "/api/v1", "PUBLIC_APP_URL": "http://app.test",
			"ZONEINFO": zoneinfo, "LOG_DIR": filepath.Join(dir, "logs"),
		}
		own := map[string]map[string]string{
			"auth-service": {
				"DATABASE_URL": dbURL("auth"), "JWT_EXPIRES_IN": "1h", "JWT_REFRESH_EXPIRES_IN": "24h",
				"ADMIN_SEED_EMAIL": env["ADMIN_SEED_EMAIL"], "ADMIN_SEED_PASSWORD": env["ADMIN_SEED_PASSWORD"],
				"ADMIN_USERNAME": env["ADMIN_USERNAME"], "ADMIN_PASSWORD": env["ADMIN_PASSWORD"],
				"MAIL_HOST": "127.0.0.1", "MAIL_PORT": mailPort, "MAIL_ENCRYPTION": "none",
				"MAIL_FROM_ADDRESS": "no-reply@test.local", "MAIL_FROM_NAME": "LockinSpace Test", "UPLOAD_DIR": dir, "KYC_DIR": filepath.Join(dir, "kyc"),
				"KTP_ENCRYPTION_KEY": strings.Repeat("5a", 32), "NIK_HASH_PEPPER": "integration-test-pepper-0123456789abcdef",
			},
			"space-service":   {"DATABASE_URL": dbURL("space"), "UPLOAD_DIR": dir},
			"booking-service": {"DATABASE_URL": dbURL("booking"), "BOOKING_HOLD_MINUTES": "15", "EVIDENCE_DIR": filepath.Join(dir, "evidence"), "PAYOUT_AUTO_TRANSFER": "false"},
			"inbox-service":   {"DATABASE_URL": dbURL("inbox")},
			"api-gateway":     {"ALLOWED_ORIGINS": "http://app.test", "RATE_LIMIT_PER_MINUTE": "100000"},
		}
		environ := func(n string) []string {
			out := []string{"PORT=" + ports[n], "SYSTEMROOT=" + os.Getenv("SYSTEMROOT"), "TEMP=" + dir, "TMP=" + dir}
			for _, vars := range []map[string]string{common, own[n]} {
				for k, v := range vars {
					out = append(out, k+"="+v)
				}
			}
			return out
		}
		return &stack{base: base, environ: environ, bin: bin, root: root}, nil
	}
	main, err := newStack(dbURL, rabbitURL)
	if err != nil {
		return stop, err
	}
	stop = func() {
		main.stop()
		_ = os.RemoveAll(dir)
	}
	if err := main.start(ctx, serviceNames...); err != nil {
		return stop, err
	}
	gatewayURL, authURL, bookingURL = main.base["api-gateway"], main.base["auth-service"], main.base["booking-service"]
	return stop, nil
}

func waitHealthy(ctx context.Context, p *process) error {
	for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline) && ctx.Err() == nil; time.Sleep(100 * time.Millisecond) {
		if res, err := http.Get(p.url + "/health"); err == nil {
			_ = res.Body.Close()
			if res.StatusCode == http.StatusOK {
				return nil
			}
		}
	}
	_ = p.cmd.Process.Kill()
	_ = p.cmd.Wait() // log baru aman dibaca setelah prosesnya selesai
	return fmt.Errorf("%s tidak siap:\n%s", p.name, p.log)
}

func freePort() (string, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	defer l.Close()
	_, port, err := net.SplitHostPort(l.Addr().String())
	return port, err
}

// bindQueue membuat queue sementara yang menerima satu jenis event.
func bindQueue(t *testing.T, event string) <-chan amqp.Delivery {
	t.Helper()
	conn, err := amqp.Dial(rabbitURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	if err := ch.ExchangeDeclare("lockinspace.events", amqp.ExchangeTopic, true, false, false, false, nil); err != nil {
		t.Fatal(err)
	}
	q, err := ch.QueueDeclare("", false, true, true, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := ch.QueueBind(q.Name, event, "lockinspace.events", false, nil); err != nil {
		t.Fatal(err)
	}
	msgs, err := ch.Consume(q.Name, "", true, true, false, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	return msgs
}

// smtpSink adalah server SMTP minimal yang menyimpan email di memori.
type smtpSink struct {
	mu    sync.Mutex
	mails []email
}

type email struct{ to, body string }

func (s *smtpSink) listen() (port string, err error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go s.serve(conn)
		}
	}()
	_, port, err = net.SplitHostPort(l.Addr().String())
	return port, err
}

func (s *smtpSink) serve(conn net.Conn) {
	defer conn.Close()
	say := func(line string) { _, _ = io.WriteString(conn, line+"\r\n") }
	r, to := bufio.NewReader(conn), ""
	say("220 test")
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		switch cmd := strings.ToUpper(line); {
		case strings.HasPrefix(cmd, "RCPT TO:"):
			to = strings.Trim(strings.TrimSpace(line[len("RCPT TO:"):]), "<>")
			say("250 ok")
		case strings.HasPrefix(cmd, "DATA"):
			say("354 kirim")
			var body strings.Builder
			for {
				line, err := r.ReadString('\n')
				if err != nil {
					return
				}
				if line == ".\r\n" {
					break
				}
				body.WriteString(line)
			}
			s.mu.Lock()
			s.mails = append(s.mails, email{to, body.String()})
			s.mu.Unlock()
			say("250 ok")
		case strings.HasPrefix(cmd, "QUIT"):
			say("221 bye")
			return
		default:
			say("250 ok")
		}
	}
}

// wait menunggu email untuk alamat tertentu yang isinya memuat text.
func (s *smtpSink) wait(t *testing.T, to, text string) string {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		s.mu.Lock()
		for _, m := range s.mails {
			if strings.EqualFold(m.to, to) && strings.Contains(m.body, text) {
				s.mu.Unlock()
				return m.body
			}
		}
		s.mu.Unlock()
	}
	t.Fatalf("email untuk %s yang memuat %q tidak datang", to, text)
	return ""
}

func enablePPN() error {
	_, e, err := send(http.MethodPost, gatewayURL+"/api/v1/auth/admin/login", "", map[string]string{"identifier": env["ADMIN_SEED_EMAIL"], "password": env["ADMIN_SEED_PASSWORD"]})
	if err != nil {
		return err
	}
	var admin account
	if err := json.Unmarshal(e.Data, &admin); err != nil {
		return err
	}
	status, _, err := send(http.MethodPut, gatewayURL+"/api/v1/admin/tax/ppn", admin.Token, map[string]bool{"enabled": true})
	if err == nil && status != http.StatusOK {
		err = fmt.Errorf("menyalakan PPN dijawab %d", status)
	}
	return err
}

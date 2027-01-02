// Command payment-mock-service mensimulasikan payment gateway pihak ke-3. HANYA untuk development.
package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"lockinspace/payment-mock-service/internal/logger"
)

//go:embed templates/checkout.html
var templateFS embed.FS

const signatureHeader = "X-Webhook-Signature"

// Charge adalah tagihan. Disimpan di memori: hilang saat service restart.
type Charge struct {
	Ref         string `json:"payment_ref"`
	BookingID   string `json:"booking_id"`
	Description string `json:"description"`
	Amount      int64  `json:"amount"`
	Currency    string `json:"currency"`
	ReturnURL   string `json:"return_url"`
	Status      string `json:"status"` // PENDING, PAID, FAILED
	Method      string `json:"method"` // qris, va, card, atau kosong: dipilih di halaman checkout
	Kind        string `json:"kind"`   // "topup": hasilnya dikirim ke auth-service, bukan booking-service
}

// MethodName untuk ditampilkan.
func (c Charge) MethodName() string {
	return map[string]string{"qris": "QRIS", "va": "Virtual Account", "card": "Kartu kredit"}[c.Method]
}

// VANumber dan QR hanya hiasan simulasi, diturunkan dari Ref supaya tetap sama saat halaman dimuat ulang.
func (c Charge) VANumber() string {
	sum := sha256.Sum256([]byte(c.Ref))
	return fmt.Sprintf("8808 %04d %04d %04d", binary.BigEndian.Uint16(sum[0:])%10000, binary.BigEndian.Uint16(sum[2:])%10000, binary.BigEndian.Uint16(sum[4:])%10000)
}

// Dot adalah satu kotak hitam pada QR palsu berukuran 21x21.
type Dot struct{ X, Y int }

func (c Charge) QRDots() (dots []Dot) {
	sum := sha256.Sum256([]byte(c.Ref))
	for y := range 21 {
		for x := range 21 {
			if finder := (x < 7 || x > 13) && y < 7 || x < 7 && y > 13; finder {
				dx, dy := x%14, y%14
				if dx == 0 || dx == 6 || dy == 0 || dy == 6 || dx > 1 && dx < 5 && dy > 1 && dy < 5 {
					dots = append(dots, Dot{x, y})
				}
			} else if i := y*21 + x; sum[i/8%len(sum)]>>(i%8)&1 == 1 {
				dots = append(dots, Dot{x, y})
			}
		}
	}
	return dots
}

var symbols = map[string]string{"IDR": "Rp", "AUD": "A$", "JPY": "¥", "MYR": "RM", "SGD": "S$"}

func (c Charge) AmountText() string {
	s := strconv.FormatInt(c.Amount, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	return symbols[c.Currency] + s
}

type server struct {
	mu         sync.Mutex
	charges    map[string]*Charge
	refunds    map[string]int64 // booking_id -> nominal yang dikembalikan ke kartu
	secret     []byte
	bookingURL string
	authURL    string // deposit saldo dikabarkan ke auth-service
	tmpl       *template.Template
	client     *http.Client
}

func main() {
	logger.Setup("payment-mock-service")
	// Deployment dengan payment gateway sungguhan tetap memakai docker-compose yang sama; di sana service ini hanya menjawab /health.
	if p := os.Getenv("PAYMENT_PROVIDER"); p != "" && p != "dummy" {
		slog.Info("simulasi pembayaran nonaktif", "penyedia", p)
		listen(http.NewServeMux())
		return
	}
	// Siapa pun yang membuka halaman ini bisa menandai tagihan lunas, jadi tidak boleh hidup di production.
	if mustEnv("APP_ENV") == "production" {
		slog.Error("payment-mock-service hanya untuk development; sambungkan payment gateway sungguhan untuk production")
		os.Exit(1)
	}
	s := &server{
		charges:    map[string]*Charge{},
		refunds:    map[string]int64{},
		secret:     []byte(mustEnv("PAYMENT_WEBHOOK_SECRET")),
		bookingURL: strings.TrimRight(mustEnv("BOOKING_SERVICE_URL"), "/"),
		authURL:    strings.TrimRight(os.Getenv("AUTH_SERVICE_URL"), "/"),
		tmpl:       template.Must(template.ParseFS(templateFS, "templates/checkout.html")),
		client:     &http.Client{Timeout: 10 * time.Second},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/charges", s.createCharge)
	mux.HandleFunc("POST /api/v1/refunds", s.refund)
	mux.HandleFunc("GET /checkout/{ref}", s.checkout)
	mux.HandleFunc("POST /checkout/{ref}", s.complete)
	listen(mux)
}

func listen(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "payment-mock-service"})
	})
	srv := &http.Server{Addr: os.Getenv("HOST") + ":" + mustEnv("PORT"), Handler: logger.HTTP(secure(mux)), ReadHeaderTimeout: 5 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		_ = srv.Shutdown(sctx)
	}()
	slog.Info("payment-mock-service listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		slog.Error(err.Error())
		os.Exit(1)
	}
}

// createCharge dipanggil booking-service (server-to-server), body ditandatangani HMAC.
func (s *server) createCharge(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_BODY", "Body tidak terbaca")
		return
	}
	if !hmac.Equal([]byte(r.Header.Get(signatureHeader)), []byte(s.sign(body))) {
		writeError(w, http.StatusUnauthorized, "INVALID_SIGNATURE", "Signature tidak valid")
		return
	}
	var c Charge
	if err := json.Unmarshal(body, &c); err != nil || c.BookingID == "" || c.Amount <= 0 || symbols[c.Currency] == "" {
		writeError(w, http.StatusBadRequest, "INVALID_BODY", "booking_id, amount, dan currency wajib diisi")
		return
	}
	c.Ref, c.Status = "PAY-"+rand.Text(), "PENDING"
	s.mu.Lock()
	s.charges[c.Ref] = &c
	s.mu.Unlock()
	writeJSON(w, http.StatusCreated, map[string]any{
		"success": true, "message": "Tagihan dibuat", "error": nil,
		"data": map[string]string{"payment_ref": c.Ref, "checkout_path": "/checkout/" + c.Ref},
	})
}

// refund mensimulasikan pembatalan transaksi kartu kredit. Satu booking hanya dikembalikan sekali.
func (s *server) refund(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_BODY", "Body tidak terbaca")
		return
	}
	if !hmac.Equal([]byte(r.Header.Get(signatureHeader)), []byte(s.sign(body))) {
		writeError(w, http.StatusUnauthorized, "INVALID_SIGNATURE", "Signature tidak valid")
		return
	}
	var in struct {
		BookingID string `json:"booking_id"`
		RefundID  string `json:"refund_id"`
		Amount    int64  `json:"amount"`
	}
	if err := json.Unmarshal(body, &in); err != nil || in.BookingID == "" || in.Amount <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_BODY", "booking_id dan amount wajib diisi")
		return
	}
	s.mu.Lock()
	_, done := s.refunds[in.BookingID+in.RefundID]
	if !done {
		s.refunds[in.BookingID+in.RefundID] = in.Amount
	}
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Dikembalikan ke kartu", "error": nil, "data": map[string]bool{"refunded": !done}})
}

func (s *server) checkout(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	c, ok := s.charges[r.PathValue("ref")]
	var view Charge
	if ok {
		view = *c
	}
	s.mu.Unlock()
	if !ok {
		http.Error(w, "Tagihan tidak ditemukan. Kembali ke LockinSpace dan buat booking baru.", http.StatusNotFound)
		return
	}
	// Tagihan tanpa metode: customer memilih di sini lewat ?method=.
	if m := r.URL.Query().Get("method"); view.Method == "" && (Charge{Method: m}).MethodName() != "" {
		view.Method = m
	}
	s.render(w, http.StatusOK, view, "")
}

// complete memproses tombol simulasi. Status baru dianggap final setelah booking-service menerima webhook.
func (s *server) complete(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	status := map[string]string{"success": "PAID", "failure": "FAILED"}[r.FormValue("result")]
	if status == "" {
		http.Error(w, "result harus success atau failure", http.StatusBadRequest)
		return
	}
	// Lock ditahan selama webhook agar klik ganda tidak mengirim dua hasil berbeda. Cukup untuk mock.
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.charges[r.PathValue("ref")]
	if !ok {
		http.Error(w, "Tagihan tidak ditemukan", http.StatusNotFound)
		return
	}
	if c.Status == "PENDING" {
		if err := s.sendWebhook(r.Context(), *c, status); err != nil {
			logger.Note(w, "webhook "+c.Ref+" gagal: "+err.Error())
			s.render(w, http.StatusBadGateway, *c, "Pembayaran tidak bisa diterima. Batas waktu bayar mungkin sudah lewat, atau layanannya sedang tidak aktif.")
			return
		}
		c.Status = status
		if m := r.FormValue("method"); c.Method == "" && (Charge{Method: m}).MethodName() != "" {
			c.Method = m
		}
	}
	http.Redirect(w, r, "/checkout/"+c.Ref, http.StatusSeeOther)
}

func (s *server) sendWebhook(ctx context.Context, c Charge, status string) error {
	body, err := json.Marshal(map[string]any{
		"payment_ref": c.Ref, "booking_id": c.BookingID, "amount": c.Amount, "currency": c.Currency, "status": status,
	})
	if err != nil {
		return err
	}
	target := s.bookingURL + "/internal/webhooks/payment"
	if c.Kind == "topup" {
		target = s.authURL + "/internal/webhooks/topup"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(signatureHeader, s.sign(body))
	res, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("penerima webhook membalas %s", res.Status)
	}
	return nil
}

// secure memasang security header. Halaman checkout hanya memuat Tailwind dari CDN, dan tidak boleh ditampilkan di dalam iframe situs lain.
func secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for k, v := range map[string]string{
			"X-Content-Type-Options": "nosniff", "X-Frame-Options": "DENY", "Referrer-Policy": "strict-origin-when-cross-origin",
			"Permissions-Policy":      "geolocation=(self), camera=(self), microphone=()",
			"Content-Security-Policy": "default-src 'none'; script-src https://cdn.jsdelivr.net; style-src 'unsafe-inline'; img-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'",
		} {
			w.Header().Set(k, v)
		}
		next.ServeHTTP(w, r)
	})
}

func (s *server) sign(body []byte) string {
	m := hmac.New(sha256.New, s.secret)
	m.Write(body)
	return hex.EncodeToString(m.Sum(nil))
}

func (s *server) render(w http.ResponseWriter, status int, c Charge, errMsg string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := s.tmpl.Execute(w, map[string]any{"Charge": c, "Error": errMsg}); err != nil {
		slog.Error("render checkout", "err", err)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	logger.Note(w, code+": "+msg)
	writeJSON(w, status, map[string]any{"success": false, "message": msg, "data": nil, "error": map[string]string{"code": code}})
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		slog.Error("environment variable wajib diisi", "key", key)
		os.Exit(1)
	}
	return v
}

package logger

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func lines(t *testing.T, raw []byte) (out []map[string]any) {
	t.Helper()
	for s := bufio.NewScanner(bytes.NewReader(raw)); s.Scan(); {
		var m map[string]any
		if err := json.Unmarshal(s.Bytes(), &m); err != nil {
			t.Fatalf("bukan JSON: %s", s.Text())
		}
		out = append(out, m)
	}
	return out
}

func TestMenulisJSONKeFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "logs") // foldernya belum ada
	f, err := openFile(dir, "uji")
	if err != nil {
		t.Fatal(err)
	}
	l := New(f, "uji", slog.LevelInfo)
	l.Info("satu")
	l.Warn("dua")
	l.Error("tiga", "err", errors.New("koneksi putus"))
	l.Debug("tidak ditulis")
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "uji.log"))
	if err != nil {
		t.Fatal(err)
	}
	got := lines(t, raw)
	if len(got) != 3 {
		t.Fatalf("%d baris, seharusnya 3", len(got))
	}
	for i, level := range []string{"INFO", "WARN", "ERROR"} {
		if got[i]["level"] != level || got[i]["service"] != "uji" || got[i]["time"] == nil {
			t.Errorf("baris %d: %v", i, got[i])
		}
	}
	if got[2]["error"] != "koneksi putus" {
		t.Errorf("error: %v", got[2]["error"])
	}
}

func TestDataSensitifTidakTertulis(t *testing.T) {
	const jwt = "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIn0.abc_DEF-123"
	var buf bytes.Buffer
	l := New(&buf, "uji", slog.LevelInfo)
	header := http.Header{"Authorization": {"Bearer RAHASIA"}, "Cookie": {"lockinspace.token=RAHASIA"}}
	l.Error("gagal dengan password=RAHASIA dan "+jwt, "password", "RAHASIA", "password_hash", "RAHASIA", "Authorization", "RAHASIA",
		"access_token", "RAHASIA", "jwt", "RAHASIA", "Set-Cookie", "RAHASIA", "code", "RAHASIA", "headers", header,
		"error", errors.New(`Get "https://a.test/feed.ics?token=RAHASIA&x=1": body {"password":"RAHASIA","new_password": "RAHASIA"}, Authorization: Bearer RAHASIA`),
		"dsn", "postgres://user:RAHASIA@db:5432/auth", "input", struct{ Password string }{"RAHASIA"},
		slog.Group("data", "secret", "RAHASIA"), "penerima", "budi.santoso@contoh.test", "nomor", "+6281234567890")
	got := buf.String()
	for _, leak := range []string{"RAHASIA", jwt, "budi.santoso", "81234567890"} {
		if strings.Contains(got, leak) {
			t.Errorf("%q bocor: %s", leak, got)
		}
	}
	entry := lines(t, buf.Bytes())[0]
	for _, keep := range []string{"https://a.test/feed.ics", "x=1"} {
		if !strings.Contains(entry["error"].(string), keep) {
			t.Errorf("%q ikut hilang: %v", keep, entry["error"])
		}
	}
}

func capture(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(New(&buf, "uji", slog.LevelInfo))
	t.Cleanup(func() { slog.SetDefault(old) })
	return &buf
}

func TestRequestGagalDicatat(t *testing.T) {
	buf := capture(t)
	h := HTTP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		SetUser(w, "u1")
		switch r.URL.Path {
		case "/ok":
			_, _ = w.Write([]byte("ok"))
		case "/tolak":
			Note(w, "VALIDATION: judul wajib")
			Note(w, "kalah dari yang pertama")
			w.WriteHeader(http.StatusBadRequest)
		case "/rusak":
			w.WriteHeader(http.StatusInternalServerError)
		case "/panic":
			panic("indeks di luar batas")
		}
	}))
	do := func(path string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, path+"?token=RAHASIA", nil)
		r.Header.Set("X-Request-Id", "permintaan-1")
		r.Header.Set("X-Forwarded-For", "203.0.113.9")
		r.Header.Set("Authorization", "Bearer RAHASIA")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	for _, p := range []string{"/ok", "/tolak", "/rusak"} {
		do(p)
	}
	w := do("/panic")
	if w.Code != 500 || !strings.Contains(w.Body.String(), `"INTERNAL"`) || strings.Contains(w.Body.String(), "indeks") {
		t.Errorf("jawaban panic: %d %s", w.Code, w.Body)
	}
	if strings.Contains(buf.String(), "RAHASIA") {
		t.Error("query atau header ikut tertulis")
	}
	got := lines(t, buf.Bytes())
	if len(got) != 3 {
		t.Fatalf("%d baris, seharusnya 3 (yang berhasil tidak dicatat service)", len(got))
	}
	for i, want := range []struct {
		level, path, err string
		status           float64
	}{{"WARN", "/tolak", "VALIDATION: judul wajib", 400}, {"ERROR", "/rusak", "", 500}, {"ERROR", "/panic", "panic: indeks di luar batas", 500}} {
		e := got[i]
		cause, _ := e["error"].(string)
		if e["level"] != want.level || e["path"] != want.path || e["status"] != want.status || cause != want.err ||
			e["request_id"] != "permintaan-1" || e["method"] != "POST" || e["user_id"] != "u1" || e["ip"] != "203.0.113.9" || e["latency_ms"] == nil {
			t.Errorf("baris %d: %v", i, e)
		}
	}
	if stack, _ := got[2]["stack"].(string); !strings.Contains(stack, "logger_test.go") {
		t.Error("stack trace tidak ada")
	}
}

func TestGatewayTidakMencatatDuaKali(t *testing.T) {
	buf := capture(t)
	var seen string
	service := HTTP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.Header.Get("X-Request-Id")
		if r.URL.Path == "/gagal" {
			w.WriteHeader(http.StatusConflict)
		}
	}))
	edge := Edge(service, RemoteIP)
	for _, p := range []string{"/gagal", "/berhasil", "/health"} {
		r := httptest.NewRequest(http.MethodGet, p, nil)
		r.Header.Set("X-Request-Id", "karangan-klien")
		w := httptest.NewRecorder()
		edge.ServeHTTP(w, r)
		if seen == "karangan-klien" || w.Header().Get("X-Request-Id") != seen {
			t.Errorf("request_id %q, jawaban %q", seen, w.Header().Get("X-Request-Id"))
		}
		if w.Header().Get(loggedHeader) != "" {
			t.Error("header internal sampai ke klien")
		}
	}
	got := lines(t, buf.Bytes())
	if len(got) != 2 || got[0]["path"] != "/gagal" || got[1]["path"] != "/berhasil" || got[1]["level"] != "INFO" {
		t.Errorf("seharusnya satu baris per request, tanpa /health: %v", got)
	}
}

func TestLoggerSamaDiSemuaService(t *testing.T) {
	for _, file := range []string{"logger.go", "http.go"} {
		mine, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, service := range []string{"api-gateway", "space-service", "booking-service", "payment-mock-service"} {
			other, err := os.ReadFile(filepath.Join("..", "..", "..", service, "internal", "logger", file))
			if err != nil || !bytes.Equal(mine, other) {
				t.Errorf("%s di %s berbeda (%v)", file, service, err)
			}
		}
	}
}

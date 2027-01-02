package logger

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"regexp"
	"runtime/debug"
	"strings"
	"time"
)

const (
	requestIDHeader = "X-Request-Id"
	// loggedHeader memberi tahu gateway bahwa service sudah mencatat request yang gagal, supaya tidak tercatat dua kali.
	loggedHeader = "X-Request-Logged"
)

var validID = regexp.MustCompile(`^[A-Za-z0-9-]{8,64}$`)

// HTTP mencatat request yang gagal (4xx dan 5xx) serta panic di sebuah service. Path dicatat tanpa query,
// karena query bisa berisi token kalender atau kode login.
func HTTP(next http.Handler) http.Handler {
	return handler{next: next, ip: forwardedIP}
}

// Edge dipakai gateway: membuat request_id untuk diteruskan ke service, dan juga mencatat request yang berhasil.
func Edge(next http.Handler, ip func(*http.Request) string) http.Handler {
	return handler{next: next, ip: ip, edge: true}
}

type handler struct {
	next http.Handler
	ip   func(*http.Request) string
	edge bool
}

func (h handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rec := &recorder{ResponseWriter: w, edge: h.edge}
	start, method, path, ip := time.Now(), r.Method, r.URL.Path, h.ip(r)
	id := r.Header.Get(requestIDHeader)
	if h.edge || !validID.MatchString(id) {
		id = rand.Text()
		r.Header.Set(requestIDHeader, id)
	}
	if h.edge {
		w.Header().Set(requestIDHeader, id)
	}
	defer func() {
		var stack string
		p := recover()
		if p == http.ErrAbortHandler { // Cara net/http memutus koneksi, bukan kerusakan.
			panic(p)
		}
		if p != nil {
			rec.err, stack = fmt.Sprintf("panic: %v", p), string(debug.Stack())
			if rec.status == 0 {
				rec.Header().Set("Content-Type", "application/json")
				rec.WriteHeader(http.StatusInternalServerError)
				_, _ = rec.Write([]byte(`{"success":false,"message":"Terjadi kesalahan di server, coba lagi","data":null,"error":{"code":"INTERNAL"}}`))
			}
		}
		if rec.status == 0 {
			rec.status = http.StatusOK
		}
		level, msg := slog.LevelInfo, "request"
		switch {
		case p != nil:
			level, msg = slog.LevelError, "panic"
		case rec.logged:
			return
		case rec.status >= 500 && r.Context().Err() != nil: // Pengunjung menutup halaman sebelum dijawab.
			level, msg = slog.LevelWarn, "request dibatalkan"
		case rec.status >= 500:
			level, msg = slog.LevelError, "request gagal"
		case rec.status >= 400:
			level, msg = slog.LevelWarn, "request ditolak"
		case !h.edge || path == "/health":
			return
		}
		attrs := []slog.Attr{
			slog.String("request_id", id), slog.String("method", method), slog.String("path", path[:min(len(path), 300)]),
			slog.Int("status", rec.status), slog.Int64("latency_ms", time.Since(start).Milliseconds()), slog.String("ip", ip),
		}
		for k, v := range map[string]string{"user_id": rec.userID, "error": rec.err, "stack": stack} {
			if v != "" {
				attrs = append(attrs, slog.String(k, v))
			}
		}
		slog.LogAttrs(context.WithoutCancel(r.Context()), level, msg, attrs...)
	}()
	h.next.ServeHTTP(rec, r)
}

// recorder menyimpan status jawaban serta user dan penyebab gagal yang diisi handler.
type recorder struct {
	http.ResponseWriter
	edge, logged bool
	status       int
	userID, err  string
}

func (w *recorder) WriteHeader(status int) {
	if w.status == 0 && status >= 200 {
		w.status = status
		if w.edge {
			w.logged = w.Header().Get(loggedHeader) != ""
			w.Header().Del(loggedHeader)
		} else if status >= 400 {
			w.Header().Set(loggedHeader, "1")
		}
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *recorder) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

func (w *recorder) Flush() { _ = http.NewResponseController(w.ResponseWriter).Flush() }

func (w *recorder) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func find(w http.ResponseWriter) *recorder {
	for {
		if r, ok := w.(*recorder); ok {
			return r
		}
		u, ok := w.(interface{ Unwrap() http.ResponseWriter })
		if !ok {
			return nil
		}
		w = u.Unwrap()
	}
}

// Note menyimpan penyebab gagal untuk baris log request ini. Yang pertama dipertahankan, karena paling dekat dengan sumbernya.
func Note(w http.ResponseWriter, cause string) {
	if r := find(w); r != nil && r.err == "" {
		r.err = cause
	}
}

// SetUser mencantumkan user yang login di baris log request ini.
func SetUser(w http.ResponseWriter, id string) {
	if r := find(w); r != nil {
		r.userID = id
	}
}

// RemoteIP adalah alamat yang terhubung langsung.
func RemoteIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// forwardedIP membaca alamat pengunjung yang diteruskan gateway.
func forwardedIP(r *http.Request) string {
	hops := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	if ip, err := netip.ParseAddr(strings.TrimSpace(hops[len(hops)-1])); err == nil {
		return ip.String()
	}
	return RemoteIP(r)
}

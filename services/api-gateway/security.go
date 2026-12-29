package main

import (
	"crypto/hmac"
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/netip"
	"net/url"
	"strings"
)

// tokenCookie dibuat auth-service saat login. HttpOnly, jadi skrip di halaman tidak bisa membacanya.
const tokenCookie = "lockinspace.token"

// Nama cookie dan header browser yang dikenali, sama dengan handlers/codes.go di auth-service.
const (
	deviceCookie = "lockinspace.device"
	deviceHeader = "X-Device-Token"
)

// parseOrigins membaca ALLOWED_ORIGINS. Wildcard ditolak, karena cookie login ikut terkirim ke origin yang diizinkan.
func parseOrigins(raw string, production bool) ([]string, error) {
	var out []string
	for s := range strings.SplitSeq(raw, ",") {
		s = strings.TrimRight(strings.TrimSpace(s), "/")
		if s == "" {
			continue
		}
		u, err := url.Parse(s)
		if err != nil || u.Host == "" || u.Path != "" || strings.Contains(s, "*") || (u.Scheme != "https" && u.Scheme != "http") {
			return nil, fmt.Errorf("ALLOWED_ORIGINS harus daftar origin lengkap tanpa wildcard, contoh https://lockinspace.com")
		}
		if production && u.Scheme != "https" {
			return nil, fmt.Errorf("ALLOWED_ORIGINS wajib https saat APP_ENV=production")
		}
		out = append(out, s)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("environment variable wajib diisi: ALLOWED_ORIGINS")
	}
	return out, nil
}

// checkOrigin menahan CSRF. Browser selalu mengirim Origin untuk request yang mengubah data, jadi origin asing ditolak,
// dan cookie login tanpa Origin juga ditolak. Klien non-browser memakai header Authorization, bukan cookie.
func checkOrigin(origins []string) func(http.Handler) http.Handler {
	allowed := map[string]bool{}
	for _, o := range origins {
		allowed[o] = true
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			_, err := r.Cookie(tokenCookie)
			cookieOnly := err == nil && r.Header.Get("Authorization") == ""
			switch {
			case r.Method == http.MethodGet, r.Method == http.MethodHead, r.Method == http.MethodOptions, isOAuthCallback(r.URL.Path):
			case origin != "" && !allowed[origin], origin == "" && cookieOnly:
				writeError(w, http.StatusForbidden, "FORBIDDEN", "Request ini tidak berasal dari situs LockinSpace")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// isOAuthCallback: Apple mengirim hasil login sebagai form POST dari domainnya sendiri. Yang menjaganya adalah state bertanda tangan.
func isOAuthCallback(path string) bool {
	return path == "/api/v1/auth/oauth/apple/callback" || path == "/api/v1/auth/oauth/google/callback"
}

// cookies menghapus cookie login yang sudah tidak berlaku. Atributnya harus sama dengan saat dibuat auth-service.
type cookies struct {
	domain string
	secure bool
}

func (c cookies) clear(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: tokenCookie, Path: "/", Domain: c.domain, MaxAge: -1, HttpOnly: true, Secure: c.secure, SameSite: http.SameSiteLaxMode})
}

// securityHeaders memasang header di semua jawaban, termasuk error dan jawaban service. Header yang sudah dipasang service
// (misalnya CSP halaman simulasi login) dipertahankan.
func securityHeaders(production bool) func(http.Handler) http.Handler {
	defaults := map[string]string{
		"X-Content-Type-Options":  "nosniff",
		"X-Frame-Options":         "DENY",
		"Referrer-Policy":         "strict-origin-when-cross-origin",
		"Permissions-Policy":      "geolocation=(self), camera=(self), microphone=()",
		"Content-Security-Policy": "default-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'",
	}
	if production {
		defaults["Strict-Transport-Security"] = "max-age=31536000; includeSubDomains"
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(&headerWriter{ResponseWriter: w, defaults: defaults}, r)
		})
	}
}

type headerWriter struct {
	http.ResponseWriter
	defaults map[string]string
	done     bool
}

func (w *headerWriter) WriteHeader(status int) {
	if !w.done {
		w.done = status >= 200
		for k, v := range w.defaults {
			if w.Header().Get(k) == "" {
				w.Header().Set(k, v)
			}
		}
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *headerWriter) Write(b []byte) (int, error) {
	if !w.done {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

// Unwrap dipakai http.ResponseController untuk Flush.
func (w *headerWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// countryHeaders diisi CDN atau reverse proxy; space-service memakainya untuk memilih space yang boleh dilihat pengunjung.
var countryHeaders = []string{"CF-IPCountry", "X-Vercel-IP-Country", "X-Geo-Country"}

// forwardVisitor meneruskan asal pengunjung ke service. Tanpa trustProxy, header negara dari klien dibuang dan
// X-Forwarded-For hanya berisi alamat yang terhubung langsung ke gateway.
func forwardVisitor(pr *httputil.ProxyRequest, trustProxy bool) {
	if !trustProxy {
		for _, name := range countryHeaders {
			pr.Out.Header.Del(name)
		}
		return
	}
	if ip := visitorIP(pr.In); ip != "" {
		pr.Out.Header.Set("X-Forwarded-For", ip)
	}
}

// visitorIP membaca alamat pengunjung dari proxy di depan gateway. Hanya dipakai kalau proxy itu dipercaya.
// Alamat terakhir ditulis proxy terdekat; yang di depannya bisa dikarang pengunjung.
func visitorIP(r *http.Request) string {
	if v := r.Header.Values("X-Forwarded-For"); len(v) > 0 {
		hops := strings.Split(v[len(v)-1], ",")
		if ip, err := netip.ParseAddr(strings.TrimSpace(hops[len(hops)-1])); err == nil {
			return ip.Unmap().String()
		}
	}
	return ""
}

// visitorAddr mengganti RemoteAddr dengan alamat pengunjung, supaya jatah request dihitung per pengunjung dan bukan per proxy.
func visitorAddr(trustProxy bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if ip := visitorIP(r); trustProxy && ip != "" {
				r = r.Clone(r.Context())
				r.RemoteAddr = net.JoinHostPort(ip, "0")
			}
			next.ServeHTTP(w, r)
		})
	}
}

const ssrHeader = "X-SSR-Token"

// exceptSSR membebaskan GET dari server Next.js: halaman semua pengunjung diambil dari satu alamat, jadi jatahnya akan habis bersama.
// Token kosong berarti tidak ada yang dibebaskan. Header-nya tidak pernah diteruskan ke service.
func exceptSSR(token string, limit func(http.Handler) http.Handler) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		limited := limit(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sent := r.Header.Get(ssrHeader)
			r.Header.Del(ssrHeader)
			if r.Method == http.MethodGet && token != "" && hmac.Equal([]byte(sent), []byte(token)) {
				next.ServeHTTP(w, r)
				return
			}
			limited.ServeHTTP(w, r)
		})
	}
}

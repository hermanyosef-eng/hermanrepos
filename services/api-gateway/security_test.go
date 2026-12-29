package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestOriginWajibEksplisit(t *testing.T) {
	for raw, ok := range map[string]bool{
		"http://localhost:3000": true, " https://a.com/ , https://b.com": true,
		"": false, "*": false, "https://*.a.com": false, "https://a.com,*": false, "a.com": false, "javascript:alert(1)": false, "https://a.com/x": false,
	} {
		if _, err := parseOrigins(raw, false); (err == nil) != ok {
			t.Errorf("%q: err=%v", raw, err)
		}
	}
	if _, err := parseOrigins("http://a.com", true); err == nil {
		t.Error("production harus menolak origin http")
	}
}

func TestCSRFOriginAsingDitolak(t *testing.T) {
	h := checkOrigin([]string{"https://app.test"})(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	for _, tc := range []struct {
		name, method, path, origin, auth string
		cookie                           bool
		want                             int
	}{
		{"situs sendiri", "POST", "/api/v1/bookings", "https://app.test", "", true, 200},
		{"situs lain dengan cookie", "POST", "/api/v1/bookings", "https://evil.test", "", true, 403},
		{"situs lain tanpa cookie (login CSRF)", "POST", "/api/v1/auth/login", "https://evil.test", "", false, 403},
		{"iframe sandbox", "DELETE", "/api/v1/users/me/avatar", "null", "", true, 403},
		{"cookie tanpa origin", "PATCH", "/api/v1/users/me", "", "", true, 403},
		{"klien API", "POST", "/api/v1/bookings", "", "Bearer x", false, 200},
		{"membaca", "GET", "/api/v1/bookings/me", "https://evil.test", "", true, 200}, // jawabannya ditutup CORS
		{"callback Apple", "POST", "/api/v1/auth/oauth/apple/callback", "https://appleid.apple.com", "", true, 200},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		if tc.origin != "" {
			req.Header.Set("Origin", tc.origin)
		}
		if tc.auth != "" {
			req.Header.Set("Authorization", tc.auth)
		}
		if tc.cookie {
			req.AddCookie(&http.Cookie{Name: tokenCookie, Value: "x"})
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Errorf("%s: %d, seharusnya %d", tc.name, w.Code, tc.want)
		}
	}
}

func TestSesiDariCookie(t *testing.T) {
	const secret = "rahasia"
	auth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	defer auth.Close()
	sign := func(exp time.Time) string {
		s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"exp": exp.Unix()}).SignedString([]byte(secret))
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	valid, stale := sign(time.Now().Add(time.Hour)), sign(time.Now().Add(-time.Hour))
	var upstream http.Header
	h := checkJWT(secret, newSessions(auth.URL), cookies{})(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { upstream = r.Header }))
	send := func(path, token string) *httptest.ResponseRecorder {
		upstream = nil
		req := httptest.NewRequest(http.MethodGet, "/api/v1"+path, nil)
		req.AddCookie(&http.Cookie{Name: tokenCookie, Value: token})
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}

	if w := send("/users/me", valid); w.Code != 200 || upstream.Get("Authorization") != "Bearer "+valid || upstream.Get("Cookie") != "" {
		t.Errorf("cookie sah: %d, diteruskan %v", w.Code, upstream)
	}
	if w := send("/users/me", stale); w.Code != 401 || !strings.Contains(w.Header().Get("Set-Cookie"), "Max-Age=0") {
		t.Errorf("cookie basi di area privat: %d %v", w.Code, w.Header())
	}
	// Halaman publik tetap terbuka sebagai tamu, dan token basi tidak ikut diteruskan.
	if w := send("/spaces", stale); w.Code != 200 || upstream.Get("Authorization") != "" || w.Header().Get("Set-Cookie") == "" {
		t.Errorf("cookie basi di halaman publik: %d %v", w.Code, upstream)
	}
}

func TestSecurityHeaders(t *testing.T) {
	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/mock" {
			w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
	}))
	defer service.Close()
	get := func(production bool, path string) http.Header {
		w := httptest.NewRecorder()
		securityHeaders(production)(newProxy(service.URL, false)).ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		return w.Header()
	}
	h := get(false, "/x")
	for k, want := range map[string]string{
		"X-Content-Type-Options": "nosniff", "X-Frame-Options": "DENY", "Referrer-Policy": "strict-origin-when-cross-origin",
		"Permissions-Policy": "geolocation=(self), camera=(self), microphone=()", "Strict-Transport-Security": "",
	} {
		if got := strings.Join(h.Values(k), "|"); got != want {
			t.Errorf("%s: %q, seharusnya %q", k, got, want)
		}
	}
	if !strings.Contains(h.Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Error("CSP bawaan tidak terpasang")
	}
	if got := get(false, "/mock").Values("Content-Security-Policy"); len(got) != 1 || !strings.Contains(got[0], "style-src") {
		t.Errorf("CSP dari service harus dipertahankan: %v", got)
	}
	if get(true, "/x").Get("Strict-Transport-Security") == "" {
		t.Error("HSTS wajib ada saat production")
	}
}

func TestAsalPengunjungTidakBisaDipalsukan(t *testing.T) {
	var got http.Header
	service := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = r.Header }))
	defer service.Close()
	send := func(trustProxy bool) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/spaces", nil) // dari 192.0.2.1
		for _, name := range countryHeaders {
			req.Header.Set(name, "AU")
		}
		req.Header.Set("X-Forwarded-For", "1.128.0.1, 36.64.0.1")
		newProxy(service.URL, trustProxy).ServeHTTP(httptest.NewRecorder(), req)
	}

	send(false)
	for _, name := range countryHeaders {
		if v := got.Get(name); v != "" {
			t.Errorf("%s dari klien diteruskan: %q", name, v)
		}
	}
	if v := got.Get("X-Forwarded-For"); v != "192.0.2.1" {
		t.Errorf("X-Forwarded-For = %q, seharusnya alamat yang terhubung langsung", v)
	}

	send(true)
	for _, name := range countryHeaders {
		if v := got.Get(name); v != "AU" {
			t.Errorf("%s dari proxy tepercaya hilang", name)
		}
	}
	if v := got.Get("X-Forwarded-For"); v != "36.64.0.1" {
		t.Errorf("X-Forwarded-For = %q, seharusnya alamat yang ditulis proxy terdekat", v)
	}
}

func TestSesiAdminDigantikan(t *testing.T) {
	const secret = "rahasia"
	replaced, calls := false, 0
	auth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		if !replaced {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		writeError(w, http.StatusUnauthorized, "SESSION_REPLACED", "digantikan")
	}))
	defer auth.Close()
	h := checkJWT(secret, newSessions(auth.URL), cookies{})(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	send := func(claims jwt.MapClaims) func() *httptest.ResponseRecorder {
		claims["exp"] = time.Now().Add(time.Hour).Unix()
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
		if err != nil {
			t.Fatal(err)
		}
		return func() *httptest.ResponseRecorder {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			return w
		}
	}
	admin, customer := send(jwt.MapClaims{"sid": "s1"}), send(jwt.MapClaims{})
	if a, c := admin(), customer(); a.Code != 200 || c.Code != 200 {
		t.Fatalf("sebelum diganti: admin %d, customer %d", a.Code, c.Code)
	}
	replaced = true
	// Jawaban untuk admin tidak diingat, jadi request berikutnya langsung ditolak.
	if w := admin(); w.Code != 401 || !strings.Contains(w.Body.String(), "SESSION_REPLACED") {
		t.Errorf("admin: %d %s", w.Code, w.Body)
	}
	before := calls
	if w := customer(); w.Code != 200 || calls != before {
		t.Errorf("customer memakai jawaban yang diingat: %d", w.Code)
	}
}

// Header penanda browser hanya boleh berasal dari cookie, bukan kiriman client.
func TestPenandaBrowserHanyaDariCookie(t *testing.T) {
	var got string
	h := checkJWT("rahasia", newSessions("http://127.0.0.1:1"), cookies{})(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = r.Header.Get(deviceHeader)
	}))
	send := func(cookie string) string {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
		req.Header.Set(deviceHeader, "palsu")
		if cookie != "" {
			req.AddCookie(&http.Cookie{Name: deviceCookie, Value: cookie})
		}
		got = ""
		h.ServeHTTP(httptest.NewRecorder(), req)
		return got
	}
	if v := send(""); v != "" {
		t.Errorf("header kiriman client diteruskan: %q", v)
	}
	if v := send("asli"); v != "asli" {
		t.Errorf("cookie tidak diteruskan: %q", v)
	}
}

package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func hit(h http.Handler, method, remote string, headers map[string]string) int {
	r := httptest.NewRequest(method, "/api/v1/spaces", nil)
	r.RemoteAddr = remote
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Code
}

func TestJatahPerPengunjung(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	from := func(ip string) map[string]string { return map[string]string{"X-Forwarded-For": "9.9.9.9, " + ip} }

	behind := visitorAddr(true)(limiter(1)(ok))
	if hit(behind, "GET", "10.0.0.1:1", from("1.1.1.1")) != 200 || hit(behind, "GET", "10.0.0.1:1", from("2.2.2.2")) != 200 {
		t.Fatal("pengunjung berbeda di belakang proxy yang sama harus punya jatah sendiri")
	}
	if hit(behind, "GET", "10.0.0.1:1", from("1.1.1.1")) != 429 {
		t.Fatal("pengunjung yang sama seharusnya dibatasi")
	}

	direct := visitorAddr(false)(limiter(1)(ok))
	hit(direct, "GET", "3.3.3.3:1", from("1.1.1.1"))
	if hit(direct, "GET", "3.3.3.3:2", from("2.2.2.2")) != 429 {
		t.Fatal("tanpa proxy tepercaya, X-Forwarded-For tidak boleh memberi jatah baru")
	}
}

func TestSSRTidakDibatasi(t *testing.T) {
	token := "0123456789abcdef0123456789abcdef"
	var leaked string
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		leaked += r.Header.Get(ssrHeader)
		w.WriteHeader(http.StatusOK)
	})
	h := exceptSSR(token, limiter(1))(ok)
	for range 5 {
		if hit(h, "GET", "10.0.0.2:1", map[string]string{ssrHeader: token}) != 200 {
			t.Fatal("request dari server Next.js tidak boleh dibatasi")
		}
	}
	hit(h, "GET", "4.4.4.4:1", map[string]string{ssrHeader: "salah"})
	if hit(h, "GET", "4.4.4.4:1", map[string]string{ssrHeader: "salah"}) != 429 {
		t.Fatal("token yang salah tetap dibatasi")
	}
	hit(h, "POST", "5.5.5.5:1", map[string]string{ssrHeader: token})
	if hit(h, "POST", "5.5.5.5:1", map[string]string{ssrHeader: token}) != 429 {
		t.Fatal("hanya GET yang dibebaskan")
	}
	off := exceptSSR("", limiter(1))(ok)
	hit(off, "GET", "6.6.6.6:1", nil)
	if hit(off, "GET", "6.6.6.6:1", nil) != 429 {
		t.Fatal("tanpa SSR_TOKEN semua request dibatasi")
	}
	if leaked != "" {
		t.Fatal("token tidak boleh diteruskan ke service")
	}
}

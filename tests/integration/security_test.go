//go:build integration

package integration

import (
	"context"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSQLInjectionDiPencarian(t *testing.T) {
	s := newSpace(t, register(t, "PROVIDER"), 0)
	total := len(get[[]space](t, "/spaces", ""))
	require.Positive(t, total)
	for _, payload := range []string{
		"' OR 1=1 --", "' OR '1'='1", "'; DROP TABLE spaces; --", "' UNION SELECT id, email, password_hash FROM users --", "%' OR 1=1 --", `\'; SELECT pg_sleep(5) --`,
	} {
		for _, field := range []string{"q", "city", "category"} {
			found := get[[]space](t, "/spaces?"+url.Values{field: {payload}}.Encode(), "")
			assert.Empty(t, found, "%s=%s dibaca sebagai teks biasa, jadi tidak ada yang cocok", field, payload)
		}
		// sort memilih dari daftar tetap, jadi nilai lain ditolak.
		e := call(t, http.StatusBadRequest, http.MethodGet, "/spaces?"+url.Values{"sort": {payload}}.Encode(), "", nil)
		assert.Equal(t, "INVALID_QUERY", e.code())
		assert.NotContains(t, strings.ToLower(e.Message), "sql")

		users := get[[]struct{ ID string }](t, "/admin/users?"+url.Values{"search": {payload}}.Encode(), superadmin(t).Token)
		assert.Empty(t, users)
	}
	assert.Len(t, get[[]space](t, "/spaces", ""), total, "tabel masih utuh")
	assert.True(t, listed(t, s))

	// Byte yang tidak bisa disimpan PostgreSQL tidak boleh membocorkan pesan error database.
	status, e, err := send(http.MethodGet, gatewayURL+"/api/v1/spaces?q=%00%ff", "", nil)
	require.NoError(t, err)
	assert.Less(t, status, 500, e.Message)
	assert.NotContains(t, e.Message, "SQLSTATE")
}

func TestIDORAntarCustomer(t *testing.T) {
	owner, a, b := register(t, "PROVIDER"), register(t, "RENTER"), register(t, "RENTER")
	s := newSpace(t, owner, 0)
	booking := decode[created](t, call(t, http.StatusCreated, http.MethodPost, "/bookings", b.Token, bookingBody(s, 10, 11))).Booking.ID
	chat := decode[conversation](t, call(t, http.StatusOK, http.MethodPost, "/conversations", b.Token, map[string]string{"space_id": s.ID})).ID
	call(t, http.StatusCreated, http.MethodPost, "/conversations/"+chat+"/messages", b.Token, map[string]string{"body": "rahasia"})
	ticket := decode[struct{ ID string }](t, call(t, http.StatusCreated, http.MethodPost, "/tickets", b.Token,
		map[string]string{"subject": "Refund saya", "category": "refund", "body": "rahasia"})).ID
	ktp := submitKYC(t, b).Document

	for _, tc := range []struct {
		method, path string
		body         any
	}{
		{http.MethodPost, "/bookings/" + booking + "/cancel-request", map[string]string{"reason": "Saya batalkan punya orang"}},
		{http.MethodGet, "/conversations/" + chat + "/messages", nil},
		{http.MethodPost, "/conversations/" + chat + "/messages", map[string]string{"body": "menyusup"}},
		{http.MethodGet, "/tickets/" + ticket, nil},
		{http.MethodPost, "/tickets/" + ticket + "/messages", map[string]string{"body": "menyusup"}},
		{http.MethodPut, "/provider/spaces/" + s.ID + "/media", map[string]any{"media": []any{}}},
	} {
		status, e, err := send(tc.method, gatewayURL+"/api/v1"+tc.path, a.Token, tc.body)
		require.NoError(t, err)
		assert.Contains(t, []int{http.StatusForbidden, http.StatusNotFound}, status, "%s %s: %s", tc.method, tc.path, e.Message)
	}
	for _, m := range get[[]myBooking](t, "/bookings/me", a.Token) {
		assert.NotEqual(t, booking, m.ID)
	}
	assert.Contains(t, []int{403, 404}, fileStatus(t, ktp, a.Token), "KTP milik customer lain")
	assert.Equal(t, http.StatusUnauthorized, fileStatus(t, ktp, ""))
	assert.Equal(t, http.StatusOK, fileStatus(t, ktp, b.Token))
	// File KYC tidak ada di folder media publik, walau namanya diketahui.
	assert.Equal(t, http.StatusNotFound, fileStatus(t, "/media/"+ktp[strings.LastIndex(ktp, "/")+1:], ""))
}

func TestUploadPalsuDitolak(t *testing.T) {
	owner := register(t, "PROVIDER")
	for name, content := range map[string]string{
		"foto.jpg": "ini teks biasa", "gambar.jpg": `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`, "video.mp4": "<html><script>alert(1)</script></html>",
	} {
		status, _ := uploadFile(t, gatewayURL, "/provider/media", owner.Token, name, []byte(content))
		assert.Equal(t, http.StatusUnsupportedMediaType, status, name)
	}
	png := append([]byte("\x89PNG\x0D\x0A\x1A\x0A"), make([]byte, 100)...)
	status, e := uploadFile(t, gatewayURL, "/provider/media", owner.Token, "../../etc/passwd.png", png)
	require.Equal(t, http.StatusCreated, status, e.Message)
	assert.Regexp(t, `/media/[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}\.png$`, decode[struct{ URL string }](t, e).URL)
}

func TestXSSDiBlogEditor(t *testing.T) {
	post := decode[struct {
		Post struct{ Content string } `json:"post"`
	}](t, call(t, http.StatusCreated, http.MethodPost, "/admin/blog/posts", superadmin(t).Token, map[string]string{
		"title": "Uji XSS", "category": "artikel", "status": "DRAFT",
		"content": `<p>Aman</p><script>alert(1)</script><img src="/a.jpg" onerror="alert(1)"><a href="javascript:alert(1)">x</a>`,
	})).Post
	assert.Contains(t, post.Content, "<p>Aman</p>")
	assert.NotRegexp(t, `(?i)script|onerror`, post.Content)
	for _, bad := range []string{"javascript:alert(1)", "data:text/html,x"} {
		call(t, http.StatusUnprocessableEntity, http.MethodPost, "/admin/blog/posts", superadmin(t).Token,
			map[string]string{"title": "Uji XSS dua", "category": "artikel", "status": "DRAFT", "content": "<p>x</p>", "cover_url": bad})
	}
}

// browser mengirim request seperti halaman web: cookie ikut terkirim dan Origin selalu ada.
func browser(t *testing.T, method, path, origin, body string, cookies ...*http.Cookie) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, gatewayURL+"/api/v1"+path, strings.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Origin", origin)
	req.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	t.Cleanup(func() { _ = res.Body.Close() })
	return res
}

func TestSesiBrowserDanCSRF(t *testing.T) {
	const app = "http://app.test"
	email := register(t, "RENTER").User.Email
	res := browser(t, http.MethodPost, "/auth/login", app, `{"identifier":"`+email+`","password":"`+password+`"}`)
	require.Equal(t, http.StatusOK, res.StatusCode)
	assert.Equal(t, app, res.Header.Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "true", res.Header.Get("Access-Control-Allow-Credentials"))
	assert.Equal(t, "nosniff", strings.Join(res.Header.Values("X-Content-Type-Options"), "|"))
	assert.Equal(t, "DENY", res.Header.Get("X-Frame-Options"))
	require.Len(t, res.Cookies(), 2) // sesi, dan penanda browser yang dikenali
	var cookie *http.Cookie
	for _, c := range res.Cookies() {
		assert.True(t, c.HttpOnly, c.Name)
		assert.Equal(t, http.SameSiteLaxMode, c.SameSite, c.Name)
		if c.Name == "lockinspace.token" {
			cookie = c
		}
	}
	require.NotNil(t, cookie)

	assert.Equal(t, http.StatusOK, browser(t, http.MethodGet, "/users/me", app, "", cookie).StatusCode)
	assert.Equal(t, http.StatusOK, browser(t, http.MethodPatch, "/users/me", app, `{"name":"Nama Baru"}`, cookie).StatusCode)
	evil := browser(t, http.MethodPatch, "/users/me", "http://evil.test", `{"name":"Dibajak"}`, cookie)
	assert.Equal(t, http.StatusForbidden, evil.StatusCode)
	assert.Empty(t, evil.Header.Get("Access-Control-Allow-Origin"))

	out := browser(t, http.MethodPost, "/auth/logout", app, "", cookie)
	assert.Equal(t, http.StatusOK, out.StatusCode)
	require.Len(t, out.Cookies(), 1)
	assert.Negative(t, out.Cookies()[0].MaxAge)
	assert.Equal(t, http.StatusUnauthorized, browser(t, http.MethodGet, "/users/me", app, "", cookie).StatusCode)
}

// Dua booking bersamaan untuk jam yang sama: tepat satu yang berhasil.
func TestBookingBersamaanTidakGanda(t *testing.T) {
	s := newSpace(t, register(t, "PROVIDER"), 0)
	var renters []account
	for range 8 {
		renters = append(renters, register(t, "RENTER"))
	}
	statuses := make([]int, len(renters))
	var wg sync.WaitGroup
	for i, r := range renters {
		wg.Go(func() {
			statuses[i], _, _ = send(http.MethodPost, gatewayURL+"/api/v1/bookings", r.Token, bookingBody(s, 13, 15))
		})
	}
	wg.Wait()
	count := map[int]int{}
	for _, st := range statuses {
		count[st]++
	}
	assert.Equal(t, map[int]int{http.StatusCreated: 1, http.StatusConflict: 7}, count)
}

// Dikirim dari alamat loopback lain, supaya jatah test lain (127.0.0.1) tidak ikut habis.
func TestRateLimitLoginDanOTP(t *testing.T) {
	for ip, path := range map[string]string{"127.0.0.2": "/auth/login", "127.0.0.3": "/auth/otp/verify"} {
		client := &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return (&net.Dialer{LocalAddr: &net.TCPAddr{IP: net.ParseIP(ip)}}).DialContext(ctx, network, addr)
		}}}
		token := register(t, "RENTER").Token
		var last int
		for i := range 11 {
			// Akun berbeda tiap kali, supaya yang diuji batas per alamat IP, bukan kunci akun.
			req, err := http.NewRequest(http.MethodPost, gatewayURL+"/api/v1"+path, strings.NewReader(`{"identifier":"tidak-ada-`+strconv.Itoa(i)+`","password":"salah-sekali","channel":"email","code":"000000"}`))
			require.NoError(t, err)
			if strings.Contains(path, "otp") {
				req.Header.Set("Authorization", "Bearer "+token)
				req.Header.Set("X-PIN-Token", pinFor(token))
			}
			res, err := client.Do(req)
			require.NoError(t, err)
			_ = res.Body.Close()
			if last = res.StatusCode; i < 10 {
				assert.NotEqual(t, http.StatusTooManyRequests, last, "%s percobaan ke-%d", path, i+1)
			}
		}
		assert.Equal(t, http.StatusTooManyRequests, last, path)
	}
}

// Menebak password satu akun dari banyak IP tetap tertahan di auth-service.
func TestLoginDibatasiPerAkun(t *testing.T) {
	u := register(t, "RENTER")
	try := func(pass string) int {
		status, _, err := send(http.MethodPost, authURL+"/api/v1/auth/login", "", map[string]string{"identifier": u.User.Email, "password": pass})
		require.NoError(t, err)
		return status
	}
	for range 5 {
		assert.Equal(t, http.StatusUnauthorized, try("tebakan-salah"))
	}
	assert.Equal(t, http.StatusTooManyRequests, try("tebakan-salah"))
	assert.Equal(t, http.StatusTooManyRequests, try(password), "password benar juga menunggu, supaya hasil tebakan tidak bocor")
}

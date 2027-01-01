//go:build integration

package integration

import (
	"fmt"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const coAdminPassword = "password-baru-co-admin"

// otpCode mengambil kode dari event RabbitMQ yang sama dengan yang diantar ke user.
func otpCode(t *testing.T, a account, channel, target string) string {
	t.Helper()
	queue := bindQueue(t, "otp."+channel+".send")
	status, e, err := send(http.MethodPost, authURL+"/api/v1/auth/otp/send", a.Token, map[string]string{"channel": channel})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, status, e.Message)
	select {
	case m := <-queue:
		var out struct {
			Data struct{ Target, Code string } `json:"data"`
		}
		require.NoError(t, json.Unmarshal(m.Body, &out))
		require.Equal(t, target, out.Data.Target)
		return out.Data.Code
	case <-time.After(10 * time.Second):
		require.Fail(t, "kode OTP tidak terkirim")
		return ""
	}
}

func verifyOTP(t *testing.T, a account, channel, target string) {
	t.Helper()
	code := otpCode(t, a, channel, target)
	// Langsung ke auth-service, supaya batas percobaan di gateway tidak habis.
	status, e, err := send(http.MethodPost, authURL+"/api/v1/auth/otp/verify", a.Token, map[string]string{"channel": channel, "code": code})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, status, e.Message)
}

type kyc struct {
	ID     string   `json:"id"`
	UserID string   `json:"user_id"`
	Number string   `json:"id_number"`
	Status string   `json:"status"`
	Document string `json:"id_document_url"`
	Country  string `json:"country"`
	Type     string `json:"document_type"`
	Angles []string `json:"photo_360_url"`
	Reason *string  `json:"rejection_reason"`
}

// nextNIK memberi tiap akun uji nomornya sendiri, karena nomor yang sama di dua akun ditolak.
var nikCounter atomic.Int64

func nextNIK() string { return fmt.Sprintf("320101%010d", nikCounter.Add(1)) }

func kycBody(t *testing.T, a account) map[string]any {
	t.Helper()
	png := append([]byte("\x89PNG\x0D\x0A\x1A\x0A"), make([]byte, 2<<20)...) // Di atas batas umum gateway 1 MB.
	var names []string
	for _, base := range []string{gatewayURL, authURL, authURL, authURL, authURL} { // Batas upload per menit di gateway tidak boleh habis.
		status, e := uploadFile(t, base, "/kyc/files", a.Token, "foto.png", png)
		require.Equal(t, http.StatusCreated, status, e.Message)
		names = append(names, decode[struct{ Name string }](t, e).Name)
	}
	return map[string]any{"country": "ID", "document_type": "KTP", "id_number": nextNIK(), "phone": "0812 3456 7890",
		"id_document": names[0], "selfie_with_id": names[1], "photo_360": names[2:]}
}

func submitKYC(t *testing.T, a account) kyc {
	t.Helper()
	return decode[kyc](t, call(t, http.StatusCreated, http.MethodPost, "/kyc/submit", a.Token, kycBody(t, a)))
}

// unlockCoAdmin menjalankan kewajiban co_admin baru: ganti password lalu kirim KTP. Area admin tertutup sampai keduanya selesai.
func unlockCoAdmin(t *testing.T, co account) account {
	t.Helper()
	// Satu rute dari tiap service.
	for _, path := range []string{"/admin/users", "/admin/spaces", "/admin/notifications"} {
		assert.Equal(t, "PASSWORD_CHANGE_REQUIRED", call(t, http.StatusForbidden, http.MethodGet, path, co.Token, nil).code())
	}
	co = decode[account](t, call(t, http.StatusOK, http.MethodPatch, "/users/me/password", co.Token,
		map[string]string{"current_password": password, "new_password": coAdminPassword}))
	assert.Equal(t, "KYC_REQUIRED", call(t, http.StatusForbidden, http.MethodGet, "/admin/users", co.Token, nil).code())
	assert.Equal(t, "KYC_REQUIRED", call(t, http.StatusForbidden, http.MethodPatch, "/users/me", co.Token, map[string]string{"location": "Bandung"}).code())
	k := submitKYC(t, co)
	me := decode[struct {
		Location string    `json:"location"`
		Expires  time.Time `json:"password_expires_at"`
	}](t, call(t, http.StatusOK, http.MethodPatch, "/users/me", co.Token, map[string]string{"location": "Bandung"}))
	assert.Equal(t, "Bandung", me.Location)
	assert.WithinDuration(t, time.Now().Add(30*24*time.Hour), me.Expires, time.Hour)
	get[json.RawMessage](t, "/admin/users", co.Token)

	for _, x := range get[[]kyc](t, "/admin/kyc", co.Token) {
		assert.NotEqual(t, k.ID, x.ID, "co_admin tidak melihat pengajuannya sendiri di antrean")
	}
	review := map[string]string{"status": "VERIFIED"}
	call(t, http.StatusForbidden, http.MethodPatch, "/admin/kyc/"+k.ID+"/review", co.Token, review)
	call(t, http.StatusOK, http.MethodPatch, "/admin/kyc/"+k.ID+"/review", superadmin(t).Token, review)
	return co
}

func fileStatus(t *testing.T, path, token string) int {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, gatewayURL+"/api/v1"+path, nil)
	require.NoError(t, err)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("X-PIN-Token", pinFor(token))
	}
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	return res.StatusCode
}

func TestKYC(t *testing.T) {
	owner, other, admin := register(t, "PROVIDER"), register(t, "RENTER"), superadmin(t)
	call(t, http.StatusForbidden, http.MethodPost, "/kyc/submit", admin.Token, map[string]string{})
	call(t, http.StatusForbidden, http.MethodGet, "/admin/kyc", owner.Token, nil)
	call(t, http.StatusUnauthorized, http.MethodGet, "/kyc/me", "", nil)
	assert.Equal(t, "null", string(call(t, http.StatusOK, http.MethodGet, "/kyc/me", owner.Token, nil).Data))

	body := kycBody(t, owner)
	with := func(country, docType, number string) map[string]any {
		b := maps.Clone(body)
		b["country"], b["document_type"], b["id_number"] = country, docType, number
		return b
	}
	for _, bad := range []map[string]any{
		{"country": "ID", "document_type": "KTP", "id_number": "3201010101900001", "id_document": body["id_document"]},
		with("ID", "KTP", "320101010190000"),
		with("JP", "MY_NUMBER", "12345678901"),
		with("AU", "DRIVER_LICENSE", "12345"),
		with("ID", "MY_NUMBER", "123456789012"),
	} {
		assert.Equal(t, "VALIDATION", call(t, http.StatusBadRequest, http.MethodPost, "/kyc/submit", owner.Token, bad).code())
	}
	call(t, http.StatusNotFound, http.MethodPost, "/kyc/submit", other.Token, body) // foto milik user lain
	k := decode[kyc](t, call(t, http.StatusCreated, http.MethodPost, "/kyc/submit", owner.Token, body))
	assert.Equal(t, "KYC_ACTIVE", call(t, http.StatusConflict, http.MethodPost, "/kyc/submit", owner.Token, body).code())
	require.Len(t, k.Angles, 3)

	assert.Equal(t, http.StatusOK, fileStatus(t, k.Document, owner.Token))
	assert.Equal(t, http.StatusOK, fileStatus(t, k.Document, admin.Token))
	assert.Equal(t, http.StatusNotFound, fileStatus(t, k.Document, other.Token))
	assert.Equal(t, http.StatusUnauthorized, fileStatus(t, k.Document, ""))
	name := k.Document[strings.LastIndex(k.Document, "/")+1:]
	assert.NotEqual(t, http.StatusOK, fileStatus(t, "/media/"+name, ""), "tidak ikut disajikan sebagai media publik")

	find := func() (found kyc) {
		for _, x := range get[[]kyc](t, "/admin/kyc?status=PENDING", admin.Token) {
			if x.ID == k.ID {
				found = x
			}
		}
		return found
	}
	assert.Equal(t, []string{"ID", "KTP", body["id_number"].(string)}, []string{find().Country, find().Type, find().Number}, "admin melihat nomor lengkap")
	path := "/admin/kyc/" + k.ID + "/review"
	call(t, http.StatusUnprocessableEntity, http.MethodPatch, path, admin.Token, map[string]string{"status": "REJECTED"})
	call(t, http.StatusOK, http.MethodPatch, path, admin.Token, map[string]string{"status": "REJECTED", "reason": "Foto KTP buram"})
	assert.Equal(t, "KYC_REVIEWED", call(t, http.StatusConflict, http.MethodPatch, path, admin.Token, map[string]string{"status": "VERIFIED"}).code())
	assert.Empty(t, find().ID)
	mine := get[kyc](t, "/kyc/me", owner.Token)
	assert.Equal(t, "Foto KTP buram", *mine.Reason)
	number := body["id_number"].(string)
	assert.Equal(t, strings.Repeat("•", 12)+number[12:], mine.Number)

	// Setelah ditolak boleh mengirim lagi, dan persetujuan membuka payout.
	assert.False(t, get[finance](t, "/owner/finance", owner.Token).KYCVerified)
	again := kycBody(t, owner)
	again["country"], again["document_type"], again["id_number"] = "JP", "RESIDENCE_CARD", "ab12345678cd"
	call(t, http.StatusBadRequest, http.MethodPost, "/kyc/submit", owner.Token, again) // akunnya terdaftar di Indonesia
	again["country"], again["document_type"], again["id_number"] = "ID", "PASSPORT", "a1234567"
	k = decode[kyc](t, call(t, http.StatusCreated, http.MethodPost, "/kyc/submit", owner.Token, again))
	assert.Equal(t, []string{"ID", "PASSPORT", "A1234567"}, []string{find().Country, find().Type, find().Number})
	call(t, http.StatusOK, http.MethodPatch, "/admin/kyc/"+k.ID+"/review", admin.Token, map[string]string{"status": "VERIFIED"})
	assert.True(t, get[finance](t, "/owner/finance", owner.Token).KYCVerified)

	require.Eventually(t, func() bool {
		list := get[struct {
			Notifications []struct{ Type string } `json:"notifications"`
		}](t, "/notifications", owner.Token)
		return len(list.Notifications) == 2 && list.Notifications[0].Type == "kyc.reviewed"
	}, 10*time.Second, 200*time.Millisecond)
}

func TestOTP(t *testing.T) {
	a := register(t, "RENTER")
	code := otpCode(t, a, "email", a.User.Email)
	assert.Contains(t, mailbox.wait(t, a.User.Email, code), code, "kode sampai di email")
	assert.Equal(t, "OTP_TOO_SOON", call(t, http.StatusTooManyRequests, http.MethodPost, "/auth/otp/send", a.Token, map[string]string{"channel": "email"}).code())
	assert.Equal(t, "PHONE_MISSING", call(t, http.StatusConflict, http.MethodPost, "/auth/otp/send", a.Token, map[string]string{"channel": "whatsapp"}).code())
	bad := "000000"
	if code == bad {
		bad = "000001"
	}
	call(t, http.StatusUnprocessableEntity, http.MethodPost, "/auth/otp/verify", a.Token, map[string]string{"channel": "email", "code": bad})
	call(t, http.StatusOK, http.MethodPost, "/auth/otp/verify", a.Token, map[string]string{"channel": "email", "code": code})

	type verified struct {
		Email bool `json:"is_verified"`
		Phone bool `json:"phone_verified"`
	}
	assert.Equal(t, verified{Email: true}, get[verified](t, "/users/me", a.Token))
	call(t, http.StatusOK, http.MethodPatch, "/users/me", a.Token, map[string]string{"phone": "0812 0000 1111"})
	verifyOTP(t, a, "whatsapp", "0812 0000 1111")
	call(t, http.StatusOK, http.MethodPatch, "/users/me", a.Token, map[string]string{"name": "Nama Lain"})
	assert.Equal(t, verified{true, true}, get[verified](t, "/users/me", a.Token))
	call(t, http.StatusOK, http.MethodPatch, "/users/me", a.Token, map[string]string{"phone": "0812 0000 2222"})
	assert.Equal(t, verified{Email: true}, get[verified](t, "/users/me", a.Token), "nomor baru harus diverifikasi lagi")
}

func TestRekeningBank(t *testing.T) {
	type bank struct {
		ID         string `json:"id"`
		Number     string `json:"account_number"`
		Holder     string `json:"account_holder_name"`
		IsVerified bool   `json:"is_verified"`
		IsPrimary  bool   `json:"is_primary"`
	}
	assert.Greater(t, len(get[[]json.RawMessage](t, "/banks", "")), 90)
	owner, other := register(t, "PROVIDER"), register(t, "PROVIDER")
	link := func(want int, code, number string) envelope {
		return call(t, want, http.MethodPost, "/bank-accounts/link", owner.Token, map[string]string{"bank_code": code, "account_number": number})
	}
	link(http.StatusUnprocessableEntity, "BCA", "123")
	assert.Equal(t, "BANK_UNKNOWN", link(http.StatusUnprocessableEntity, "XXX", "1234567890").code())
	first := decode[bank](t, link(http.StatusCreated, "BCA", "1234567890"))
	assert.Equal(t, bank{first.ID, "••••••7890", "PROVIDER UJI", true, true}, first)
	assert.Equal(t, "BANK_LINKED", link(http.StatusConflict, "BCA", "1234567890").code())
	second := decode[bank](t, link(http.StatusCreated, "JAGO", "100200300400"))

	list := get[[]bank](t, "/bank-accounts/me", owner.Token)
	require.Len(t, list, 2)
	assert.Equal(t, second.ID, list[0].ID, "yang terbaru menjadi rekening utama")
	assert.False(t, list[1].IsPrimary)
	call(t, http.StatusNotFound, http.MethodDelete, "/bank-accounts/"+second.ID, other.Token, nil)
	call(t, http.StatusOK, http.MethodDelete, "/bank-accounts/"+second.ID, owner.Token, nil)
	list = get[[]bank](t, "/bank-accounts/me", owner.Token)
	require.Len(t, list, 1)
	assert.True(t, list[0].IsPrimary)
}

func TestLoginOAuthSimulasi(t *testing.T) {
	browser := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	const verifier = "rahasia-acak-milik-browser"
	sum := sha256.Sum256([]byte(verifier))
	signIn := func(provider, email string) *url.URL {
		start, err := browser.Get(gatewayURL + "/api/v1/auth/oauth/" + provider + "?challenge=" + hex.EncodeToString(sum[:]))
		require.NoError(t, err)
		start.Body.Close()
		page, err := browser.Get(start.Header.Get("Location"))
		require.NoError(t, err)
		html, _ := io.ReadAll(page.Body)
		page.Body.Close()
		state := regexp.MustCompile(`name="state" value="([^"]+)"`).FindSubmatch(html)
		require.Len(t, state, 2, string(html))
		done, err := browser.PostForm(authURL+"/api/v1/auth/oauth/"+provider+"/callback",
			url.Values{"state": {string(state[1])}, "email": {email}, "name": {"Sari Dewi"}})
		require.NoError(t, err)
		done.Body.Close()
		target, err := url.Parse(done.Header.Get("Location"))
		require.NoError(t, err)
		return target
	}
	exchange := func(want int, target *url.URL) envelope {
		code, err := url.ParseQuery(target.Fragment)
		require.NoError(t, err)
		status, e, err := send(http.MethodPost, authURL+"/api/v1/auth/oauth/exchange", "", map[string]string{"code": code.Get("code"), "verifier": verifier})
		require.NoError(t, err)
		require.Equal(t, want, status, e.Message)
		return e
	}
	type session struct {
		Token string `json:"access_token"`
		User  struct {
			ID        string  `json:"id"`
			Username  *string `json:"username"`
			Completed bool    `json:"profile_completed"`
		} `json:"user"`
	}

	target := signIn("google", "sari@test.local")
	assert.Equal(t, "http://app.test/auth/callback", target.Scheme+"://"+target.Host+target.Path)
	s := decode[session](t, exchange(http.StatusOK, target))
	assert.False(t, s.User.Completed)
	exchange(http.StatusUnauthorized, target)

	complete := map[string]string{"username": "sari.dewi", "phone": "0812 1111 2222", "location": "Bandung"}
	call(t, http.StatusUnprocessableEntity, http.MethodPost, "/users/me/complete-profile", s.Token, map[string]string{"username": "a"})
	done := decode[session](t, call(t, http.StatusOK, http.MethodPost, "/users/me/complete-profile", s.Token, complete))
	assert.True(t, done.User.Completed)
	assert.Equal(t, "sari.dewi", *done.User.Username)
	assert.Equal(t, "PROFILE_COMPLETED", call(t, http.StatusConflict, http.MethodPost, "/users/me/complete-profile", s.Token, complete).code())
	assert.Equal(t, s.User.ID, decode[session](t, exchange(http.StatusOK, signIn("google", "sari@test.local"))).User.ID, "login berikutnya memakai akun yang sama")

	// Email yang belum dikonfirmasi pemiliknya tidak diambil alih.
	manual := register(t, "RENTER")
	assert.Equal(t, "taken", signIn("apple", manual.User.Email).Query().Get("oauth"))
	assert.Equal(t, "taken", signIn("google", env["ADMIN_SEED_EMAIL"]).Query().Get("oauth"), "admin hanya lewat halaman login admin")
}

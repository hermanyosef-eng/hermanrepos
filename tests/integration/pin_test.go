//go:build integration

package integration

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// pinFor membuat token PIN milik pemegang access token itu, atau kosong kalau tokennya tidak terbaca.
func pinFor(access string) string {
	parts := strings.Split(access, ".")
	if len(parts) != 3 {
		return ""
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	var cl struct{ Sub string }
	if err != nil || json.Unmarshal(raw, &cl) != nil {
		return ""
	}
	payload, _ := json.Marshal(map[string]any{"sub": cl.Sub, "typ": "pin", "exp": time.Now().Add(time.Minute).Unix()})
	enc := base64.RawURLEncoding.EncodeToString
	signed := enc([]byte(`{"alg":"HS256","typ":"JWT"}`)) + "." + enc(payload)
	mac := hmac.New(sha256.New, []byte(jwtSecret))
	mac.Write([]byte(signed))
	return signed + "." + enc(mac.Sum(nil))
}

// payWithPIN memanggil rute pembayaran dengan token PIN tertentu (kosong berarti tanpa PIN).
func payWithPIN(t *testing.T, access, pinToken, path string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, gatewayURL+"/api/v1"+path, nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+access)
	if pinToken != "" {
		req.Header.Set("X-PIN-Token", pinToken)
	}
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	var e envelope
	require.NoError(t, json.Unmarshal(body, &e))
	return res.StatusCode, e.code()
}

func TestPINTransaksi(t *testing.T) {
	u := register(t, "RENTER")
	const path = "/bookings/00000000-0000-0000-0000-000000000000/payment"

	status, code := payWithPIN(t, u.Token, "", path)
	assert.Equal(t, http.StatusForbidden, status)
	assert.Equal(t, "PIN_REQUIRED", code)
	assert.Equal(t, "PIN_NOT_SET", call(t, http.StatusConflict, http.MethodPost, "/pin/verify", u.Token, map[string]string{"pin": "402913"}).code())

	type challenge struct {
		ID string `json:"challenge_id"`
	}
	ch := decode[challenge](t, call(t, http.StatusOK, http.MethodPost, "/pin/code", u.Token, nil))
	otp := mailedCode.FindStringSubmatch(mailbox.wait(t, u.User.Email, "Kode verifikasi kamu"))
	require.Len(t, otp, 2)
	body := map[string]string{"challenge_id": ch.ID, "code": otp[1], "pin": "123456"}
	assert.Equal(t, "PIN_WEAK", call(t, http.StatusUnprocessableEntity, http.MethodPut, "/pin", u.Token, body).code())
	body["pin"] = "402913"
	call(t, http.StatusOK, http.MethodPut, "/pin", u.Token, body)

	ok := decode[struct {
		Token string `json:"pin_token"`
	}](t, call(t, http.StatusOK, http.MethodPost, "/pin/verify", u.Token, map[string]string{"pin": "402913"}))
	status, _ = payWithPIN(t, u.Token, ok.Token, path)
	assert.Equal(t, http.StatusNotFound, status, "lolos PIN, bookingnya memang tidak ada")

	// Langsung ke auth-service, supaya yang teruji kunci per akun, bukan batas request gateway.
	verify := func(pin string) (int, string) {
		status, e, err := send(http.MethodPost, authURL+"/api/v1/pin/verify", u.Token, map[string]string{"pin": pin})
		require.NoError(t, err)
		return status, e.code()
	}
	for range 5 {
		_, code := verify("918273")
		assert.Equal(t, "PIN_WRONG", code)
	}
	status, code = verify("402913")
	assert.Equal(t, http.StatusTooManyRequests, status)
	assert.Equal(t, "PIN_LOCKED", code)
}

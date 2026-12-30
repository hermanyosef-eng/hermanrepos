//go:build integration

package integration

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type balanceData struct {
	Balances []struct {
		Currency string `json:"currency"`
		Balance  int64  `json:"balance"`
	} `json:"balances"`
}

func balanceOf(t *testing.T, a account) int64 {
	t.Helper()
	for _, b := range get[balanceData](t, "/users/me/balance", a.Token).Balances {
		if b.Currency == "IDR" {
			return b.Balance
		}
	}
	return 0
}

// payCheckout menekan tombol berhasil di halaman payment-mock-service.
func payCheckout(t *testing.T, address string) {
	t.Helper()
	res, err := http.PostForm(address, url.Values{"result": {"success"}})
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
}

func topup(t *testing.T, a account, amount int64) {
	t.Helper()
	e := call(t, http.StatusCreated, http.MethodPost, "/wallet/topups", a.Token, map[string]any{"amount": amount, "currency": "IDR"})
	payCheckout(t, decode[struct {
		URL string `json:"payment_url"`
	}](t, e).URL)
}

func withMethod(s space, from, to int, method string) map[string]string {
	body := bookingBody(s, from, to)
	body["payment_method"] = method
	return body
}

func withdraw(a account, amount int64, key string) (int, error) {
	raw, err := json.Marshal(map[string]any{"amount": amount, "currency": "IDR"})
	if err != nil {
		return 0, err
	}
	req, err := http.NewRequest(http.MethodPost, gatewayURL+"/api/v1/wallet/withdrawals", bytes.NewReader(raw))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+a.Token)
	req.Header.Set("X-PIN-Token", pinFor(a.Token))
	req.Header.Set("Idempotency-Key", key)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	return res.StatusCode, res.Body.Close()
}

func TestDompetDepositBayarDanTarik(t *testing.T) {
	owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, owner, 0)

	topup(t, customer, 1_000_000)
	assert.EqualValues(t, 1_000_000, balanceOf(t, customer))
	over := call(t, http.StatusUnprocessableEntity, http.MethodPost, "/wallet/topups", customer.Token, map[string]any{"amount": 1_100_000, "currency": "IDR"})
	assert.Equal(t, "BALANCE_LIMIT", over.code(), "tanpa KYC maksimal Rp2 juta")

	b := decode[created](t, call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, withMethod(s, 9, 11, "balance")))
	assert.Equal(t, "CONFIRMED", findBooking(t, customer, b.Booking.ID).Status)
	assert.Equal(t, 1_000_000-paid(2), balanceOf(t, customer))

	// Saldo kurang: ditolak, saldo utuh, dan slotnya bisa dipakai lagi.
	before := balanceOf(t, customer)
	big := call(t, http.StatusConflict, http.MethodPost, "/bookings", customer.Token, withMethod(s, 11, 21, "balance"))
	assert.Equal(t, "BALANCE_INSUFFICIENT", big.code())
	assert.Equal(t, before, balanceOf(t, customer))

	// Service mati setelah saldo terpotong tapi sebelum konfirmasi: saldonya kembali sekali pada putaran berikutnya.
	lost := decode[created](t, call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, withMethod(s, 13, 14, "balance")))
	bookingSQL(t, `UPDATE bookings SET status = 'PENDING_PAYMENT', paid_at = NULL, invoice_number = NULL, created_at = now() - interval '3 minutes' WHERE id = $1`, lost.Booking.ID)
	other := newSpace(t, owner, 0)
	for range 2 { // Pembayaran saldo yang gagal ikut menjalankan pembersihannya.
		failed := call(t, http.StatusConflict, http.MethodPost, "/bookings", customer.Token, withMethod(other, 9, 21, "balance"))
		assert.Equal(t, "BALANCE_INSUFFICIENT", failed.code())
	}
	assert.Equal(t, before, balanceOf(t, customer))
	assert.Equal(t, "CANCELLED", findBooking(t, customer, lost.Booking.ID).Status)

	// Kartu kredit: kena 2%, dan pembatalannya tidak menambah saldo.
	card := decode[created](t, call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, withMethod(s, 11, 13, "card")))
	assert.Equal(t, paid(2)+(paid(2)*2+50)/100, card.Booking.TotalPrice)
	payCheckout(t, card.PaymentURL)
	call(t, http.StatusOK, http.MethodPost, "/bookings/"+card.Booking.ID+"/cancel", customer.Token, map[string]string{"reason": "uji kartu"})
	assert.Equal(t, before, balanceOf(t, customer), "refund kartu tidak masuk saldo")

	// Penarikan: wajib KYC, lalu rekening.
	status, err := withdraw(customer, 100_000, rand.Text())
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, status, "belum KYC")
	k := submitKYC(t, customer)
	call(t, http.StatusOK, http.MethodPatch, "/admin/kyc/"+k.ID+"/review", superadmin(t).Token, map[string]string{"status": "VERIFIED"})
	call(t, http.StatusCreated, http.MethodPost, "/bank-accounts/link", customer.Token, map[string]string{"bank_code": "BCA", "account_number": "1234567890"})

	// Sepuluh penarikan paralel: hanya sebanyak yang muat di saldo.
	each := before / 3
	got := parallel(t, 10, func(int) (int, error) { return withdraw(customer, each, rand.Text()) })
	assert.Equal(t, map[int]int{http.StatusCreated: 3, http.StatusConflict: 7}, got)
	assert.Equal(t, before-3*each, balanceOf(t, customer))

	// Kunci yang sama dikirim berkali-kali memotong sekali.
	topup(t, customer, 100_000)
	start, key := balanceOf(t, customer), rand.Text()
	got = parallel(t, 5, func(int) (int, error) { return withdraw(customer, 60_000, key) })
	assert.Equal(t, map[int]int{http.StatusCreated: 5}, got)
	assert.Equal(t, start-60_000, balanceOf(t, customer))
	status, err = withdraw(customer, 70_000, key)
	require.NoError(t, err)
	assert.Equal(t, http.StatusConflict, status, "kunci sama, nominal lain")

	// Ditolak admin berkali-kali sekaligus: saldo kembali sekali.
	var id string
	for _, w := range get[[]struct {
		ID     string `json:"id"`
		UserID string `json:"user_id"`
		Amount int64  `json:"amount"`
	}](t, "/admin/withdrawals", superadmin(t).Token) {
		if w.UserID == customer.User.ID && w.Amount == 60_000 {
			id = w.ID
		}
	}
	require.NotEmpty(t, id)
	admin := superadmin(t).Token
	got = parallel(t, 6, func(int) (int, error) {
		status, _, err := send(http.MethodPatch, gatewayURL+"/api/v1/admin/withdrawals/"+id, admin, map[string]string{"status": "REJECTED", "note": "uji"})
		return status, err
	})
	assert.Equal(t, map[int]int{http.StatusOK: 1, http.StatusConflict: 5}, got)
	assert.Equal(t, start, balanceOf(t, customer))
}

// Booking saldo dibuat paralel dengan saldo yang hanya cukup untuk satu: satu lunas, saldo tidak pernah minus.
func TestBayarSaldoBersamaan(t *testing.T) {
	owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
	spaces := []space{newSpace(t, owner, 0), newSpace(t, owner, 0), newSpace(t, owner, 0)}
	topup(t, customer, paid(2)+1000)

	got := parallel(t, 3, func(i int) (int, error) {
		status, _, err := send(http.MethodPost, gatewayURL+"/api/v1/bookings", customer.Token, withMethod(spaces[i], 9, 11, "balance"))
		return status, err
	})
	assert.Equal(t, map[int]int{http.StatusCreated: 1, http.StatusConflict: 2}, got)
	assert.EqualValues(t, 1000, balanceOf(t, customer))

	conn, err := pgx.Connect(t.Context(), bookingDSN)
	require.NoError(t, err)
	defer conn.Close(t.Context())
	var confirmed int
	require.NoError(t, conn.QueryRow(t.Context(), `SELECT count(*) FROM bookings WHERE renter_id = $1 AND status = 'CONFIRMED'`, customer.User.ID).Scan(&confirmed))
	assert.Equal(t, 1, confirmed)
}

// Webhook deposit yang datang bersamaan menambah saldo satu kali, dan tanda tangan palsu ditolak.
func TestWebhookDepositBersamaan(t *testing.T) {
	customer := register(t, "RENTER")
	call(t, http.StatusCreated, http.MethodPost, "/wallet/topups", customer.Token, map[string]any{"amount": 250_000, "currency": "IDR"})
	conn, err := pgx.Connect(t.Context(), schemaDSN("auth"))
	require.NoError(t, err)
	defer conn.Close(t.Context())
	var id, ref string
	require.NoError(t, conn.QueryRow(t.Context(), `SELECT id::text, payment_ref FROM balance_topups WHERE user_id = $1`, customer.User.ID).Scan(&id, &ref))
	body, err := json.Marshal(map[string]any{"payment_ref": ref, "booking_id": id, "amount": 250_000, "currency": "IDR", "status": "PAID"})
	require.NoError(t, err)
	send := func(secret string) (int, error) {
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write(body)
		req, err := http.NewRequest(http.MethodPost, authURL+"/internal/webhooks/topup", bytes.NewReader(body))
		if err != nil {
			return 0, err
		}
		req.Header.Set("X-Webhook-Signature", hex.EncodeToString(mac.Sum(nil)))
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			return 0, err
		}
		return res.StatusCode, res.Body.Close()
	}
	status, err := send("secret-palsu")
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, status)
	got := parallel(t, 10, func(int) (int, error) { return send(webhookSecret) })
	assert.Equal(t, map[int]int{http.StatusOK: 10}, got)
	assert.EqualValues(t, 250_000, balanceOf(t, customer))
}

// Tagihan deposit berlaku 24 jam: pembayaran sesudahnya tidak menambah saldo.
func TestDepositKedaluwarsa(t *testing.T) {
	customer := register(t, "RENTER")
	e := call(t, http.StatusCreated, http.MethodPost, "/wallet/topups", customer.Token, map[string]any{"amount": 250_000, "currency": "IDR"})
	conn, err := pgx.Connect(t.Context(), schemaDSN("auth"))
	require.NoError(t, err)
	defer conn.Close(t.Context())
	_, err = conn.Exec(t.Context(), `UPDATE balance_topups SET created_at = now() - interval '25 hours' WHERE user_id = $1`, customer.User.ID)
	require.NoError(t, err)
	res, err := http.PostForm(decode[struct {
		URL string `json:"payment_url"`
	}](t, e).URL, url.Values{"result": {"success"}})
	require.NoError(t, err)
	defer res.Body.Close()
	assert.Equal(t, http.StatusBadGateway, res.StatusCode)
	assert.Zero(t, balanceOf(t, customer))
	var status string
	require.NoError(t, conn.QueryRow(t.Context(), `SELECT status FROM balance_topups WHERE user_id = $1`, customer.User.ID).Scan(&status))
	assert.Equal(t, "FAILED", status)
}

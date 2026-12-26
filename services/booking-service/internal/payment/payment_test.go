package payment

import (
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/booking-service/internal/config"
)

const booking = "11111111-1111-4111-8111-111111111111"

func charge(currency string, amount int64) Charge {
	return Charge{BookingID: booking, Description: "Ruang Gema, 2 jam", Currency: currency, ReturnURL: "https://app.test/my-bookings", Amount: amount, ExpiresIn: 15 * time.Minute}
}

// gateway adalah server tiruan yang memeriksa satu request lalu menjawab reply.
func gateway(t *testing.T, path, reply string, check func(r *http.Request, body string)) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, path, r.URL.Path)
		body, _ := io.ReadAll(r.Body)
		check(r, string(body))
		_, _ = io.WriteString(w, reply)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestNewMemilihDariKonfigurasi(t *testing.T) {
	for name, want := range map[string]PaymentProvider{"dummy": dummy{}, "midtrans": midtrans{}, "xendit": xendit{}, "stripe": stripe{}} {
		p := New(config.Config{Payment: config.Payment{Provider: name}})
		assert.IsType(t, want, p)
		assert.Equal(t, name != "dummy", p.ChargesMoney(), name)
	}
}

func TestMidtrans(t *testing.T) {
	m := midtrans{serverKey: "server-uji"}
	m.url = gateway(t, "/snap/v1/transactions", `{"token":"x","redirect_url":"https://pay.test/x"}`, func(r *http.Request, body string) {
		user, _, _ := r.BasicAuth()
		assert.Equal(t, "server-uji", user)
		assert.JSONEq(t, `{"transaction_details":{"order_id":"`+booking+`","gross_amount":350000},"credit_card":{"secure":true},
			"expiry":{"unit":"minutes","duration":15},"callbacks":{"finish":"https://app.test/my-bookings"}}`, body)
	})
	got, err := m.CreateCharge(t.Context(), charge("IDR", 350_000))
	require.NoError(t, err)
	assert.Equal(t, Checkout{booking, "https://pay.test/x"}, got)

	notify := func(status, fraud, key string) (Event, error) {
		sum := sha512.Sum512([]byte(booking + "200" + "350000.00" + key))
		return m.ParseWebhook(nil, fmt.Appendf(nil, `{"order_id":%q,"status_code":"200","gross_amount":"350000.00","currency":"IDR","transaction_status":%q,"fraud_status":%q,"signature_key":%q}`,
			booking, status, fraud, hex.EncodeToString(sum[:])))
	}
	paid := Event{booking, booking, 350_000, "IDR", Paid}
	for _, tc := range []struct{ status, fraud string }{{"settlement", ""}, {"capture", "accept"}} {
		e, err := notify(tc.status, tc.fraud, "server-uji")
		require.NoError(t, err)
		assert.Equal(t, paid, e, tc.status)
	}
	e, err := notify("expire", "", "server-uji")
	require.NoError(t, err)
	assert.Equal(t, Failed, e.Status)
	for _, tc := range [][2]string{{"pending", ""}, {"capture", "challenge"}, {"deny", "deny"}} {
		_, err := notify(tc[0], tc[1], "server-uji")
		assert.ErrorIs(t, err, ErrIgnored, tc[0])
	}
	_, err = notify("settlement", "", "kunci-lain")
	assert.ErrorIs(t, err, ErrSignature)
	_, err = m.ParseWebhook(nil, []byte(`{}`))
	assert.ErrorIs(t, err, ErrSignature)
}

func TestXendit(t *testing.T) {
	x := xendit{secretKey: "xnd-uji", callbackToken: "token-uji"}
	x.url = gateway(t, "/v2/invoices", `{"id":"inv-1","invoice_url":"https://pay.test/inv-1"}`, func(r *http.Request, body string) {
		user, _, _ := r.BasicAuth()
		assert.Equal(t, "xnd-uji", user)
		assert.JSONEq(t, `{"external_id":"`+booking+`","amount":350000,"currency":"IDR","description":"Ruang Gema, 2 jam","invoice_duration":900,
			"success_redirect_url":"https://app.test/my-bookings","failure_redirect_url":"https://app.test/my-bookings"}`, body)
	})
	got, err := x.CreateCharge(t.Context(), charge("IDR", 350_000))
	require.NoError(t, err)
	assert.Equal(t, Checkout{"inv-1", "https://pay.test/inv-1"}, got)

	notify := func(token, status string) (Event, error) {
		h := http.Header{}
		h.Set("x-callback-token", token)
		return x.ParseWebhook(h, fmt.Appendf(nil, `{"id":"inv-1","external_id":%q,"status":%q,"amount":350000,"currency":"IDR"}`, booking, status))
	}
	for status, want := range map[string]string{"PAID": Paid, "SETTLED": Paid, "EXPIRED": Failed} {
		e, err := notify("token-uji", status)
		require.NoError(t, err)
		assert.Equal(t, Event{"inv-1", booking, 350_000, "IDR", want}, e)
	}
	_, err = notify("token-uji", "PENDING")
	assert.ErrorIs(t, err, ErrIgnored)
	for _, token := range []string{"", "token-lain"} {
		_, err = notify(token, "PAID")
		assert.ErrorIs(t, err, ErrSignature)
	}
}

func TestStripe(t *testing.T) {
	s := stripe{secretKey: "sk-uji", webhookSecret: "whsec-uji"}
	for _, tc := range []struct {
		currency, unit string
		amount         int64
	}{{"AUD", "12000", 120}, {"JPY", "8000", 8000}, {"IDR", "35000000", 350_000}} {
		s.url = gateway(t, "/v1/checkout/sessions", `{"id":"cs_1","url":"https://checkout.test/cs_1"}`, func(r *http.Request, body string) {
			r.Body = io.NopCloser(strings.NewReader(body))
			assert.Equal(t, "Bearer sk-uji", r.Header.Get("Authorization"))
			assert.Equal(t, strings.ToLower(tc.currency), r.PostFormValue("line_items[0][price_data][currency]"))
			assert.Equal(t, tc.unit, r.PostFormValue("line_items[0][price_data][unit_amount]"), "%s dihitung dalam satuan terkecil", tc.currency)
			assert.Equal(t, booking, r.PostFormValue("client_reference_id"))
			expires, _ := strconv.ParseInt(r.PostFormValue("expires_at"), 10, 64)
			assert.GreaterOrEqual(t, time.Until(time.Unix(expires, 0)), 30*time.Minute, "batas minimal Stripe")
		})
		got, err := s.CreateCharge(t.Context(), charge(tc.currency, tc.amount))
		require.NoError(t, err)
		assert.Equal(t, Checkout{"cs_1", "https://checkout.test/cs_1"}, got)
	}
	_, err := s.CreateCharge(t.Context(), charge("USD", 1))
	assert.Error(t, err)

	notify := func(at time.Time, secret, event, status string) (Event, error) {
		body, _ := json.Marshal(map[string]any{"type": event, "data": map[string]any{"object": map[string]any{
			"id": "cs_1", "client_reference_id": booking, "amount_total": 12000, "currency": "aud", "payment_status": status}}})
		ts := strconv.FormatInt(at.Unix(), 10)
		h := http.Header{}
		h.Set("Stripe-Signature", "t="+ts+",v1=lama,v1="+Sign(secret, append([]byte(ts+"."), body...)))
		return s.ParseWebhook(h, body)
	}
	now := time.Now()
	e, err := notify(now, "whsec-uji", "checkout.session.completed", "paid")
	require.NoError(t, err)
	assert.Equal(t, Event{"cs_1", booking, 120, "AUD", Paid}, e)
	e, err = notify(now, "whsec-uji", "checkout.session.expired", "unpaid")
	require.NoError(t, err)
	assert.Equal(t, Failed, e.Status)
	for _, tc := range [][2]string{{"checkout.session.completed", "unpaid"}, {"customer.created", ""}} {
		_, err = notify(now, "whsec-uji", tc[0], tc[1])
		assert.ErrorIs(t, err, ErrIgnored, tc[0])
	}
	_, err = notify(now, "whsec-lain", "checkout.session.completed", "paid")
	assert.ErrorIs(t, err, ErrSignature)
	_, err = notify(now.Add(-time.Hour), "whsec-uji", "checkout.session.completed", "paid")
	assert.ErrorIs(t, err, ErrSignature, "webhook lama tidak bisa diputar ulang")
	_, err = s.ParseWebhook(http.Header{}, []byte(`{}`))
	assert.ErrorIs(t, err, ErrSignature)
}

func TestAlamatPembayaranHarusHTTPS(t *testing.T) {
	for _, address := range []string{"", "http://pay.test", "javascript:alert(1)", "/checkout"} {
		_, err := checkout("ref", address, nil)
		assert.Error(t, err, address)
	}
}

func TestDummyMemeriksaTandaTangan(t *testing.T) {
	d := dummy{webhookSecret: "rahasia"}
	body := []byte(`{"payment_ref":"PAY-1","booking_id":"` + booking + `","amount":5,"currency":"IDR","status":"PAID"}`)
	h := http.Header{}
	_, err := d.ParseWebhook(h, body)
	assert.ErrorIs(t, err, ErrSignature)
	h.Set(SignatureHeader, Sign("rahasia", body))
	e, err := d.ParseWebhook(h, body)
	require.NoError(t, err)
	assert.Equal(t, Event{"PAY-1", booking, 5, "IDR", Paid}, e)
}

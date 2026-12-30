package payment

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Checkout Session Stripe berlaku 30 menit sampai 24 jam, jadi bisa lebih lama daripada slot yang ditahan.
// Pembayaran yang masuk setelah slotnya lepas dikembalikan ke saldo customer oleh Bookings.ApplyPayment.
const (
	stripeMinExpiry = 31 * time.Minute // satu menit cadangan untuk selisih jam dengan server Stripe
	stripeTolerance = 5 * time.Minute
)

// Stripe menghitung dalam satuan terkecil. Yen tidak punya sen; rupiah dan dolar dikali 100.
var stripeUnit = map[string]int64{"IDR": 100, "AUD": 100, "JPY": 1, "MYR": 100, "SGD": 100}

// stripe memakai Checkout Session: https://docs.stripe.com/api/checkout/sessions/create
type stripe struct {
	balanceRefunds
	url, secretKey, webhookSecret string
}

func (s stripe) CreateCharge(ctx context.Context, c Charge) (Checkout, error) {
	unit := stripeUnit[c.Currency]
	if unit == 0 {
		return Checkout{}, fmt.Errorf("mata uang %s belum didukung untuk Stripe", c.Currency)
	}
	form := url.Values{
		"mode": {"payment"}, "client_reference_id": {c.BookingID}, "success_url": {c.ReturnURL}, "cancel_url": {c.ReturnURL},
		"expires_at":                                     {strconv.FormatInt(time.Now().Add(max(c.ExpiresIn, stripeMinExpiry)).Unix(), 10)},
		"line_items[0][quantity]":                        {"1"},
		"line_items[0][price_data][currency]":            {strings.ToLower(c.Currency)},
		"line_items[0][price_data][unit_amount]":         {strconv.FormatInt(c.Amount*unit, 10)},
		"line_items[0][price_data][product_data][name]": {c.Description},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.url+"/v1/checkout/sessions", strings.NewReader(form.Encode()))
	if err != nil {
		return Checkout{}, err
	}
	req.Header.Set("Authorization", "Bearer "+s.secretKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Idempotency-Key", c.BookingID)
	var out struct{ ID, URL string }
	err = do(req, &out)
	return checkout(out.ID, out.URL, err)
}

func (s stripe) ParseWebhook(h http.Header, body []byte) (Event, error) {
	if !s.signed(h.Get("Stripe-Signature"), body) {
		return Event{}, ErrSignature
	}
	var in struct {
		Type string `json:"type"`
		Data struct {
			Object struct {
				ID            string `json:"id"`
				BookingID     string `json:"client_reference_id"`
				AmountTotal   int64  `json:"amount_total"`
				Currency      string `json:"currency"`
				PaymentStatus string `json:"payment_status"`
			} `json:"object"`
		} `json:"data"`
	}
	if json.Unmarshal(body, &in) != nil {
		return Event{}, ErrPayload
	}
	o := in.Data.Object
	e := Event{PaymentRef: o.ID, BookingID: o.BookingID, Currency: strings.ToUpper(o.Currency)}
	switch {
	case in.Type == "checkout.session.async_payment_succeeded", in.Type == "checkout.session.completed" && o.PaymentStatus == "paid":
		e.Status = Paid
	case in.Type == "checkout.session.expired", in.Type == "checkout.session.async_payment_failed":
		e.Status = Failed
	default:
		return e, ErrIgnored
	}
	unit := stripeUnit[e.Currency]
	if unit == 0 || o.AmountTotal%unit != 0 {
		return e, ErrPayload
	}
	e.Amount = o.AmountTotal / unit
	return e, nil
}

// signed memeriksa header "t=<waktu>,v1=<hmac>": https://docs.stripe.com/webhooks/signature
func (s stripe) signed(header string, body []byte) bool {
	var at string
	var signatures []string
	for part := range strings.SplitSeq(header, ",") {
		key, value, _ := strings.Cut(strings.TrimSpace(part), "=")
		switch key {
		case "t":
			at = value
		case "v1":
			signatures = append(signatures, value)
		}
	}
	sec, err := strconv.ParseInt(at, 10, 64)
	if err != nil || time.Since(time.Unix(sec, 0)).Abs() > stripeTolerance {
		return false
	}
	payload := append([]byte(at+"."), body...)
	for _, sig := range signatures {
		if VerifySignature(s.webhookSecret, payload, sig) {
			return true
		}
	}
	return false
}

// Window adalah lama tagihan bisa dibayar di gateway. Stripe tidak menerima yang lebih pendek dari stripeMinExpiry.
func Window(provider string, hold time.Duration) time.Duration {
	if provider == "stripe" {
		return max(hold, stripeMinExpiry)
	}
	return hold
}

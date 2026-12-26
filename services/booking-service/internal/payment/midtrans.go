package payment

import (
	"context"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"math"
	"net/http"
	"strconv"
	"strings"
)

// midtrans memakai Snap. ID booking menjadi order_id, sekaligus referensi pembayarannya.
// https://docs.midtrans.com/reference/backend-integration dan https://docs.midtrans.com/reference/handle-notifications
type midtrans struct {
	balanceRefunds
	url, serverKey string
}

func (m midtrans) CreateCharge(ctx context.Context, c Charge) (Checkout, error) {
	var out struct {
		RedirectURL string `json:"redirect_url"`
	}
	err := postJSON(ctx, m.url+"/snap/v1/transactions", m.serverKey, map[string]any{
		"transaction_details": map[string]any{"order_id": c.BookingID, "gross_amount": c.Amount},
		"credit_card":         map[string]bool{"secure": true},
		"expiry":              map[string]any{"unit": "minutes", "duration": int(math.Ceil(c.ExpiresIn.Minutes()))},
		"callbacks":           map[string]string{"finish": c.ReturnURL},
	}, &out)
	return checkout(c.BookingID, out.RedirectURL, err)
}

func (m midtrans) ParseWebhook(_ http.Header, body []byte) (Event, error) {
	var in struct {
		OrderID      string `json:"order_id"`
		StatusCode   string `json:"status_code"`
		GrossAmount  string `json:"gross_amount"`
		SignatureKey string `json:"signature_key"`
		Status       string `json:"transaction_status"`
		Fraud        string `json:"fraud_status"`
		Currency     string `json:"currency"`
	}
	if json.Unmarshal(body, &in) != nil {
		return Event{}, ErrPayload
	}
	sum := sha512.Sum512([]byte(in.OrderID + in.StatusCode + in.GrossAmount + m.serverKey))
	if subtle.ConstantTimeCompare([]byte(hex.EncodeToString(sum[:])), []byte(strings.ToLower(in.SignatureKey))) != 1 {
		return Event{}, ErrSignature
	}
	// Notifikasi rupiah selalu memakai dua desimal nol, misalnya "175000.00".
	amount, err := strconv.ParseInt(strings.TrimSuffix(in.GrossAmount, ".00"), 10, 64)
	if err != nil || in.Currency != "" && in.Currency != "IDR" {
		return Event{}, ErrPayload
	}
	e := Event{PaymentRef: in.OrderID, BookingID: in.OrderID, Amount: amount, Currency: "IDR"}
	switch {
	case in.Status == "settlement", in.Status == "capture" && in.Fraud == "accept":
		e.Status = Paid
	case in.Status == "expire", in.Status == "cancel":
		e.Status = Failed
	default: // pending, atau deny: customer masih bisa mencoba metode lain di halaman yang sama.
		return e, ErrIgnored
	}
	return e, nil
}

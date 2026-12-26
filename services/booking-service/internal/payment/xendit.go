package payment

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"net/http"
)

// xendit memakai Invoice API (POST /v2/invoices). Webhook-nya tidak ditandatangani; Xendit mengirim token tetap dari dashboard.
type xendit struct {
	balanceRefunds
	url, secretKey, callbackToken string
}

func (x xendit) CreateCharge(ctx context.Context, c Charge) (Checkout, error) {
	var out struct {
		ID         string `json:"id"`
		InvoiceURL string `json:"invoice_url"`
	}
	err := postJSON(ctx, x.url+"/v2/invoices", x.secretKey, map[string]any{
		"external_id": c.BookingID, "amount": c.Amount, "currency": c.Currency, "description": c.Description,
		"invoice_duration": int(c.ExpiresIn.Seconds()), "success_redirect_url": c.ReturnURL, "failure_redirect_url": c.ReturnURL,
	}, &out)
	return checkout(out.ID, out.InvoiceURL, err)
}

func (x xendit) ParseWebhook(h http.Header, body []byte) (Event, error) {
	if subtle.ConstantTimeCompare([]byte(h.Get("X-Callback-Token")), []byte(x.callbackToken)) != 1 {
		return Event{}, ErrSignature
	}
	var in struct {
		ID         string  `json:"id"`
		ExternalID string  `json:"external_id"`
		Status     string  `json:"status"`
		Amount     float64 `json:"amount"`
		Currency   string  `json:"currency"`
	}
	if json.Unmarshal(body, &in) != nil || in.Amount != float64(int64(in.Amount)) {
		return Event{}, ErrPayload
	}
	e := Event{PaymentRef: in.ID, BookingID: in.ExternalID, Amount: int64(in.Amount), Currency: in.Currency}
	switch in.Status {
	case "PAID", "SETTLED":
		e.Status = Paid
	case "EXPIRED":
		e.Status = Failed
	default:
		return e, ErrIgnored
	}
	return e, nil
}

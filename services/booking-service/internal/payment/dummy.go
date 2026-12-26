package payment

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
)

const SignatureHeader = "X-Webhook-Signature"

// dummy memakai payment-mock-service. Webhook-nya datang dari network internal, bukan lewat api-gateway.
type dummy struct {
	balanceRefunds
	url, publicURL, webhookSecret string
}

func (dummy) ChargesMoney() bool { return false }

func (d dummy) CreateCharge(ctx context.Context, c Charge) (Checkout, error) {
	body, err := json.Marshal(map[string]any{
		"booking_id": c.BookingID, "amount": c.Amount, "currency": c.Currency, "description": c.Description, "return_url": c.ReturnURL,
	})
	if err != nil {
		return Checkout{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.url+"/api/v1/charges", bytes.NewReader(body))
	if err != nil {
		return Checkout{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(SignatureHeader, Sign(d.webhookSecret, body))
	var out struct {
		Data struct {
			PaymentRef   string `json:"payment_ref"`
			CheckoutPath string `json:"checkout_path"`
		} `json:"data"`
	}
	if err = do(req, &out); err == nil && out.Data.PaymentRef == "" {
		err = errors.New("payment gateway tidak mengembalikan payment_ref")
	}
	return Checkout{out.Data.PaymentRef, d.publicURL + out.Data.CheckoutPath}, err
}

func (d dummy) ParseWebhook(h http.Header, body []byte) (e Event, err error) {
	if !VerifySignature(d.webhookSecret, body, h.Get(SignatureHeader)) {
		return e, ErrSignature
	}
	if json.Unmarshal(body, &e) != nil {
		return e, ErrPayload
	}
	return e, nil
}

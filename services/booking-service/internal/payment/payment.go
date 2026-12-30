// Package payment menghubungkan booking dengan payment gateway yang dipilih lewat PAYMENT_PROVIDER.
package payment

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"lockinspace/booking-service/internal/config"
	"lockinspace/booking-service/internal/models"
)

const (
	Paid   = "PAID"
	Failed = "FAILED"

	// InternalSignatureHeader berisi HMAC-SHA256 dari body dengan JWT_SECRET, yang dimiliki bersama auth-service.
	InternalSignatureHeader = "X-Internal-Signature"
)

var (
	ErrSignature = errors.New("tanda tangan webhook tidak valid")
	ErrPayload   = errors.New("payload webhook tidak valid")
	// ErrIgnored: webhook-nya sah tapi belum mengubah apa pun, misalnya pembayaran masih menunggu.
	ErrIgnored = errors.New("webhook tidak perlu diproses")
)

// Charge adalah tagihan satu booking. Amount dalam satuan utuh mata uangnya: rupiah, dolar, atau yen.
type Charge struct {
	BookingID, Description, Currency, ReturnURL string
	Amount                                      int64
	ExpiresIn                                   time.Duration
	Method                                      string // hanya dipakai pembayaran simulasi
}

type Checkout struct{ Ref, URL string }

// Event adalah hasil pembayaran dari webhook. Ref dan Amount dicocokkan lagi dengan booking-nya.
type Event struct {
	PaymentRef string `json:"payment_ref"`
	BookingID  string `json:"booking_id"`
	Amount     int64  `json:"amount"`
	Currency   string `json:"currency"`
	Status     string `json:"status"` // Paid atau Failed
}

// PaymentProvider adalah satu payment gateway. Aturan booking tidak bergantung pada penyedianya.
type PaymentProvider interface {
	CreateCharge(ctx context.Context, c Charge) (Checkout, error)
	// ParseWebhook memeriksa keaslian webhook sebelum membaca isinya.
	ParseWebhook(h http.Header, body []byte) (Event, error)
	// Refund mengembalikan uang satu booking. first false berarti booking ini sudah pernah di-refund.
	Refund(ctx context.Context, r models.Refund) (first bool, err error)
	// ChargesMoney false untuk simulasi: pembayaran yang ditolak booking-service tidak pernah menarik uang.
	ChargesMoney() bool
}

// New memilih penyedia. Kunci dan mata uangnya sudah diperiksa config.Load.
func New(cfg config.Config) PaymentProvider {
	refunds := balanceRefunds{cfg.AuthServiceURL, cfg.JWTSecret}
	switch p := cfg.Payment; p.Provider {
	case "midtrans":
		return midtrans{refunds, p.MidtransSnapURL, p.MidtransServerKey}
	case "xendit":
		return xendit{refunds, "https://api.xendit.co", p.XenditSecretKey, p.XenditCallbackToken}
	case "stripe":
		return stripe{refunds, "https://api.stripe.com", p.StripeSecretKey, p.StripeWebhookSecret}
	}
	return dummy{refunds, cfg.PaymentURL, cfg.PublicPaymentURL, cfg.WebhookSecret}
}

// balanceRefunds memasukkan refund ke customer_balance di auth-service. Semua penyedia memakainya, karena refund LockinSpace
// berupa saldo. Penyedia yang ingin mengembalikan ke kartu cukup menimpa method Refund.
type balanceRefunds struct{ authURL, secret string }

// Refund aman diulang: auth-service hanya menambah saldo sekali untuk satu booking.
func (b balanceRefunds) Refund(ctx context.Context, r models.Refund) (bool, error) {
	body, err := json.Marshal(r)
	if err != nil {
		return false, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.authURL+"/internal/refunds", bytes.NewReader(body))
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(InternalSignatureHeader, Sign(b.secret, body))
	var out struct {
		Data struct {
			Credited bool `json:"credited"`
		} `json:"data"`
	}
	return out.Data.Credited, do(req, &out)
}

func (balanceRefunds) ChargesMoney() bool { return true }

// Sign menghasilkan HMAC-SHA256 dari body.
func Sign(secret string, body []byte) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write(body)
	return hex.EncodeToString(m.Sum(nil))
}

func VerifySignature(secret string, body []byte, signature string) bool {
	return hmac.Equal([]byte(Sign(secret, body)), []byte(signature))
}

// client tidak mengikuti redirect, supaya kunci API tidak ikut terkirim ke alamat lain.
var client = &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func do(req *http.Request, out any) error {
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return fmt.Errorf("%s membalas %s", req.URL.Host, res.Status)
	}
	return json.NewDecoder(res.Body).Decode(out)
}

// postJSON memakai basic auth dengan kunci sebagai username, seperti Midtrans dan Xendit.
func postJSON(ctx context.Context, url, key string, in, out any) error {
	body, err := json.Marshal(in)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.SetBasicAuth(key, "")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	return do(req, out)
}

// checkout menolak alamat pembayaran yang bukan https, karena browser customer langsung diarahkan ke sana.
func checkout(ref, address string, err error) (Checkout, error) {
	if err != nil {
		return Checkout{}, err
	}
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "https" || u.Host == "" || strings.TrimSpace(ref) == "" {
		return Checkout{}, errors.New("payment gateway tidak mengembalikan alamat pembayaran yang sah")
	}
	return Checkout{ref, address}, nil
}

// ErrInsufficient: saldo customer tidak cukup untuk booking ini.
var ErrInsufficient = errors.New("saldo tidak cukup")

// Balance memotong dan mengembalikan saldo customer di auth-service.
type Balance struct{ authURL, secret string }

func NewBalance(cfg config.Config) Balance { return Balance{cfg.AuthServiceURL, cfg.JWTSecret} }

// Debit aman diulang untuk booking yang sama.
func (b Balance) Debit(ctx context.Context, userID, bookingID, currency, description string, amount int64) error {
	return b.post(ctx, "/internal/debits", map[string]any{"user_id": userID, "booking_id": bookingID, "amount": amount, "currency": currency, "description": description})
}

// Reverse mengembalikan saldo yang sempat terpotong, dan menolak pemotongan yang datang belakangan.
func (b Balance) Reverse(ctx context.Context, bookingID string) error {
	return b.post(ctx, "/internal/debits/reverse", map[string]any{"booking_id": bookingID})
}

func (b Balance) post(ctx context.Context, path string, in any) error {
	body, err := json.Marshal(in)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.authURL+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(InternalSignatureHeader, Sign(b.secret, body))
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusOK {
		return nil
	}
	var out struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if json.NewDecoder(res.Body).Decode(&out) == nil && out.Error.Code == "BALANCE_INSUFFICIENT" {
		return ErrInsufficient
	}
	return fmt.Errorf("auth-service membalas %s", res.Status)
}

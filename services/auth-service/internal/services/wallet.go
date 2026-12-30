package services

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
	"strings"
	"time"

	"lockinspace/auth-service/internal/config"
	"lockinspace/auth-service/internal/models"
)

var (
	ErrTopupOff       = errors.New("deposit belum tersedia di deployment ini")
	ErrWalletKYC      = errors.New("verifikasi identitas dulu sebelum menarik saldo")
	ErrWalletBank     = errors.New("tambahkan rekening bank dulu")
	ErrWalletCurrency = errors.New("rekening tidak menerima mata uang saldo ini")
	ErrMinAmount      = errors.New("nominal di bawah minimum")
)

type WalletStore interface {
	ByID(ctx context.Context, id string) (models.User, error)
	BankAccounts(ctx context.Context, userID string) ([]models.BankAccount, error)
	Bank(ctx context.Context, code string) (models.Bank, error)
	Debit(ctx context.Context, in models.Debit) error
	Reverse(ctx context.Context, bookingID string) (bool, error)
	CreateTopup(ctx context.Context, userID, currency string, amount, limit int64) (models.Topup, error)
	SetTopupRef(ctx context.Context, id, ref string) error
	SettleTopup(ctx context.Context, id, ref, currency string, amount int64, paid bool) error
	Withdrawals(ctx context.Context, userID string) ([]models.Withdrawal, error)
	CreateWithdrawal(ctx context.Context, w models.Withdrawal, key string) error
	DecideWithdrawal(ctx context.Context, id, adminID, status, note string) error
}

// Gateway: alamat payment simulasi untuk deposit. URL kosong berarti deposit dimatikan.
type Gateway struct{ URL, PublicURL, Secret, AppURL string }

type Wallet struct {
	store   WalletStore
	gateway Gateway
}

func NewWallet(store WalletStore, gateway Gateway) *Wallet { return &Wallet{store, gateway} }

// Summary adalah isi halaman dompet selain saldo dan mutasinya.
type Summary struct {
	Rules        []models.WalletRules `json:"rules"`
	Verified     bool                 `json:"verified"`
	TopupEnabled bool                 `json:"topup_enabled"`
	Withdrawals  []models.Withdrawal  `json:"withdrawals"`
}

func (w *Wallet) verified(ctx context.Context, userID string) (bool, error) {
	u, err := w.store.ByID(ctx, userID)
	return err == nil && u.KYCStatus != nil && *u.KYCStatus == models.KYCVerified, err
}

func (w *Wallet) Summary(ctx context.Context, userID string) (s Summary, err error) {
	if s.Verified, err = w.verified(ctx, userID); err != nil {
		return s, err
	}
	s.TopupEnabled = w.gateway.URL != ""
	for _, c := range []string{"IDR", "AUD", "JPY", "MYR", "SGD"} {
		r, _ := models.RulesFor(c, s.Verified)
		s.Rules = append(s.Rules, r)
	}
	list, err := w.store.Withdrawals(ctx, userID)
	s.Withdrawals = make([]models.Withdrawal, len(list))
	for i, x := range list {
		s.Withdrawals[i] = x.MaskedForOwner()
	}
	return s, err
}

// Topup membuat tagihan Virtual Account dan mengembalikan alamat pembayarannya. Saldo baru bertambah saat webhook-nya datang.
func (w *Wallet) Topup(ctx context.Context, userID, currency string, amount int64) (string, error) {
	if w.gateway.URL == "" {
		return "", ErrTopupOff
	}
	verified, err := w.verified(ctx, userID)
	if err != nil {
		return "", err
	}
	rules, ok := models.RulesFor(currency, verified)
	if !ok {
		return "", ErrWalletCurrency
	}
	if amount < rules.MinTopup {
		return "", ErrMinAmount
	}
	t, err := w.store.CreateTopup(ctx, userID, currency, amount, rules.MaxBalance)
	if err != nil {
		return "", err
	}
	body, err := json.Marshal(map[string]any{
		"booking_id": t.ID, "kind": "topup", "amount": amount, "currency": currency, "method": "va",
		"description": "Deposit saldo LockinSpace", "return_url": w.gateway.AppURL + "/my-balance",
	})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.gateway.URL+"/api/v1/charges", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Webhook-Signature", w.sign(body))
	res, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	var out struct {
		Data struct {
			PaymentRef   string `json:"payment_ref"`
			CheckoutPath string `json:"checkout_path"`
		} `json:"data"`
	}
	if res.StatusCode >= 300 || json.NewDecoder(res.Body).Decode(&out) != nil || out.Data.PaymentRef == "" {
		return "", fmt.Errorf("payment gateway membalas %s", res.Status)
	}
	return w.gateway.PublicURL + out.Data.CheckoutPath, w.store.SetTopupRef(ctx, t.ID, out.Data.PaymentRef)
}

func (w *Wallet) sign(body []byte) string {
	m := hmac.New(sha256.New, []byte(w.gateway.Secret))
	m.Write(body)
	return hex.EncodeToString(m.Sum(nil))
}

// VerifyWebhook menolak semua kalau secret-nya kosong.
func (w *Wallet) VerifyWebhook(body []byte, signature string) bool {
	return w.gateway.Secret != "" && hmac.Equal([]byte(w.sign(body)), []byte(signature))
}

func (w *Wallet) SettleTopup(ctx context.Context, id, ref, currency string, amount int64, paid bool) error {
	return w.store.SettleTopup(ctx, id, ref, currency, amount, paid)
}

// Withdraw mengajukan penarikan ke rekening utama. PIN sudah diperiksa middleware.
func (w *Wallet) Withdraw(ctx context.Context, userID, currency string, amount int64, key string) error {
	verified, err := w.verified(ctx, userID)
	if err != nil {
		return err
	}
	if !verified {
		return ErrWalletKYC
	}
	rules, ok := models.RulesFor(currency, true)
	if !ok {
		return ErrWalletCurrency
	}
	if amount < rules.MinWithdrawal {
		return ErrMinAmount
	}
	accounts, err := w.store.BankAccounts(ctx, userID)
	if err != nil {
		return err
	}
	for _, a := range accounts {
		if !a.IsPrimary || !a.IsVerified {
			continue
		}
		bank, err := w.store.Bank(ctx, a.BankCode)
		if err != nil {
			return err
		}
		if c, ok := config.CountryByCode(bank.Country); !ok || c.Currency != currency {
			return ErrWalletCurrency
		}
		return w.store.CreateWithdrawal(ctx, models.Withdrawal{UserID: userID, Currency: currency, Amount: amount, Fee: rules.WithdrawalFee,
			BankName: a.BankName, AccountNumber: a.AccountNumber, AccountHolder: a.HolderName}, key)
	}
	return ErrWalletBank
}

func (w *Wallet) Debit(ctx context.Context, in models.Debit) error { return w.store.Debit(ctx, in) }

func (w *Wallet) Reverse(ctx context.Context, bookingID string) (bool, error) {
	return w.store.Reverse(ctx, bookingID)
}

func (w *Wallet) Queue(ctx context.Context) ([]models.Withdrawal, error) { return w.store.Withdrawals(ctx, "") }

func (w *Wallet) Decide(ctx context.Context, id, adminID, status, note string) error {
	return w.store.DecideWithdrawal(ctx, id, adminID, status, strings.TrimSpace(note))
}

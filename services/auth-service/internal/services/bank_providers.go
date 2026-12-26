package services

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"lockinspace/auth-service/internal/config"
)

// BankQuery adalah rekening yang akan diperiksa. Panjang nomornya sudah cocok dengan negaranya.
type BankQuery struct{ Country, BankCode, Number, OwnerName string }

// BankCheck adalah hasil pemeriksaan. Verified false berarti rekeningnya disimpan tapi pemiliknya belum dikonfirmasi bank.
type BankCheck struct {
	HolderName, Ref string
	Verified        bool
}

// PaymentProvider memeriksa rekening bank. Tagihan, webhook, dan refund ada di PaymentProvider milik booking-service;
// keduanya dipilih dari PAYMENT_PROVIDER yang sama. Nomor yang ditolak bank dikembalikan sebagai InvalidError.
type PaymentProvider interface {
	VerifyBankAccount(ctx context.Context, q BankQuery) (BankCheck, error)
}

// NewPaymentProvider memilih penyedia. Namanya sudah diperiksa config.Load.
func NewPaymentProvider(c config.Payment) PaymentProvider {
	switch c.Provider {
	case "dummy":
		return DummyPaymentProvider{}
	case "midtrans":
		return midtransIris{c.MidtransIrisURL, c.MidtransIrisKey}
	}
	return unverifiedAccounts{}
}

// DummyPaymentProvider tidak menghubungi bank mana pun dan memakai nama akun sebagai nama pemilik rekening.
type DummyPaymentProvider struct{}

func (DummyPaymentProvider) VerifyBankAccount(_ context.Context, q BankQuery) (BankCheck, error) {
	return BankCheck{strings.ToUpper(q.OwnerName), "dummy_" + rand.Text(), true}, nil
}

// unverifiedAccounts dipakai untuk Xendit dan Stripe, yang tidak punya pemeriksaan nama pemilik rekening secara langsung.
type unverifiedAccounts struct{}

func (unverifiedAccounts) VerifyBankAccount(_ context.Context, q BankQuery) (BankCheck, error) {
	return BankCheck{HolderName: strings.ToUpper(q.OwnerName)}, nil
}

// providerClient tidak mengikuti redirect, supaya kunci API tidak ikut terkirim ke alamat lain.
var providerClient = &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// midtransIris: https://docs.midtrans.com/reference/validate-bank-account
// Kode bank dikirim dalam huruf kecil. Sebelum dipakai, cocokkan tabel banks dengan daftar bank di dashboard Iris.
type midtransIris struct{ baseURL, key string }

func (m midtransIris) VerifyBankAccount(ctx context.Context, q BankQuery) (BankCheck, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		m.baseURL+"/api/v1/account_validation?"+url.Values{"bank": {strings.ToLower(q.BankCode)}, "account": {q.Number}}.Encode(), nil)
	if err != nil {
		return BankCheck{}, err
	}
	req.SetBasicAuth(m.key, "")
	req.Header.Set("Accept", "application/json")
	res, err := providerClient.Do(req)
	if err != nil {
		// Error dari http.Client memuat URL, yang berisi nomor rekening.
		return BankCheck{}, fmt.Errorf("Midtrans tidak bisa dihubungi")
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusBadRequest, http.StatusNotFound:
		return BankCheck{}, InvalidError{"Rekening tidak ditemukan atau tidak aktif di bank ini"}
	default:
		return BankCheck{}, fmt.Errorf("Midtrans membalas %s", res.Status)
	}
	var out struct {
		ID   string `json:"id"`
		Name string `json:"account_name"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return BankCheck{}, err
	}
	if out.Name == "" {
		return BankCheck{}, fmt.Errorf("Midtrans tidak mengembalikan nama pemilik rekening")
	}
	return BankCheck{out.Name, out.ID, true}, nil
}

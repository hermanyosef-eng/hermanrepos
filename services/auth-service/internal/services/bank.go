package services

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"

	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
)

// BankCheck adalah hasil pemeriksaan rekening oleh payment gateway.
type BankCheck struct{ HolderName, Ref string }

// PaymentProvider memeriksa rekening bank. Implementasi sungguhan (misalnya Xendit atau Midtrans) cukup memenuhi interface ini
// lalu dipasang di cmd/main.go. Nomor yang ditolak dikembalikan sebagai InvalidError.
type PaymentProvider interface {
	VerifyBankAccount(ctx context.Context, bankCode, accountNumber, ownerName string) (BankCheck, error)
}

// DummyPaymentProvider tidak menghubungi bank mana pun: hanya memeriksa panjang nomor dan memakai nama akun sebagai nama pemilik.
type DummyPaymentProvider struct{}

// Panjang nomor rekening bank yang formatnya tetap.
var accountDigits = map[string]int{"BCA": 10, "BNI": 10, "BRI": 15, "BSI": 10, "MANDIRI": 13}

func (DummyPaymentProvider) VerifyBankAccount(_ context.Context, bankCode, number, ownerName string) (BankCheck, error) {
	if want, ok := accountDigits[bankCode]; ok && len(number) != want {
		return BankCheck{}, InvalidError{fmt.Sprintf("Nomor rekening bank ini harus %d digit", want)}
	}
	if len(number) < 8 || len(number) > 16 {
		return BankCheck{}, InvalidError{"Nomor rekening harus 8 sampai 16 digit"}
	}
	return BankCheck{HolderName: strings.ToUpper(ownerName), Ref: "dummy_" + rand.Text()}, nil
}

func (s *Identity) Banks(ctx context.Context) ([]models.Bank, error) { return s.store.Banks(ctx) }

// LinkBankAccount memeriksa rekening lewat payment gateway, lalu menyimpannya sebagai rekening utama.
func (s *Identity) LinkBankAccount(ctx context.Context, userID, bankCode, number string) (models.BankAccount, error) {
	number = strings.NewReplacer(" ", "", "-", "", ".", "").Replace(number)
	if number == "" || strings.Trim(number, "0123456789") != "" {
		return models.BankAccount{}, InvalidError{"Nomor rekening hanya boleh berisi angka"}
	}
	bank, err := s.store.Bank(ctx, bankCode)
	if errors.Is(err, repository.ErrNotFound) {
		return models.BankAccount{}, ErrBankUnknown
	}
	if err != nil {
		return models.BankAccount{}, err
	}
	u, err := s.store.ByID(ctx, userID)
	if err != nil {
		return models.BankAccount{}, err
	}
	check, err := s.payments.VerifyBankAccount(ctx, bank.Code, number, u.FullName)
	if err != nil {
		return models.BankAccount{}, err
	}
	saved, err := s.store.LinkBankAccount(ctx, userID, models.BankAccount{BankCode: bank.Code, BankName: bank.Name,
		AccountNumber: number, HolderName: check.HolderName, IsVerified: true, ProviderRef: check.Ref})
	return saved.Masked(), err
}

func (s *Identity) BankAccounts(ctx context.Context, userID string) ([]models.BankAccount, error) {
	list, err := s.store.BankAccounts(ctx, userID)
	for i := range list {
		list[i] = list[i].Masked()
	}
	return list, err
}

func (s *Identity) DeleteBankAccount(ctx context.Context, userID, id string) error {
	return s.store.DeleteBankAccount(ctx, userID, id)
}

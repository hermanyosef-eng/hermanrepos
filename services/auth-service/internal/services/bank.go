package services

import (
	"cmp"
	"context"
	"errors"
	"strings"

	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
)

// Banks mengembalikan bank di satu negara.
func (s *Identity) Banks(ctx context.Context, country string) ([]models.Bank, error) {
	return s.store.Banks(ctx, country)
}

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
	// Rekening harus di negara akunnya, karena payout mengikuti mata uang space-nya.
	country := cmp.Or(deref(u.RegisteredCountry), models.HomeCountry())
	if bank.Country != country {
		return models.BankAccount{}, ErrBankUnknown
	}
	if problem := models.CheckAccountNumber(country, bank.Code, number); problem != "" {
		return models.BankAccount{}, InvalidError{problem}
	}
	check, err := s.payments.VerifyBankAccount(ctx, BankQuery{country, bank.Code, number, u.FullName})
	if err != nil {
		return models.BankAccount{}, err
	}
	saved, err := s.store.LinkBankAccount(ctx, userID, models.BankAccount{BankCode: bank.Code, BankName: bank.Name,
		AccountNumber: number, HolderName: check.HolderName, IsVerified: check.Verified, ProviderRef: check.Ref})
	return saved.Masked(), err
}

func (s *Identity) BankAccounts(ctx context.Context, userID string) ([]models.BankAccount, error) {
	list, err := s.store.BankAccounts(ctx, userID)
	for i := range list {
		list[i] = list[i].Masked()
	}
	return list, err
}

// PayoutAccount mengembalikan rekening utama dengan nomor lengkap, hanya untuk booking-service. nil berarti belum ada rekening.
func (s *Identity) PayoutAccount(ctx context.Context, userID string) (*models.BankAccount, error) {
	list, err := s.store.BankAccounts(ctx, userID)
	for i := range list {
		if list[i].IsPrimary {
			return &list[i], err
		}
	}
	return nil, err
}

func (s *Identity) DeleteBankAccount(ctx context.Context, userID, id string) error {
	return s.store.DeleteBankAccount(ctx, userID, id)
}

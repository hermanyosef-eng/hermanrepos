package services

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"time"

	"lockinspace/booking-service/internal/models"
)

var (
	ErrPayoutKYC  = errors.New("identitas owner belum terverifikasi")
	ErrPayoutBank = errors.New("rekening bank belum diisi")
)

func (s *Bookings) bankAccount(ctx context.Context, userID string) (account *models.BankAccount, err error) {
	_, err = s.get(ctx, s.cfg.AuthServiceURL+"/internal/users/"+userID+"/bank-account", &account)
	return account, err
}

// payoutOwner membaca syarat menerima payout: identitas terverifikasi dan rekening tujuan.
func (s *Bookings) payoutOwner(ctx context.Context, ownerID string) (verified bool, account *models.BankAccount, err error) {
	users, err := s.users(ctx, ownerID)
	if err != nil {
		return false, nil, err
	}
	account, err = s.bankAccount(ctx, ownerID)
	return users[ownerID].KYCVerified, account, err
}

func (s *Bookings) OwnerPayouts(ctx context.Context, ownerID string) (out models.OwnerPayouts, err error) {
	if out.KYCVerified, out.BankAccount, err = s.payoutOwner(ctx, ownerID); err != nil {
		return out, err
	}
	if out.BankAccount != nil {
		out.BankAccount.AccountNumber = models.MaskAccount(out.BankAccount.AccountNumber)
	}
	if out.Balances, err = s.repo.PayoutBalances(ctx, ownerID); err != nil {
		return out, err
	}
	if len(out.Balances) == 0 {
		out.Balances = []models.PayoutBalance{{Currency: s.cfg.Region.Currency}}
	}
	if !out.KYCVerified { // Semua payout ditahan sampai identitasnya terverifikasi.
		for i := range out.Balances {
			out.Balances[i].Available = 0
		}
	}
	out.Payouts, err = s.repo.Payouts(ctx, ownerID, "")
	for i := range out.Payouts {
		out.Payouts[i] = out.Payouts[i].ForOwner()
	}
	return out, err
}

func (s *Bookings) RequestPayout(ctx context.Context, ownerID string, in models.PayoutInput) (models.Payout, error) {
	verified, account, err := s.payoutOwner(ctx, ownerID)
	switch {
	case err != nil:
		return models.Payout{}, err
	case !verified:
		return models.Payout{}, ErrPayoutKYC
	case account == nil:
		return models.Payout{}, ErrPayoutBank
	}
	payout := models.Payout{OwnerID: ownerID, BankName: account.BankName, AccountNumber: account.AccountNumber,
		AccountHolder: account.AccountHolder, Currency: cmp.Or(in.Currency, s.cfg.Region.Currency), Amount: in.Amount}
	if s.cfg.PayoutAutoTransfer { // Belum ada gateway transfer: dianggap terkirim.
		note := "Simulasi transfer otomatis"
		payout.Status, payout.AdminNote = models.PayoutPaid, &note
	}
	p, err := s.repo.CreatePayout(ctx, payout)
	return p.ForOwner(), err
}

func (s *Bookings) AdminPayouts(ctx context.Context, status string) ([]models.Payout, error) {
	list, err := s.repo.Payouts(ctx, "", status)
	if err != nil {
		return nil, err
	}
	s.nameOwners(ctx, list)
	return list, nil
}

// PayoutsBetween untuk unduhan bulanan admin.
func (s *Bookings) PayoutsBetween(ctx context.Context, from, to time.Time) ([]models.Payout, error) {
	list, err := s.repo.PayoutsBetween(ctx, from, to)
	if err == nil {
		s.nameOwners(ctx, list)
	}
	return list, err
}

func (s *Bookings) nameOwners(ctx context.Context, list []models.Payout) {
	ids := make([]string, len(list))
	for i, p := range list {
		ids[i] = p.OwnerID
	}
	users, err := s.users(ctx, ids...)
	if err != nil { // Nama hanya pelengkap; rekening tujuannya tetap lengkap.
		slog.Warn("nama owner tidak bisa dimuat", "err", err)
	}
	for i := range list {
		list[i].OwnerName = users[list[i].OwnerID].Name
	}
}

func (s *Bookings) DecidePayout(ctx context.Context, id, adminID string, d models.PayoutDecision) (models.Payout, error) {
	if errs := d.Normalize(); len(errs) > 0 {
		return models.Payout{}, InvalidInput(errs)
	}
	return s.repo.DecidePayout(ctx, id, adminID, d)
}

func (s *Bookings) Obligations(ctx context.Context, userID string) (models.Obligations, error) {
	return s.repo.Obligations(ctx, userID)
}

func (s *Bookings) SetHostActive(ctx context.Context, userID string, active bool) error {
	return s.repo.SetHostActive(ctx, userID, active)
}

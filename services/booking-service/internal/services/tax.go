package services

import (
	"context"

	"lockinspace/booking-service/internal/config"
	"lockinspace/booking-service/internal/models"
)

// Tax mengembalikan ringkasan saldo pajak beserta baris-barisnya.
func (s *Bookings) Tax(ctx context.Context, zone string) (models.Tax, []models.TaxEntry, error) {
	entries, err := s.repo.TaxEntries(ctx, zone)
	if err != nil {
		return models.Tax{}, nil, err
	}
	remittances, err := s.repo.Remittances(ctx)
	if err != nil {
		return models.Tax{}, nil, err
	}
	return models.Summarize(entries, remittances), entries, nil
}

func (s *Bookings) AddRemittance(ctx context.Context, m models.Remittance, adminID, zone string) error {
	return s.repo.AddRemittance(ctx, m, adminID, zone)
}

func (s *Bookings) VoidRemittance(ctx context.Context, id string) error {
	return s.repo.VoidRemittance(ctx, id)
}

// taxRate adalah tarif pajak untuk penjualan baru. PPN Indonesia hanya dipungut kalau superadmin menyalakannya.
func (s *Bookings) taxRate(ctx context.Context, country config.Country) (models.Rate, error) {
	if country.Code == "ID" {
		if on, err := s.repo.PPN(ctx); err != nil || !on {
			return 0, err
		}
	}
	return models.Fraction(country.TaxRate), nil
}

// retax memperbarui tarif booking sebelum membuat tagihan susulan, supaya mengikuti setelan PPN yang berlaku sekarang.
func (s *Bookings) retax(ctx context.Context, b *models.Booking) error {
	country, ok := config.CountryByCurrency(b.Currency)
	if !ok || country.Code != "ID" {
		return nil
	}
	var err error
	b.TaxRate, err = s.taxRate(ctx, country)
	return err
}

func (s *Bookings) PPN(ctx context.Context) (bool, error) { return s.repo.PPN(ctx) }

func (s *Bookings) SetPPN(ctx context.Context, on bool, adminID string) error {
	return s.repo.SetPPN(ctx, on, adminID)
}

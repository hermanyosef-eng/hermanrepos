package services

import (
	"context"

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

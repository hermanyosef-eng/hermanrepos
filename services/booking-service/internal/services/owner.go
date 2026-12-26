package services

import (
	"context"

	"lockinspace/booking-service/internal/models"
)

func spaceIDs(spaces []models.SpaceSummary) []string {
	ids := make([]string, len(spaces))
	for i, sp := range spaces {
		ids[i] = sp.ID
	}
	return ids
}

func (s *Bookings) Analytics(ctx context.Context, ownerID string) (models.Analytics, error) {
	out := models.Analytics{Spaces: []models.SpaceAnalytics{}}
	spaces, err := s.spacesByOwner(ctx, ownerID)
	if err != nil {
		return out, err
	}
	stats, err := s.repo.Stats(ctx, spaceIDs(spaces))
	if err != nil {
		return out, err
	}
	for _, sp := range spaces {
		st := stats[sp.ID]
		out.Spaces = append(out.Spaces, models.SpaceAnalytics{SpaceID: sp.ID, Title: sp.Title, Slug: sp.Slug, Views: sp.Views, SpaceStats: st})
		out.TotalViews += sp.Views
		out.TotalBookings += st.TotalBookings
		out.ActiveBookings += st.ActiveBookings
		out.PendingCancellations += st.PendingCancellations
	}
	out.Performance, err = s.performance(ctx, ownerID)
	return out, err
}

// holdPayouts menahan semua payout yang sudah siap, karena identitas owner belum terverifikasi.
func holdPayouts(f *models.Finance) {
	for i := range f.Totals {
		f.Totals[i].PendingPayout = f.Totals[i].TotalRevenue
	}
	for i := range f.Transactions {
		if f.Transactions[i].PayoutStatus == models.PayoutReady {
			f.Transactions[i].PayoutStatus = models.PayoutHeld
		}
	}
}

func (s *Bookings) Finance(ctx context.Context, ownerID string) (models.Finance, error) {
	spaces, err := s.spacesByOwner(ctx, ownerID)
	if err != nil {
		return models.Finance{}, err
	}
	f, err := s.repo.Finance(ctx, spaceIDs(spaces))
	if err != nil {
		return f, err
	}
	people := []string{ownerID}
	for _, t := range f.Transactions {
		people = append(people, t.CustomerID)
	}
	users, err := s.users(ctx, people...)
	if err != nil { // Tanpa data ini status payout hanya bisa ditebak.
		return models.Finance{}, err
	}
	for i := range f.Transactions {
		f.Transactions[i].CustomerName = users[f.Transactions[i].CustomerID].Name
	}
	f.KYCVerified = users[ownerID].KYCVerified
	if !f.KYCVerified {
		holdPayouts(&f)
	}
	return f, nil
}

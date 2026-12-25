package services

import (
	"context"
	"log/slog"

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
	return out, nil
}

func (s *Bookings) Finance(ctx context.Context, ownerID string) (models.Finance, error) {
	spaces, err := s.spacesByOwner(ctx, ownerID)
	if err != nil {
		return models.Finance{}, err
	}
	f, err := s.repo.Finance(ctx, spaceIDs(spaces))
	if err != nil || len(f.Transactions) == 0 {
		return f, err
	}
	var people []string
	for _, t := range f.Transactions {
		people = append(people, t.CustomerID)
	}
	users, err := s.users(ctx, people...)
	if err != nil {
		slog.Warn("nama customer tidak bisa dimuat", "err", err)
	}
	for i := range f.Transactions {
		f.Transactions[i].CustomerName = users[f.Transactions[i].CustomerID].Name
	}
	return f, nil
}

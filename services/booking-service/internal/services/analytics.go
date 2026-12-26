package services

import (
	"context"
	"time"

	"lockinspace/booking-service/internal/models"
)

func (s *Bookings) homeMonths() []string {
	now := time.Now()
	if loc, err := time.LoadLocation(s.cfg.Region.Timezone); err == nil {
		now = now.In(loc)
	}
	return models.MonthKeys(now, models.AnalyticsMonths)
}

func (s *Bookings) performance(ctx context.Context, ownerID string) (out models.Performance, err error) {
	keys := s.homeMonths()
	months, err := s.repo.OwnerMonths(ctx, ownerID, keys[0])
	if err != nil {
		return out, err
	}
	out.Revenue = models.OwnerRevenues(months, keys, s.cfg.Region.Currency)
	starts, err := s.repo.StartHours(ctx, ownerID, keys[0])
	if err != nil {
		return out, err
	}
	out.PeakHours = models.PeakHours(starts)
	booked, err := s.repo.BookedHours(ctx, ownerID)
	if err != nil {
		return out, err
	}
	for _, h := range booked { // Termasuk room yang sudah dinonaktifkan.
		out.BookedHours += h
	}
	var rooms []models.RoomSchedule
	if _, err = s.get(ctx, s.cfg.SpaceServiceURL+"/internal/users/"+ownerID+"/room-schedules", &rooms); err != nil {
		return out, err
	}
	out.Rooms = []models.RoomOccupancy{}
	var used, open float64
	for _, r := range rooms {
		hours, err := r.OpenHours(time.Now())
		if err != nil {
			return out, err
		}
		used, open = used+booked[r.RoomID], open+hours
		out.Rooms = append(out.Rooms, models.RoomOccupancy{RoomID: r.RoomID, Name: r.Name, SpaceTitle: r.SpaceTitle,
			BookedHours: booked[r.RoomID], OpenHours: hours, Percent: models.Percent(booked[r.RoomID], hours)})
	}
	out.Occupancy = models.Percent(used, open)
	return out, nil
}

// PlatformAnalytics adalah ringkasan seluruh platform untuk admin, satu entri per mata uang.
func (s *Bookings) PlatformAnalytics(ctx context.Context) ([]models.PlatformAnalytics, error) {
	keys := s.homeMonths()
	totals, err := s.repo.PlatformTotals(ctx)
	if err != nil {
		return nil, err
	}
	months, err := s.repo.PlatformMonths(ctx, keys[0])
	if err != nil {
		return nil, err
	}
	vouchers, err := s.repo.TopVouchers(ctx, models.TopVouchers)
	if err != nil {
		return nil, err
	}
	return models.Platform(totals, months, vouchers, keys, s.cfg.Region.Currency), nil
}

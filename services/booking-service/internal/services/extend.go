package services

import (
	"context"
	"fmt"
	"time"

	"lockinspace/booking-service/internal/models"
)

const maxExtendHours = 8

// Extended: Charge terisi kalau jamnya baru bertambah sesudah tagihannya dibayar.
type Extended struct {
	Booking models.Booking `json:"booking"`
	Charge  *models.Charge `json:"charge,omitempty"`
}

// Extend menambah jam di belakang booking yang sudah lunas, dengan jam paket atau harga normal.
func (s *Bookings) Extend(ctx context.Context, renterID, id string, hours int, purchaseID, method string) (Extended, error) {
	b, err := s.own(ctx, renterID, id)
	if err != nil {
		return Extended{}, err
	}
	now := time.Now()
	if (b.Status != models.StatusConfirmed && b.Status != models.StatusCheckedIn) || !b.EndTime.After(now) {
		return Extended{}, ErrOrderClosed
	}
	if hours < 1 || hours > maxExtendHours || b.DurationHours+hours > models.MaxDurationHours {
		return Extended{}, RuleError{"Jumlah jam tambahan tidak valid"}
	}
	space, err := s.fetchSpaceFor(ctx, b.SpaceID, true)
	if err != nil {
		return Extended{}, err
	}
	room, err := space.ForRoom(b.RoomID)
	if err != nil {
		return Extended{}, err
	}
	loc, err := room.Location()
	if err != nil {
		return Extended{}, err
	}
	end := b.EndTime.Add(time.Duration(hours) * time.Hour)
	if err := room.CheckOpen(b.StartTime, end); err != nil {
		return Extended{}, RuleError{err.Error()}
	}
	if purchaseID != "" {
		p, err := s.repo.Purchase(ctx, purchaseID)
		if err != nil {
			return Extended{}, err
		}
		if !p.Allows(b.EndTime, end, loc) {
			return Extended{}, models.ErrPackageHours
		}
		out, err := s.repo.ExtendFromPackage(ctx, b.ID, purchaseID, hours, room.Buffer())
		return Extended{Booking: out}, err
	}
	if method, err = s.chargeMethod(b, method); err != nil {
		return Extended{}, err
	}
	if err := s.retax(ctx, &b); err != nil {
		return Extended{}, err
	}
	c := models.NewCharge(b, models.ChargeExtend, room.Rent(b.EndTime, end, loc), nil, method)
	c.NewStart, c.NewEnd = &b.StartTime, &end
	c.Key = fmt.Sprintf("extend-%d-%d", end.Unix(), now.Unix()/60)
	saved, err := s.charge(ctx, b, c)
	if err != nil {
		return Extended{}, err
	}
	return Extended{Booking: b, Charge: &saved}, nil
}

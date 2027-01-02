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

// extension adalah jam tambahan yang sudah lolos pemeriksaan jadwal.
type extension struct {
	b    models.Booking
	room models.SpaceRules
	end  time.Time
	loc  *time.Location
}

func (s *Bookings) extension(ctx context.Context, renterID, id string, hours int) (extension, error) {
	var none extension
	b, err := s.own(ctx, renterID, id)
	if err != nil {
		return none, err
	}
	if (b.Status != models.StatusConfirmed && b.Status != models.StatusCheckedIn) || !b.EndTime.After(time.Now()) {
		return none, ErrOrderClosed
	}
	if hours < 1 || hours > maxExtendHours || b.DurationHours+hours > models.MaxDurationHours {
		return none, RuleError{"Jumlah jam tambahan tidak valid"}
	}
	space, err := s.fetchSpaceFor(ctx, b.SpaceID, true)
	if err != nil {
		return none, err
	}
	room, err := space.ForRoom(b.RoomID)
	if err != nil {
		return none, err
	}
	loc, err := room.Location()
	if err != nil {
		return none, err
	}
	end := b.EndTime.Add(time.Duration(hours) * time.Hour)
	if err := room.CheckOpen(b.StartTime, end); err != nil {
		return none, RuleError{err.Error()}
	}
	return extension{b, room, end, loc}, nil
}

// extendCharge menghitung tagihan jam tambahan dengan harga normal.
func (s *Bookings) extendCharge(ctx context.Context, x *extension, method string) (models.Charge, error) {
	method, err := s.chargeMethod(x.b, method)
	if err != nil {
		return models.Charge{}, err
	}
	if err := s.retax(ctx, &x.b); err != nil {
		return models.Charge{}, err
	}
	c := models.NewCharge(x.b, models.ChargeExtend, x.room.Rent(x.b.EndTime, x.end, x.loc), nil, method)
	c.NewStart, c.NewEnd = &x.b.StartTime, &x.end
	return c, nil
}

// QuoteExtend memperlihatkan harga jam tambahan sebelum dibayar.
func (s *Bookings) QuoteExtend(ctx context.Context, renterID, id string, hours int, method string) (models.Charge, error) {
	x, err := s.extension(ctx, renterID, id, hours)
	if err != nil {
		return models.Charge{}, err
	}
	if err := s.repo.CanExtend(ctx, id, x.end, x.room.Buffer()); err != nil {
		return models.Charge{}, err
	}
	return s.extendCharge(ctx, &x, method)
}

// Extend menambah jam di belakang booking yang sudah lunas, dengan jam paket atau harga normal.
func (s *Bookings) Extend(ctx context.Context, renterID, id string, hours int, purchaseID, method string) (Extended, error) {
	x, err := s.extension(ctx, renterID, id, hours)
	if err != nil {
		return Extended{}, err
	}
	if purchaseID != "" {
		p, err := s.repo.Purchase(ctx, purchaseID)
		if err != nil {
			return Extended{}, err
		}
		if !p.Allows(x.b.EndTime, x.end, x.loc) {
			return Extended{}, models.ErrPackageHours
		}
		out, err := s.repo.ExtendFromPackage(ctx, x.b.ID, purchaseID, hours, x.room.Buffer())
		return Extended{Booking: out}, err
	}
	// Diperiksa sebelum menagih, supaya saldo tidak dipotong untuk jam yang sudah terisi.
	if err := s.repo.CanExtend(ctx, x.b.ID, x.end, x.room.Buffer()); err != nil {
		return Extended{}, err
	}
	c, err := s.extendCharge(ctx, &x, method)
	if err != nil {
		return Extended{}, err
	}
	c.Key = fmt.Sprintf("extend-%d-%d", x.end.Unix(), time.Now().Unix()/60)
	saved, err := s.charge(ctx, x.b, c)
	if err != nil {
		return Extended{}, err
	}
	return Extended{Booking: x.b, Charge: &saved}, nil
}

package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
)

// waitlistSlot mencari slot yang diminta di jadwal room; nil kalau jamnya tidak ada di hari itu.
func (s *Bookings) waitlistSlot(ctx context.Context, room models.SpaceRules, start time.Time, hours int) (*models.SlotOption, error) {
	loc, err := room.Location()
	if err != nil {
		return nil, err
	}
	slots, err := s.slots(ctx, []models.SpaceRules{room}, start.In(loc).Format(time.DateOnly), hours, "")
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(slots[room.ID], func(o models.SlotOption) bool { return o.StartTime.Equal(start) })
	if i < 0 {
		return nil, nil
	}
	return &slots[room.ID][i], nil
}

// JoinWaitlist hanya menerima jam yang memang sedang tidak bisa dibooking karena terisi atau ditutup sementara.
func (s *Bookings) JoinWaitlist(ctx context.Context, userID, spaceID, roomID string, start time.Time, hours int) error {
	space, err := s.fetchSpace(ctx, spaceID)
	if err != nil {
		return err
	}
	if space.OwnerID == userID {
		return ErrOwnSpace
	}
	room, err := space.ForRoom(roomID)
	if err != nil {
		return err
	}
	if err := room.CheckDuration(hours); err != nil {
		return RuleError{err.Error()}
	}
	slot, err := s.waitlistSlot(ctx, room, start, hours)
	if err != nil {
		return err
	}
	switch {
	case slot != nil && slot.Available:
		return RuleError{"Jam ini masih kosong, langsung booking saja"}
	case slot == nil || (slot.Reason != models.ReasonBooked && slot.Reason != models.ReasonOff):
		return RuleError{"Jadwal antrean tidak valid"}
	}
	err = s.repo.JoinWaitlist(ctx, models.Waitlist{UserID: userID, SpaceID: space.ID, RoomID: room.ID, Title: space.Title, Slug: space.Slug, Timezone: space.Timezone, StartTime: start, Hours: hours})
	if errors.Is(err, repository.ErrOwnSlot) {
		return RuleError{"Jam ini sudah kamu booking"}
	}
	if errors.Is(err, repository.ErrState) {
		return RuleError{"Antrean jadwal paling banyak 10"}
	}
	return err
}

func (s *Bookings) MyWaitlist(ctx context.Context, userID string) ([]models.Waitlist, error) {
	return s.repo.Waitlist(ctx, userID)
}

func (s *Bookings) LeaveWaitlist(ctx context.Context, userID, id string) error {
	return s.repo.LeaveWaitlist(ctx, userID, id)
}

// offerWaitlist memeriksa berkala, jadi pembatalan, reschedule, tagihan kedaluwarsa, dan blokir yang dibuka tertangkap semua.
func (s *Bookings) offerWaitlist(ctx context.Context) {
	err := s.repo.PruneWaitlist(ctx)
	if err != nil {
		slog.Error("antrean jadwal tidak bisa dirapikan", "err", err)
		return
	}
	list, err := s.repo.Waitlist(ctx, "")
	if err != nil {
		slog.Error("antrean jadwal tidak bisa dibaca", "err", err)
		return
	}
	spaces := map[string]models.SpaceRules{}
	turns := models.Turns(list, time.Now(), func(w models.Waitlist) bool {
		space, ok := spaces[w.SpaceID]
		if !ok {
			if space, err = s.fetchSpace(ctx, w.SpaceID); err != nil {
				return false // Space dijeda atau layanan sedang mati; dicoba lagi putaran berikutnya.
			}
			spaces[w.SpaceID] = space
		}
		room, err := space.ForRoom(w.RoomID)
		if err != nil || !space.IsAvailable {
			return false
		}
		slot, err := s.waitlistSlot(ctx, room, w.StartTime, w.Hours)
		return err == nil && slot != nil && slot.Available
	})
	for _, w := range turns {
		claimed, err := s.repo.OfferWaitlist(ctx, w.ID)
		if err != nil {
			slog.Error("giliran antrean tidak bisa dicatat", "waitlist_id", w.ID, "err", err)
		}
		if !claimed {
			continue
		}
		zone, err := time.LoadLocation(w.Timezone)
		if err != nil {
			zone = time.UTC
		}
		s.notify(w.UserID, "Jadwal yang kamu tunggu sudah kosong", fmt.Sprintf(
			"%s, %s (%d jam) sekarang bisa dibooking. Slotnya tidak dikunci untukmu; dalam 2 jam giliran diteruskan ke antrean berikutnya.\n\nBooking di %s/spaces/%s/book?room=%s",
			w.Title, w.StartTime.In(zone).Format("02-01-2006 15:04 MST"), w.Hours, s.cfg.PublicAppURL, w.Slug, w.RoomID))
	}
}

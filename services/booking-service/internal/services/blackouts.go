package services

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
)

const (
	maxBlackout       = 90 * 24 * time.Hour
	maxBlackoutReason = 200
	localMinute       = "2006-01-02T15:04"
)

// ownSpace: space milik user ini. Space yang sedang tidak tayang tetap bisa diatur pemiliknya.
func (s *Bookings) ownSpace(ctx context.Context, userID, spaceID string) (models.SpaceRules, error) {
	space, err := s.fetchSpaceFor(ctx, spaceID, true)
	if err != nil && !errors.Is(err, ErrSpaceInactive) {
		return space, err
	}
	if space.OwnerID != userID {
		return space, ErrSpaceNotFound
	}
	return space, nil
}

// AddBlackout menutup satu room pada rentang waktu lokal space ("2027-01-05T13:00").
func (s *Bookings) AddBlackout(ctx context.Context, userID, spaceID, roomID, from, to, reason string) (models.Blackout, error) {
	var none models.Blackout
	space, err := s.ownSpace(ctx, userID, spaceID)
	if err != nil {
		return none, err
	}
	room, err := space.ForRoom(roomID)
	if err != nil {
		return none, err
	}
	loc, err := space.Location()
	if err != nil {
		return none, err
	}
	start, errStart := time.ParseInLocation(localMinute, from, loc)
	end, errEnd := time.ParseInLocation(localMinute, to, loc)
	reason = strings.TrimSpace(reason)
	switch {
	case errStart != nil || errEnd != nil:
		return none, RuleError{"from dan to harus berformat YYYY-MM-DDTHH:MM"}
	case !end.After(start) || !end.After(time.Now()):
		return none, RuleError{"Waktu selesai harus setelah waktu mulai dan belum lewat"}
	case end.Sub(start) > maxBlackout:
		return none, RuleError{"Blokir paling lama 90 hari"}
	case utf8.RuneCountInString(reason) > maxBlackoutReason:
		return none, RuleError{"Catatan paling panjang 200 karakter"}
	}
	return s.repo.AddBlackout(ctx, models.Blackout{SpaceID: space.ID, RoomID: room.ID, StartTime: start, EndTime: end, Reason: reason})
}

func (s *Bookings) Blackouts(ctx context.Context, userID, spaceID string) ([]models.Blackout, error) {
	if _, err := s.ownSpace(ctx, userID, spaceID); err != nil {
		return nil, err
	}
	return s.repo.Blackouts(ctx, spaceID)
}

func (s *Bookings) DeleteBlackout(ctx context.Context, userID, id string) error {
	b, err := s.repo.Blackout(ctx, id)
	if err != nil {
		return err
	}
	if _, err := s.ownSpace(ctx, userID, b.SpaceID); errors.Is(err, ErrSpaceNotFound) {
		return repository.ErrNotFound // Milik orang lain diperlakukan seperti tidak ada.
	} else if err != nil {
		return err
	}
	return s.repo.DeleteBlackout(ctx, id)
}

// ClosureBookings memakai tanggal setempat; from dan until kosong berarti tanpa batas.
func (s *Bookings) ClosureBookings(ctx context.Context, userID, spaceID, roomID, from, until string) ([]models.BookedTime, error) {
	if _, err := s.ownSpace(ctx, userID, spaceID); err != nil {
		return nil, err
	}
	for _, date := range []string{from, until} {
		if _, err := time.Parse(time.DateOnly, date); date != "" && err != nil {
			return nil, RuleError{"date harus berformat YYYY-MM-DD"}
		}
	}
	return s.repo.ClosureBookings(ctx, spaceID, roomID, from, until)
}

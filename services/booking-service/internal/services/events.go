package services

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"lockinspace/booking-service/internal/models"
)

// ErrEventOverlap: ruangan yang dipilih sudah terisi di jam acara.
var ErrEventOverlap = errors.New("jam itu sudah terisi di ruangan yang dipilih")

// CreateEvent: event admin langsung tayang, milik space owner menunggu persetujuan. Ruangan hanya bisa dipilih pemiliknya.
func (s *Bookings) CreateEvent(ctx context.Context, userID, role string, in models.EventInput) (models.Event, []string, error) {
	var none models.Event
	admin := slices.Contains(models.Admins, role)
	var space models.SpaceRules
	timezone := in.Timezone
	if timezone == "" {
		timezone = "Asia/Jakarta"
	}
	var roomID string
	if in.SpaceID != "" && !admin {
		var err error
		if space, err = s.ownSpace(ctx, userID, in.SpaceID); err != nil {
			return none, nil, err
		}
		room, err := space.ForRoom(in.RoomID)
		if err != nil {
			return none, nil, err
		}
		roomID, timezone = room.ID, space.Timezone
		if strings.TrimSpace(in.Venue) == "" {
			in.Venue = space.Title
		}
	}
	e, errs := in.Build(timezone, time.Now())
	if image := strings.TrimSpace(in.Image); image != "" {
		name, ours := strings.CutPrefix(image, s.cfg.PublicAPIURL+"/media/")
		if s.cfg.PublicAPIURL == "" || !ours || name == "" || strings.ContainsAny(name, "/\\?#") {
			errs = append(errs, "Foto event harus hasil upload")
		}
		e.Image = image
	}
	if len(errs) > 0 {
		return none, errs, nil
	}
	e.OrganizerID, e.OrganizerRole, e.Slug = userID, role, models.EventSlug(e.Title, randomName()[:8])
	if roomID != "" {
		e.SpaceID, e.RoomID, e.SpaceName, e.SpaceSlug = space.ID, roomID, space.Title, space.Slug
		// Bentrok diberi tahu sekarang, bukan baru saat admin menyetujui.
		busy, err := s.repo.Busy(ctx, []string{roomID}, e.StartTime, e.EndTime, "")
		if err != nil {
			return none, nil, err
		}
		if len(busy[roomID]) > 0 {
			return none, nil, ErrEventOverlap
		}
	}
	e.Status = models.EventPending
	if admin {
		e.Status = models.EventPublished
	}
	out, err := s.repo.CreateEvent(ctx, e)
	return out, nil, err
}

func (s *Bookings) PublicEvents(ctx context.Context, date string, page, perPage int) ([]models.Event, int, error) {
	list, total, err := s.repo.PublicEvents(ctx, date, perPage, (page-1)*perPage)
	return list, (total + perPage - 1) / perPage, err
}

func (s *Bookings) PublicEvent(ctx context.Context, slug string) (models.Event, error) {
	return s.repo.PublicEvent(ctx, slug)
}

func (s *Bookings) Events(ctx context.Context, organizerID string) ([]models.Event, error) {
	return s.repo.Events(ctx, organizerID)
}

func (s *Bookings) ReviewEvent(ctx context.Context, id, adminID, note string) error {
	e, err := s.repo.ReviewEvent(ctx, id, adminID, note)
	if err != nil {
		return err
	}
	if e.Status == models.EventRejected {
		s.notify(e.OrganizerID, "Event kamu ditolak", fmt.Sprintf("Event %q belum bisa tayang.\n\nAlasan: %s", e.Title, note))
		return nil
	}
	s.notify(e.OrganizerID, "Event kamu sudah tayang", fmt.Sprintf("Event %q disetujui. Jadwalnya tidak bisa dibatalkan atau dipindah.\n\n%s/events/%s", e.Title, s.cfg.PublicAppURL, e.Slug))
	return nil
}

func (s *Bookings) PinEvent(ctx context.Context, id string, pinned bool) error {
	return s.repo.PinEvent(ctx, id, pinned)
}

func (s *Bookings) DeleteEvent(ctx context.Context, id, organizerID string) error {
	return s.repo.DeleteEvent(ctx, id, organizerID)
}

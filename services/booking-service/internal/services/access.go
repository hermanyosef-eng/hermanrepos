package services

import (
	"context"
	"log/slog"
	"strings"
	"unicode/utf8"

	"lockinspace/booking-service/internal/models"
)

const maxAccessNote = 500

func cleanAccessNote(note string) (string, error) {
	note = strings.TrimSpace(note)
	if utf8.RuneCountInString(note) > maxAccessNote {
		return "", RuleError{"Catatan akses maksimal 500 karakter"}
	}
	return note, nil
}

func (s *Bookings) RoomAccessNotes(ctx context.Context, userID, spaceID string) ([]models.RoomAccessNote, error) {
	if _, err := s.ownSpace(ctx, userID, spaceID); err != nil {
		return nil, err
	}
	return s.repo.RoomAccessNotes(ctx, spaceID)
}

func (s *Bookings) SetRoomAccessNote(ctx context.Context, userID, spaceID, roomID, note string) error {
	space, err := s.ownSpace(ctx, userID, spaceID)
	if err != nil {
		return err
	}
	room, err := space.ForRoom(roomID)
	if err != nil {
		return err
	}
	if note, err = cleanAccessNote(note); err != nil {
		return err
	}
	return s.repo.SetRoomAccessNote(ctx, space.ID, room.ID, note)
}

func (s *Bookings) BookingAccessNote(ctx context.Context, ownerID, bookingID string) (string, error) {
	return s.repo.BookingAccessNote(ctx, ownerID, bookingID)
}

// SetBookingAccessNote juga memberi tahu penyewa. Kodenya sendiri tidak dikirim lewat email.
func (s *Bookings) SetBookingAccessNote(ctx context.Context, ownerID, bookingID, note string) error {
	note, err := cleanAccessNote(note)
	if err != nil {
		return err
	}
	renterID, title, err := s.repo.SetBookingAccessNote(ctx, ownerID, bookingID, note)
	if err != nil {
		return err
	}
	s.notify(renterID, "Catatan akses booking kamu diperbarui", "Lihat catatan akses untuk "+title+" di "+s.cfg.PublicAppURL+"/my-bookings")
	return nil
}

// accessNotes hanya untuk booking yang boleh melihat kontak host: lunas dan masih berjalan.
func (s *Bookings) accessNotes(ctx context.Context, list []models.Booking) map[string]string {
	var ids []string
	for _, b := range list {
		if b.ShowsContact() {
			ids = append(ids, b.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	notes, err := s.repo.AccessNotes(ctx, ids)
	if err != nil { // Daftar booking tetap tampil tanpa catatan.
		slog.Error("catatan akses tidak bisa dimuat", "err", err)
	}
	return notes
}

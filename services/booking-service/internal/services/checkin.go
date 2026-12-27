package services

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
)

var (
	// ErrCancelled: booking di tiket ini sudah dibatalkan.
	ErrCancelled = errors.New("booking sudah dibatalkan")
	// ErrNoCheckin: booking belum dibayar atau sesinya sudah selesai.
	ErrNoCheckin = errors.New("booking tidak bisa check-in")
)

// Ticket adalah ringkasan booking yang dilihat penyewa di QR-nya dan pemilik space setelah men-scan. Nominal uang tidak ikut.
type Ticket struct {
	BookingID     string     `json:"booking_id"`
	InvoiceNumber *string    `json:"invoice_number"`
	SpaceTitle    string     `json:"space_title"` // ditambah nama room kalau space-nya punya lebih dari satu
	StartTime     time.Time  `json:"start_time"`
	EndTime       time.Time  `json:"end_time"`
	DurationHours int        `json:"duration_hours"`
	Timezone      string     `json:"timezone"`
	Status        string     `json:"status"`
	CheckedInAt   *time.Time `json:"checked_in_at"`
}

func ticket(b models.Booking) Ticket {
	return Ticket{b.ID, b.InvoiceNumber, b.SpaceTitle, b.StartTime, b.EndTime, b.DurationHours, b.Timezone, b.Status, b.CheckedInAt}
}

type CheckinQR struct {
	Token string `json:"checkin_token"`
	Ticket
}

// CheckinQR hanya untuk penyewanya sendiri. Siapa pun yang memegang tokennya bisa menunjukkannya di lokasi.
func (s *Bookings) CheckinQR(ctx context.Context, renterID, id string) (CheckinQR, error) {
	b, err := s.renterBooking(ctx, renterID, id)
	if err != nil {
		return CheckinQR{}, err
	}
	if b.Status == models.StatusCancelled {
		return CheckinQR{}, ErrCancelled
	}
	token, err := s.repo.CheckinToken(ctx, id)
	if errors.Is(err, repository.ErrState) {
		err = ErrNoCheckin
	}
	return CheckinQR{token, ticket(b)}, err
}

type CheckinResult struct {
	Ticket
	CustomerName string `json:"customer_name"`
	// AlreadyCheckedIn: tiket ini sudah pernah di-scan, dan checked_in_at adalah jam scan pertamanya.
	AlreadyCheckedIn bool `json:"already_checked_in"`
}

// cleanToken menerima kode yang diketik dengan spasi atau tanda hubung.
func cleanToken(s string) string {
	return strings.ToLower(strings.Map(func(r rune) rune {
		if r == '-' || r == ' ' || r == '\n' || r == '\t' || r == '\r' {
			return -1
		}
		return r
	}, s))
}

// VerifyCheckin mencatat kedatangan penyewa. Tiket di space milik owner lain dijawab sama dengan token yang tidak ada.
func (s *Bookings) VerifyCheckin(ctx context.Context, ownerID, token string) (CheckinResult, error) {
	b, err := s.repo.ByCheckinToken(ctx, cleanToken(token))
	if err != nil {
		return CheckinResult{}, err
	}
	owner := b.OwnerID
	if owner == "" { // Booking lama yang pemiliknya belum terisi.
		if owner, err = s.ownerOf(ctx, b.SpaceID); err != nil {
			return CheckinResult{}, err
		}
	}
	if owner != ownerID {
		return CheckinResult{}, repository.ErrNotFound
	}
	b, first, err := s.arrive(ctx, b.ID, ownerID)
	if err != nil {
		return CheckinResult{}, err
	}
	out := CheckinResult{Ticket: ticket(b), AlreadyCheckedIn: !first}
	users, err := s.users(ctx, b.RenterID)
	if err != nil { // Kedatangannya sudah tercatat, jadi tetap dijawab berhasil.
		slog.Warn("nama penyewa tidak bisa dimuat", "err", err)
	}
	out.CustomerName = users[b.RenterID].Name
	return out, nil
}

// arrive mencatat kedatangan. first false berarti sudah tercatat sebelumnya. actorID kosong untuk staf, yang tidak punya akun.
func (s *Bookings) arrive(ctx context.Context, id, actorID string) (b models.Booking, first bool, err error) {
	b, first, err = s.repo.CheckIn(ctx, id, actorID)
	switch {
	case err != nil:
	case b.Status == models.StatusCancelled:
		err = ErrCancelled
	case b.CheckedInAt == nil:
		err = ErrNoCheckin
	}
	return b, first, err
}

// BookingRef dipakai space-service untuk memeriksa hak mengulas.
type BookingRef struct {
	ID       string `json:"id"`
	SpaceID  string `json:"space_id"`
	RoomID   string `json:"room_id"`
	RenterID string `json:"renter_id"`
	Status   string `json:"status"`
}

func (s *Bookings) Ref(ctx context.Context, id string) (BookingRef, error) {
	b, err := s.repo.ByID(ctx, id)
	return BookingRef{b.ID, b.SpaceID, b.RoomID, b.RenterID, b.Status}, err
}

package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"lockinspace/booking-service/internal/events"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
)

var ErrNotYourTurn = errors.New("permintaan ini menunggu jawaban pihak lain")

// Actor adalah user yang sedang login.
type Actor struct{ ID, Role string }

func (s *Bookings) ownerOf(ctx context.Context, spaceID string) (string, error) {
	list, err := s.spacesByID(ctx, []string{spaceID})
	if err != nil {
		return "", err
	}
	return list[spaceID].OwnerID, nil
}

// RequestCancel diajukan customer atau pemilik space. Orang lain mendapat ErrNotFound, supaya ID booking
// milik orang lain tidak bisa ditebak dari jawabannya.
func (s *Bookings) RequestCancel(ctx context.Context, actor Actor, bookingID, reason string) (models.Cancellation, error) {
	b, err := s.repo.ByID(ctx, bookingID)
	if err != nil {
		return models.Cancellation{}, err
	}
	owner, err := s.ownerOf(ctx, b.SpaceID)
	if err != nil {
		return models.Cancellation{}, err
	}
	role, counterpart := models.RoleCustomer, owner
	switch actor.ID {
	case b.RenterID:
	case owner:
		role, counterpart = models.RoleSpaceowner, b.RenterID
	default:
		return models.Cancellation{}, repository.ErrNotFound
	}
	users, err := s.users(ctx, counterpart)
	if err != nil {
		return models.Cancellation{}, err
	}
	// Akun yang tidak ditemukan juga tidak akan pernah menjawab, jadi diperlakukan sama seperti nonaktif.
	c, err := s.repo.RequestCancellation(ctx, models.NewCancellation(b, actor.ID, role, reason, users[counterpart].IsActive))
	if err != nil {
		return c, err
	}
	if c.Status == models.CancelPendingAdmin {
		s.requireAdmin(c, b)
		return c, nil
	}
	page := "/my-bookings"
	if counterpart == owner {
		page = "/owner/dashboard?tab=bookings"
	}
	s.notify(counterpart, "Ada permintaan pembatalan booking",
		fmt.Sprintf("Booking %s diminta untuk dibatalkan.\n\nAlasan: %s\n\nSetujui atau tolak di %s%s", b.SpaceTitle, reason, s.cfg.PublicAppURL, page))
	return c, nil
}

// Respond menyetujui atau menolak permintaan, sesuai giliran yang tercatat di status.
func (s *Bookings) Respond(ctx context.Context, actor Actor, id string, approve bool) (models.Cancellation, error) {
	d, err := s.repo.Cancellation(ctx, id)
	if err != nil {
		return models.Cancellation{}, err
	}
	owner, err := s.ownerOf(ctx, d.Booking.SpaceID)
	if err != nil {
		return models.Cancellation{}, err
	}
	responder := d.Responder(actor.ID, actor.Role, d.Booking.RenterID, owner)
	if responder == "" {
		related := actor.ID == owner || actor.ID == d.Booking.RenterID || models.IsAdmin(actor.Role)
		switch {
		case !related:
			return d.Cancellation, repository.ErrNotFound
		case d.IsFinal():
			return d.Cancellation, repository.ErrResolved
		default:
			return d.Cancellation, ErrNotYourTurn
		}
	}
	c, err := s.repo.Resolve(ctx, d, responder, actor.ID, approve)
	if err != nil {
		return c, err
	}
	subject, body := "Pembatalan booking ditolak", "Pembatalan booking %s ditolak. Booking tetap berlaku sesuai jadwal."
	if approve {
		// Langsung dicoba supaya saldo sudah bertambah saat jawaban ini tampil. Yang gagal diulang Maintain.
		b := d.Booking
		refund := models.Refund{CancellationID: d.ID, UserID: b.RenterID, BookingID: b.ID, Amount: b.AgreedRefund(), Currency: b.Currency, SpaceTitle: b.SpaceTitle}
		if err := s.creditRefund(context.WithoutCancel(ctx), refund); err != nil {
			slog.Error("refund belum masuk ke saldo, akan dicoba lagi", "booking_id", b.ID, "err", err)
		}
		subject, body = "Pembatalan booking disetujui", "Pembatalan booking %s disetujui. Booking sudah dibatalkan dan pembayarannya, selain biaya admin, dikembalikan ke saldo customer."
	}
	for _, id := range []string{d.Booking.RenterID, owner} {
		if id != "" && id != actor.ID {
			s.notify(id, subject, fmt.Sprintf(body, d.Booking.SpaceTitle))
		}
	}
	return c, nil
}

// UserDeactivated mengalihkan ke admin semua pembatalan yang menunggu jawaban akun yang baru dinonaktifkan.
func (s *Bookings) UserDeactivated(ctx context.Context, userID string) error {
	spaces, err := s.spacesByOwner(ctx, userID)
	if err != nil {
		return err
	}
	moved, err := s.repo.EscalateFor(ctx, userID, spaceIDs(spaces))
	for _, d := range moved {
		s.requireAdmin(d.Cancellation, d.Booking)
	}
	return err
}

func (s *Bookings) requireAdmin(c models.Cancellation, b models.Booking) {
	s.publish(events.CancellationRequiresAdmin, events.Cancellation{
		ID: c.ID, BookingID: c.BookingID, SpaceTitle: b.SpaceTitle, Reason: c.Reason,
	})
}

func (s *Bookings) notify(userID, subject, body string) {
	s.publish(events.NotificationSend, events.Notification{UserID: userID, Subject: subject, Body: body})
}

// AdminNotifications dibaca langsung dari tabel pembatalan, jadi tidak ada yang hilang walau RabbitMQ sempat mati.
func (s *Bookings) AdminNotifications(ctx context.Context) ([]models.CancellationDetail, error) {
	list, err := s.repo.PendingAdmin(ctx)
	if err != nil {
		return nil, err
	}
	return s.withNames(ctx, list), nil
}

func (s *Bookings) OwnerCancellations(ctx context.Context, ownerID string) ([]models.CancellationDetail, error) {
	spaces, err := s.spacesByOwner(ctx, ownerID)
	if err != nil {
		return nil, err
	}
	list, err := s.repo.CancellationsBySpaces(ctx, spaceIDs(spaces))
	if err != nil {
		return nil, err
	}
	return s.withNames(ctx, list), nil
}

// withNames melengkapi nama customer dan owner. Nama hanya pelengkap, jadi kegagalannya cukup dicatat.
func (s *Bookings) withNames(ctx context.Context, list []models.CancellationDetail) []models.CancellationDetail {
	if len(list) == 0 {
		return list
	}
	var spaces, people []string
	for _, d := range list {
		spaces, people = append(spaces, d.Booking.SpaceID), append(people, d.Booking.RenterID)
	}
	owners, err := s.spacesByID(ctx, spaces)
	if err != nil {
		slog.Warn("pemilik space tidak bisa dimuat", "err", err)
	}
	for _, o := range owners {
		people = append(people, o.OwnerID)
	}
	users, err := s.users(ctx, people...)
	if err != nil {
		slog.Warn("nama user tidak bisa dimuat", "err", err)
	}
	for i := range list {
		list[i].CustomerName = users[list[i].Booking.RenterID].Name
		list[i].OwnerName = users[owners[list[i].Booking.SpaceID].OwnerID].Name
	}
	return list
}

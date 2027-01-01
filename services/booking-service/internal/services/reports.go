package services

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
)

// ErrUnpaid: E-Receipt hanya ada untuk booking yang sudah dibayar.
var ErrUnpaid = errors.New("booking belum dibayar")

// Receipt hanya untuk penyewanya dan admin. Orang lain mendapat ErrNotFound, sama seperti ID yang tidak ada.
func (s *Bookings) Receipt(ctx context.Context, actor Actor, bookingID string) (models.Receipt, error) {
	b, err := s.repo.ByID(ctx, bookingID)
	if err != nil {
		return models.Receipt{}, err
	}
	if b.RenterID != actor.ID && !models.IsAdmin(actor.Role) {
		return models.Receipt{}, repository.ErrNotFound
	}
	if b.InvoiceNumber == nil || b.PaidAt == nil {
		return models.Receipt{}, ErrUnpaid
	}
	return s.receipt(ctx, actor, b)
}

// receipt melengkapi booking lunas menjadi data kwitansi. Aksesnya sudah diperiksa pemanggil.
func (s *Bookings) receipt(ctx context.Context, actor Actor, b models.Booking) (models.Receipt, error) {
	users, err := s.users(ctx, b.RenterID)
	if err != nil {
		return models.Receipt{}, err
	}
	r := models.Receipt{Booking: b, CustomerName: users[b.RenterID].Name}
	billings, err := s.repo.Billings(ctx, []string{b.ID})
	if err != nil {
		return models.Receipt{}, err
	}
	r.Billing = billings[b.ID]
	if b.ShowsContact() {
		spaces, err := s.spacesByID(ctx, []string{b.SpaceID})
		if err != nil { // Receipt tetap sah tanpa kontak host.
			slog.Warn("data space tidak bisa dimuat", "err", err)
		}
		r.HostContact = s.hostContacts(ctx, []models.Booking{b}, spaces)[b.ID]
		if b.RenterID == actor.ID {
			r.AccessNote = s.accessNotes(ctx, []models.Booking{b})[b.ID]
		}
	}
	return r, nil
}

// Report menyusun laporan satu bulan. ownerID kosong berarti laporan admin untuk seluruh platform. limit 0 memuat semua baris.
func (s *Bookings) Report(ctx context.Context, ownerID string, month time.Time, limit int) (models.Report, error) {
	out := models.Report{Year: month.Year(), Month: int(month.Month())}
	var err error
	if out.Totals, err = s.repo.ReportTotals(ctx, ownerID, month); err != nil {
		return out, err
	}
	if out.Rows, err = s.repo.ReportRows(ctx, ownerID, month, limit); err != nil {
		return out, err
	}
	if ownerID == "" {
		out.Tickets, err = s.repo.TicketRevenue(ctx, month)
		return out, err
	}
	if out.Tiers, err = s.repo.OwnerTiers(ctx, ownerID, s.cfg.Region.Currency); err != nil {
		return out, err
	}
	users, err := s.users(ctx, ownerID)
	if err != nil { // Tanpa data ini status payout hanya bisa ditebak.
		return out, err
	}
	if !users[ownerID].KYCVerified {
		for i := range out.Rows {
			if out.Rows[i].PayoutStatus == models.PayoutReady {
				out.Rows[i].PayoutStatus = models.PayoutHeld
			}
		}
	}
	return out, nil
}

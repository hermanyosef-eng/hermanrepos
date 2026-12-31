package services

import (
	"context"
	"log/slog"
	"time"

	"lockinspace/booking-service/internal/document"
	"lockinspace/booking-service/internal/events"
	"lockinspace/booking-service/internal/models"
)

// SetBilling menyimpan data perusahaan di booking milik renterID, lalu mengirim ulang kwitansinya.
func (s *Bookings) SetBilling(ctx context.Context, renterID, id string, in models.Billing) error {
	if message := in.Normalize(); message != "" {
		return RuleError{message}
	}
	b, err := s.renterBooking(ctx, renterID, id)
	if err != nil {
		return err
	}
	if !b.CanBill(time.Now()) {
		return RuleError{"Data perusahaan hanya bisa diisi setelah lunas sampai 7 hari setelah sesi"}
	}
	changed, err := s.repo.SetBilling(ctx, b.ID, in)
	if err == nil && changed {
		go s.sendReceipt(b, "Kwitansi booking kamu diperbarui", "Kwitansi terbaru untuk "+b.SpaceTitle+" terlampir.")
	}
	return err
}

// sendReceipt mengirim pemberitahuan dengan kwitansi PDF. Kalau PDF-nya gagal dibuat, pesannya tetap terkirim.
func (s *Bookings) sendReceipt(b models.Booking, subject, body string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	n := events.Notification{UserID: b.RenterID, Subject: subject, Body: body + "\n\nLihat detailnya di " + s.cfg.PublicAppURL + "/my-bookings"}
	r, err := models.Receipt{}, error(ErrUnpaid)
	if b.InvoiceNumber != nil && b.PaidAt != nil {
		r, err = s.receipt(ctx, Actor{ID: b.RenterID}, b)
	}
	if err == nil {
		r.AccessNote = "" // Kode pintu tidak dikirim lewat email.
		var pdf []byte
		if pdf, err = document.Receipt(r, s.cfg.Region.DefaultLocale); err == nil {
			n.Attachment = &events.Attachment{Name: *r.InvoiceNumber + ".pdf", Data: pdf}
		}
	}
	if err != nil {
		slog.Warn("kwitansi tidak bisa dilampirkan", "booking_id", b.ID, "err", err)
	}
	s.publish(events.NotificationSend, n)
}

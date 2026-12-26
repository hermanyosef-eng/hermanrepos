package services

import (
	"context"
	"log/slog"
	"time"

	"lockinspace/booking-service/internal/events"
	"lockinspace/booking-service/internal/models"
)

const refundRetry = time.Minute

// creditRefund mengembalikan uang lewat PaymentProvider (saldo customer di auth-service), menandainya selesai, lalu mengabari customer.
// Saldo dan booking ada di database berbeda, jadi urutannya: persetujuan tersimpan dulu, dan refund yang gagal
// masuk diulang oleh RetryRefunds. auth-service menolak booking yang sama dua kali, jadi pengulangan aman.
func (s *Bookings) creditRefund(ctx context.Context, r models.Refund) error {
	if _, err := s.pay.Refund(ctx, r); err != nil {
		return err
	}
	first, err := s.repo.MarkRefundCredited(ctx, r.CancellationID)
	if err == nil && first {
		s.publish(events.RefundCredited, events.Refund{UserID: r.UserID, BookingID: r.BookingID, SpaceTitle: r.SpaceTitle, Amount: r.Amount, Currency: r.Currency})
	}
	return err
}

// CreditPendingRefunds mencoba semua refund yang belum masuk. Satu yang gagal tidak menahan yang lain.
func (s *Bookings) CreditPendingRefunds(ctx context.Context) {
	list, err := s.repo.UncreditedRefunds(ctx)
	if err != nil {
		slog.Error("refund tertunda tidak bisa dibaca", "err", err)
		return
	}
	for _, r := range list {
		if err := s.creditRefund(ctx, r); err != nil {
			slog.Error("refund belum masuk ke saldo, akan dicoba lagi", "booking_id", r.BookingID, "err", err)
		}
	}
}

// RetryRefunds berjalan sampai ctx selesai.
func (s *Bookings) RetryRefunds(ctx context.Context) {
	tick := time.NewTicker(refundRetry)
	defer tick.Stop()
	for {
		s.CreditPendingRefunds(ctx)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

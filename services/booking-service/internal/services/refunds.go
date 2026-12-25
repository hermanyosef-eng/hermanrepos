package services

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"lockinspace/booking-service/internal/events"
	"lockinspace/booking-service/internal/models"
)

const (
	// InternalSignatureHeader berisi HMAC-SHA256 dari body dengan JWT_SECRET, yang dimiliki bersama auth-service.
	InternalSignatureHeader = "X-Internal-Signature"
	refundRetry             = time.Minute
)

// creditRefund memasukkan refund ke saldo customer di auth-service, menandainya selesai, lalu mengabari customer.
// Saldo dan booking ada di database berbeda, jadi urutannya: persetujuan tersimpan dulu, dan refund yang gagal
// masuk diulang oleh RetryRefunds. auth-service menolak booking yang sama dua kali, jadi pengulangan aman.
func (s *Bookings) creditRefund(ctx context.Context, r models.Refund) error {
	body, err := json.Marshal(r)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.AuthServiceURL+"/internal/refunds", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(InternalSignatureHeader, Sign(s.cfg.JWTSecret, body))
	if _, err := call(req, &struct{}{}); err != nil {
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

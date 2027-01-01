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
// masuk diulang oleh Maintain. auth-service menolak booking yang sama dua kali, jadi pengulangan aman.
func (s *Bookings) creditRefund(ctx context.Context, r models.Refund) error {
	if r.Amount > 0 {
		if _, err := s.pay.Refund(ctx, r); err != nil {
			return err
		}
	}
	first, err := s.repo.MarkRefundCredited(ctx, r.CancellationID)
	if err == nil && first {
		s.publish(events.RefundCredited, events.Refund{UserID: r.UserID, BookingID: r.BookingID, SpaceTitle: r.SpaceTitle, Amount: r.Amount, Currency: r.Currency, Method: r.Method})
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

// releaseVouchers membatalkan booking ber-voucher yang tidak dibayar, supaya kuotanya bisa dipakai orang lain.
func (s *Bookings) releaseVouchers(ctx context.Context) {
	ids, err := s.repo.ExpiredWithVoucher(ctx)
	if err != nil {
		slog.Error("booking kedaluwarsa tidak bisa dibaca", "err", err)
	}
	for _, id := range ids {
		if err := s.repo.Cancel(ctx, id); err != nil {
			slog.Error("kuota voucher belum dilepas, akan dicoba lagi", "booking_id", id, "err", err)
		}
	}
}

// fillOwners mengisi pemilik booking dari sebelum kolom owner_id ada. Tabel space ada di database lain, jadi ditanyakan ke space-service.
func (s *Bookings) fillOwners(ctx context.Context) {
	ids, err := s.repo.SpacesWithoutOwner(ctx)
	if err != nil || len(ids) == 0 {
		return
	}
	spaces, err := s.spacesByID(ctx, ids)
	if err != nil {
		slog.Warn("pemilik booking lama belum bisa diisi", "err", err)
		return
	}
	for id, sp := range spaces {
		if err := s.repo.SetOwner(ctx, id, sp.OwnerID); err != nil {
			slog.Error("pemilik booking lama gagal disimpan", "space_id", id, "err", err)
		}
	}
}

// completeFinished menutup booking yang sesinya sudah lewat, supaya customer bisa mengulasnya.
func (s *Bookings) completeFinished(ctx context.Context) {
	n, err := s.repo.CompleteFinished(ctx)
	if err != nil {
		slog.Error("booking yang sudah lewat belum ditandai selesai, akan dicoba lagi", "err", err)
	} else if n > 0 {
		slog.Info("booking selesai", "jumlah", n)
	}
}

// Maintain menjalankan pekerjaan berkala sampai ctx selesai: refund tertunda, kuota voucher, booking yang selesai, dan pemilik booking lama.
func (s *Bookings) Maintain(ctx context.Context) {
	tick := time.NewTicker(refundRetry)
	defer tick.Stop()
	for {
		s.CreditPendingRefunds(ctx)
		if err := s.repo.EscalateStale(ctx); err != nil {
			slog.Error("komplain lama belum diteruskan ke admin", "err", err)
		}
		s.creditComplaintRefunds(ctx)
		s.creditCharges(ctx)
		s.expireTickets(ctx)
		s.closePackages(ctx)
		s.creditPurchases(ctx)
		s.ReverseBalances(ctx)
		s.releaseVouchers(ctx)
		s.completeFinished(ctx)
		s.fillOwners(ctx)
		s.archiveOld(ctx)
		s.sendReminders(ctx)
		s.offerWaitlist(ctx)
		s.syncCalendars(ctx)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

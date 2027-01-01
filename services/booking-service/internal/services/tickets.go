package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/payment"
	"lockinspace/booking-service/internal/repository"
)

// TicketPrice dipakai untuk menentukan apakah pembelian butuh PIN.
func (s *Bookings) TicketPrice(ctx context.Context, typeID string) (int64, error) {
	sale, err := s.repo.TicketSale(ctx, typeID)
	return sale.Price, err
}

// BuyTickets mengambil kuota lalu memotong saldo atau membuat tagihan. Yang gratis langsung terbit. Tanpa biaya admin, dan
// tanpa kartu supaya tidak ada biaya kartu di atas harga tiket.
func (s *Bookings) BuyTickets(ctx context.Context, buyerID, typeID, sessionID string, quantity int, method, key string) (models.TicketOrder, error) {
	var none models.TicketOrder
	if quantity < 1 || quantity > models.TicketLimit {
		return none, RuleError{"Jumlah tiket tidak valid"}
	}
	sale, err := s.repo.TicketSale(ctx, typeID)
	if err != nil {
		return none, err
	}
	if !sale.Open {
		return none, repository.ErrSoldOut
	}
	if sale.Price > 0 {
		if method == models.MethodCard {
			return none, RuleError{"Metode pembayaran tidak tersedia"}
		}
		if method, err = s.method(method); err != nil {
			return none, err
		}
	}
	order := models.NewTicketOrder(sale, buyerID, quantity, method)
	order.SessionID = sessionID
	o, err := s.repo.AddTicketOrder(ctx, order, key)
	if errors.Is(err, repository.ErrRepeated) {
		return o, nil
	}
	if err != nil {
		return none, err
	}
	label := fmt.Sprintf("Tiket %s, %s", o.TypeName, o.EventTitle)
	switch {
	case o.Total == 0:
		err = s.repo.IssueFreeTickets(ctx, o.ID)
		if err == nil {
			s.ticketMail(o)
		}
	case o.Method == models.MethodBalance:
		ref := "BAL-" + o.ID
		err = s.repo.SetTicketPayment(ctx, o.ID, ref, "")
		if err == nil {
			err = s.balance.Debit(ctx, buyerID, o.ID, o.Currency, label, o.Total)
		}
		if err == nil {
			err = s.ApplyPayment(ctx, payment.Event{PaymentRef: ref, BookingID: o.ID, Amount: o.Total, Currency: o.Currency, Status: payment.Paid})
		}
	default:
		var charge payment.Checkout
		charge, err = s.pay.CreateCharge(ctx, payment.Charge{
			BookingID: o.ID, Description: label, Amount: o.Total, Currency: o.Currency,
			ReturnURL: s.cfg.PublicAppURL + "/my-bookings", ExpiresIn: s.cfg.HoldDuration, Method: o.Method,
		})
		if err == nil {
			err = s.repo.SetTicketPayment(ctx, o.ID, charge.Ref, charge.URL)
		}
	}
	if err == nil {
		return s.repo.TicketOrder(ctx, o.ID)
	}
	ctx = context.WithoutCancel(ctx)
	if cErr := s.repo.CancelTicketOrder(ctx, o.ID); cErr != nil {
		slog.Error("pesanan tiket gagal dibatalkan", "order_id", o.ID, "err", cErr)
	}
	s.ReverseBalances(ctx)
	return none, err
}

func (s *Bookings) MyTickets(ctx context.Context, buyerID string) ([]models.TicketOrder, error) {
	return s.repo.MyTickets(ctx, buyerID)
}

func (s *Bookings) ticketMail(o models.TicketOrder) {
	s.notify(o.BuyerID, "Tiket event kamu siap", fmt.Sprintf("%d tiket %s untuk %q sudah terbit. Tiket tidak bisa dikembalikan.\n\nQR-nya ada di %s/my-bookings",
		o.Quantity, o.TypeName, o.EventTitle, s.cfg.PublicAppURL))
}

// applyTickets menerima hasil pembayaran tiket.
func (s *Bookings) applyTickets(ctx context.Context, e payment.Event, paid bool) error {
	o, changed, err := s.repo.ApplyTicketPayment(ctx, e.BookingID, e.PaymentRef, e.Amount, e.Currency, paid)
	if errors.Is(err, repository.ErrNotFound) && s.experiences != nil { // Bukan tiket: mungkin booking experience.
		return s.experiences.apply(ctx, e, paid)
	}
	if err != nil || !changed {
		return err
	}
	switch o.Status {
	case models.TicketPaid:
		s.ticketMail(o)
	case models.TicketRefunded:
		s.creditTickets(context.WithoutCancel(ctx))
	}
	return nil
}

// creditTickets mengembalikan uang yang masuk sesudah kuotanya dilepas.
func (s *Bookings) creditTickets(ctx context.Context) {
	list, err := s.repo.UncreditedTickets(ctx)
	if err != nil {
		slog.Error("refund tiket tidak bisa dibaca", "err", err)
		return
	}
	for _, o := range list {
		_, err := s.pay.Refund(ctx, models.Refund{UserID: o.BuyerID, BookingID: o.ID, Amount: o.Total, Currency: o.Currency, SpaceTitle: o.EventTitle, Method: o.Method})
		if err == nil {
			err = s.repo.MarkTicketCredited(ctx, o.ID)
		}
		if err != nil {
			slog.Error("refund tiket belum masuk ke saldo, akan dicoba lagi", "order_id", o.ID, "err", err)
		}
	}
}

func (s *Bookings) expireTickets(ctx context.Context) {
	if s.experiences != nil {
		s.experiences.sweep(ctx)
	}
	if err := s.repo.ExpireTicketOrders(ctx); err != nil {
		slog.Error("pesanan tiket kedaluwarsa belum dilepas", "err", err)
	}
	s.creditTickets(ctx)
}

// ScanTicket: organizerID kosong berarti petugasnya admin.
func (s *Bookings) ScanTicket(ctx context.Context, token, organizerID, actorID string) (models.ScanResult, error) {
	return s.repo.ScanTicket(ctx, cleanToken(token), organizerID, actorID)
}

// StaffScan: staf space boleh memindai tiket event milik pemilik space itu, memakai sesi PIN yang sama.
func (s *Bookings) StaffScan(ctx context.Context, code, authorization, token string) (models.ScanResult, error) {
	space, err := s.staffSpace(ctx, code, authorization)
	if err != nil {
		return models.ScanResult{}, err
	}
	owner, err := s.ownerOf(ctx, space.ID)
	if err != nil {
		return models.ScanResult{}, err
	}
	if owner == "" {
		return models.ScanResult{}, repository.ErrNotFound
	}
	return s.ScanTicket(ctx, token, owner, "")
}

// CancelEvent dipakai admin kalau penyelenggara gagal: semua tiket lunas kembali penuh ke saldo pembelinya.
func (s *Bookings) CancelEvent(ctx context.Context, id, adminID, reason string) error {
	e, buyers, err := s.repo.CancelEvent(ctx, id, adminID, reason)
	if err != nil {
		return err
	}
	slices.Sort(buyers)
	for _, buyer := range slices.Compact(buyers) {
		s.notify(buyer, "Event dibatalkan", fmt.Sprintf("%q dibatalkan: %s\n\nUang tiket yang kamu bayar dikembalikan penuh ke saldo LockinSpace.", e.Title, reason))
	}
	s.notify(e.OrganizerID, "Event kamu dibatalkan admin", fmt.Sprintf("%q dibatalkan: %s\n\nSemua tiket di-refund ke pembeli.", e.Title, reason))
	s.creditTickets(context.WithoutCancel(ctx))
	return nil
}

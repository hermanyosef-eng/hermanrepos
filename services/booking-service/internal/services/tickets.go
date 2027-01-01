package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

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
func (s *Bookings) BuyTickets(ctx context.Context, buyerID, typeID string, quantity int, method, key string) (models.TicketOrder, error) {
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
	o, err := s.repo.AddTicketOrder(ctx, models.NewTicketOrder(sale, buyerID, quantity, method), key)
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
	if err := s.repo.ExpireTicketOrders(ctx); err != nil {
		slog.Error("pesanan tiket kedaluwarsa belum dilepas", "err", err)
	}
	s.creditTickets(ctx)
}

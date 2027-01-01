package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"lockinspace/booking-service/internal/events"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/payment"
	"lockinspace/booking-service/internal/repository"
)

var (
	ErrOrderClosed = RuleError{"Pesanan hanya bisa dibuat untuk booking lunas, paling lambat 30 menit sebelum sesi berakhir"}
	ErrChargeMethod = RuleError{"Booking yang dibayar dengan kartu hanya bisa ditambah dengan kartu, dan sebaliknya"}
)

// chargeMethod: refund kembali lewat jalur booking-nya, jadi kartu hanya untuk booking kartu.
func (s *Bookings) chargeMethod(b models.Booking, chosen string) (string, error) {
	card := b.PaymentMethod == models.MethodCard
	if chosen == "" && card {
		return models.MethodCard, nil
	}
	method, err := s.method(chosen)
	if err == nil && len(s.methods()) > 0 && card != (method == models.MethodCard) {
		err = ErrChargeMethod
	}
	return method, err
}

// own mengambil booking milik renterID; milik orang lain dijawab seperti yang tidak ada.
func (s *Bookings) own(ctx context.Context, renterID, id string) (models.Booking, error) {
	b, err := s.repo.ByID(ctx, id)
	if err == nil && b.RenterID != renterID {
		err = repository.ErrNotFound
	}
	return b, err
}

// quoteOrder menghitung pesanan dari daftar item space saat ini.
func (s *Bookings) quoteOrder(ctx context.Context, renterID, bookingID string, choices []models.AddonChoice, method string) (models.Booking, models.Charge, error) {
	var none models.Charge
	b, err := s.own(ctx, renterID, bookingID)
	if err != nil {
		return b, none, err
	}
	if !b.CanOrder(time.Now()) {
		return b, none, ErrOrderClosed
	}
	space, err := s.fetchSpaceFor(ctx, b.SpaceID, true)
	if err != nil {
		return b, none, err
	}
	lines, err := models.AddonLines(space.Addons, choices, b.Currency, b.DurationHours)
	if err == nil && len(lines) == 0 {
		err = models.ErrAddonUnavailable
	}
	if err != nil {
		return b, none, err
	}
	if method, err = s.chargeMethod(b, method); err != nil {
		return b, none, err
	}
	if err := s.retax(ctx, &b); err != nil {
		return b, none, err
	}
	return b, models.NewCharge(b, models.ChargeAddon, 0, lines, method), nil
}

func (s *Bookings) QuoteOrder(ctx context.Context, renterID, bookingID string, choices []models.AddonChoice, method string) (models.Charge, error) {
	_, c, err := s.quoteOrder(ctx, renterID, bookingID, choices, method)
	return c, err
}

// Order membuat pesanan susulan dan tagihannya.
func (s *Bookings) Order(ctx context.Context, renterID, bookingID string, choices []models.AddonChoice, method, key string) (models.Charge, error) {
	b, c, err := s.quoteOrder(ctx, renterID, bookingID, choices, method)
	if err != nil {
		return c, err
	}
	c.Key = key
	return s.charge(ctx, b, c)
}

// charge menyimpan tagihan lalu menagihnya. Saldo langsung dipotong; yang lain dijawab dengan alamat pembayaran.
func (s *Bookings) charge(ctx context.Context, b models.Booking, c models.Charge) (models.Charge, error) {
	saved, err := s.repo.AddCharge(ctx, c)
	if errors.Is(err, repository.ErrRepeated) {
		return saved, nil
	}
	if err != nil {
		return saved, err
	}
	label := fmt.Sprintf("Tambahan untuk %s", b.SpaceTitle)
	if saved.Method == models.MethodBalance {
		ref := "BAL-" + saved.ID
		err = s.repo.SetChargePayment(ctx, saved.ID, ref, "")
		if err == nil {
			err = s.balance.Debit(ctx, b.RenterID, saved.ID, saved.Currency, label, saved.Total)
		}
		if err == nil {
			err = s.ApplyPayment(ctx, payment.Event{PaymentRef: ref, BookingID: saved.ID, Amount: saved.Total, Currency: saved.Currency, Status: payment.Paid})
		}
		if err == nil {
			return s.repo.Charge(ctx, saved.ID)
		}
	} else {
		var charge payment.Checkout
		charge, err = s.pay.CreateCharge(ctx, payment.Charge{
			BookingID: saved.ID, Description: label, Amount: saved.Total, Currency: saved.Currency,
			ReturnURL: s.cfg.PublicAppURL + "/my-bookings", ExpiresIn: s.cfg.HoldDuration, Method: saved.Method,
		})
		if err == nil {
			err = s.repo.SetChargePayment(ctx, saved.ID, charge.Ref, charge.URL)
		}
		if err == nil {
			saved.PaymentURL = charge.URL
			return saved, nil
		}
	}
	ctx = context.WithoutCancel(ctx)
	if cErr := s.repo.CancelCharge(ctx, saved.ID); cErr != nil {
		slog.Error("tagihan tambahan gagal dibatalkan", "charge_id", saved.ID, "err", cErr)
	}
	s.ReverseBalances(ctx)
	return models.Charge{}, err
}

// applyCharge menerima webhook untuk tagihan tambahan.
func (s *Bookings) applyCharge(ctx context.Context, e payment.Event, paid bool) error {
	c, b, changed, err := s.repo.ApplyCharge(ctx, e.BookingID, e.PaymentRef, e.Amount, e.Currency, paid, s.bufferOf(ctx))
	if errors.Is(err, repository.ErrNotFound) { // Bukan tagihan tambahan: mungkin pembelian paket jam.
		return s.applyPurchase(ctx, e, paid)
	}
	if err != nil || !changed {
		return err
	}
	switch c.Status {
	case models.ChargeRefunded:
		s.creditCharges(ctx)
	case models.ChargePaid:
		subject, body := "Pesanan tambahan sudah dibayar", fmt.Sprintf("Pesanan tambahan untuk %s sudah kami terima. Kwitansinya terlampir.", b.SpaceTitle)
		if c.Kind == models.ChargeExtend {
			subject, body = "Jam tambahan sudah dibayar", fmt.Sprintf("Jam booking %s sudah diperpanjang. Kwitansinya terlampir.", b.SpaceTitle)
		} else if c.Kind == models.ChargeReschedule {
			subject, body = "Jadwal booking sudah dipindah", fmt.Sprintf("Selisih harga sudah dibayar dan jadwal %s sudah dipindah. Kwitansinya terlampir.", b.SpaceTitle)
		} else if b.OwnerID != "" {
			s.publish(events.NotificationSend, events.Notification{UserID: b.OwnerID, Subject: "Ada pesanan tambahan",
				Body: fmt.Sprintf("Ada pesanan tambahan untuk %s. Lihat di %s/owner/addons", b.SpaceTitle, s.cfg.PublicAppURL)})
		}
		go s.sendReceipt(b, subject, body)
	}
	return nil
}

// bufferOf menanyakan jeda antar booking ke space-service; hanya dipakai saat tagihannya memindahkan jadwal.
func (s *Bookings) bufferOf(ctx context.Context) func(models.Booking) time.Duration {
	return func(b models.Booking) time.Duration {
		space, err := s.fetchSpaceFor(ctx, b.SpaceID, true)
		if err != nil {
			return 0
		}
		room, err := space.ForRoom(b.RoomID)
		if err != nil {
			return 0
		}
		return room.Buffer()
	}
}

// creditCharges mengembalikan uang tagihan yang ditolak atau terlambat. Yang gagal diulang oleh Maintain.
func (s *Bookings) creditCharges(ctx context.Context) {
	list, err := s.repo.UncreditedCharges(ctx)
	if err != nil {
		slog.Error("refund tagihan tambahan tidak bisa dibaca", "err", err)
		return
	}
	for _, r := range list {
		if _, err := s.pay.Refund(ctx, r); err != nil {
			slog.Error("refund tagihan tambahan belum masuk, akan dicoba lagi", "charge_id", r.BookingID, "err", err)
			continue
		}
		if first, err := s.repo.MarkChargeCredited(ctx, r.BookingID); err == nil && first {
			s.publish(events.RefundCredited, events.Refund{UserID: r.UserID, BookingID: r.BookingID, SpaceTitle: r.SpaceTitle, Amount: r.Amount, Currency: r.Currency, Method: r.Method})
		}
	}
}

// Charges: tagihan tambahan satu booking milik customer.
func (s *Bookings) Charges(ctx context.Context, renterID, bookingID string) ([]models.Charge, error) {
	if _, err := s.own(ctx, renterID, bookingID); err != nil {
		return nil, err
	}
	return s.repo.Charges(ctx, bookingID)
}

func (s *Bookings) OwnerOrders(ctx context.Context, ownerID string) ([]models.OwnerOrder, error) {
	return s.repo.OwnerOrders(ctx, ownerID)
}

func (s *Bookings) ServeOrder(ctx context.Context, ownerID, id string) error {
	return s.repo.ServeCharge(ctx, ownerID, id)
}

// RejectOrder mengembalikan uang pesanan yang tidak bisa dipenuhi.
func (s *Bookings) RejectOrder(ctx context.Context, ownerID, id string) error {
	c, err := s.repo.RejectCharge(ctx, ownerID, id)
	if err != nil {
		return err
	}
	s.creditCharges(context.WithoutCancel(ctx))
	if b, err := s.repo.ByID(ctx, c.BookingID); err == nil {
		s.publish(events.NotificationSend, events.Notification{UserID: b.RenterID, Subject: "Pesanan tambahan ditolak",
			Body: fmt.Sprintf("Pesanan tambahan untuk %s tidak bisa dipenuhi. Uangnya dikembalikan penuh.", b.SpaceTitle)})
	}
	return nil
}

// chargeReschedule menagih selisih harga. Jadwal lama tetap berlaku sampai lunas.
func (s *Bookings) chargeReschedule(ctx context.Context, b models.Booking, room models.SpaceRules, start, end time.Time, diff int64) (models.Booking, error) {
	busy, err := s.repo.Busy(ctx, []string{room.ID}, start.Add(-room.Buffer()), end.Add(room.Buffer()), b.ID)
	if err != nil {
		return b, err
	}
	if len(busy[room.ID]) > 0 {
		return b, repository.ErrOverlap
	}
	method := models.MethodQRIS
	if b.PaymentMethod == models.MethodCard {
		method = models.MethodCard
	}
	if len(s.methods()) == 0 { // Gateway sungguhan memilih metode di halamannya.
		method = ""
	}
	if err := s.retax(ctx, &b); err != nil {
		return b, err
	}
	c := models.NewCharge(b, models.ChargeReschedule, diff, nil, method)
	c.NewStart, c.NewEnd = &start, &end
	// Satu tagihan pindah jadwal saja yang menunggu: jam yang sama dipakai lagi, selain itu yang lama dibatalkan.
	open, total, err := s.pendingReschedule(ctx, b.ID)
	if err != nil {
		return b, err
	}
	if open != nil && open.NewStart.Equal(start) && open.PaymentURL != "" {
		b.Charge = open
		return b, nil
	}
	if err := s.dropReschedule(ctx, open); err != nil {
		return b, err
	}
	c.Key = fmt.Sprintf("resched-%d-%d", start.Unix(), total)
	saved, err := s.charge(ctx, b, c)
	if err != nil {
		return b, err
	}
	b.Charge = &saved
	return b, nil
}

func (s *Bookings) pendingReschedule(ctx context.Context, bookingID string) (*models.Charge, int, error) {
	list, err := s.repo.Charges(ctx, bookingID)
	if err != nil {
		return nil, 0, err
	}
	for _, c := range list {
		if c.Kind == models.ChargeReschedule && c.Status == models.ChargePending && c.NewStart != nil {
			return &c, len(list), nil
		}
	}
	return nil, len(list), nil
}

// dropReschedule membatalkan tagihan yang menunggu. Kalau tetap dibayar, uangnya dikembalikan.
func (s *Bookings) dropReschedule(ctx context.Context, c *models.Charge) error {
	if c == nil {
		return nil
	}
	return s.repo.CancelCharge(ctx, c.ID)
}

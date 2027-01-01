package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"lockinspace/booking-service/internal/config"
	"lockinspace/booking-service/internal/events"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/payment"
	"lockinspace/booking-service/internal/repository"
)

func (s *Bookings) CreatePackage(ctx context.Context, ownerID string, in models.PackageInput) (models.Package, error) {
	space, err := s.fetchSpace(ctx, in.SpaceID)
	if err != nil {
		return models.Package{}, err
	}
	if space.OwnerID != ownerID {
		return models.Package{}, repository.ErrNotFound
	}
	room, err := space.ForRoom(in.RoomID)
	if err != nil {
		return models.Package{}, err
	}
	in.RoomID = room.ID
	return s.repo.CreatePackage(ctx, models.Package{OwnerID: ownerID, Title: room.Title, Currency: space.Currency, PackageInput: in})
}

func (s *Bookings) OwnerPackages(ctx context.Context, ownerID string) ([]models.Package, error) {
	return s.repo.OwnerPackages(ctx, ownerID)
}

func (s *Bookings) SpacePackages(ctx context.Context, spaceID string) ([]models.Package, error) {
	return s.repo.SpacePackages(ctx, spaceID)
}

func (s *Bookings) SetPackageActive(ctx context.Context, ownerID, id string, active bool) error {
	return s.repo.SetPackageActive(ctx, ownerID, id, active)
}

func (s *Bookings) Purchases(ctx context.Context, renterID string) ([]models.Purchase, error) {
	return s.repo.Purchases(ctx, renterID)
}

// QuotePackage menghitung yang dibayar saat membeli: harga paket, biaya admin, pajak, dan biaya kartu.
func (s *Bookings) QuotePackage(ctx context.Context, renterID, id, method string) (models.Purchase, error) {
	p, err := s.repo.Package(ctx, id)
	if err != nil {
		return models.Purchase{}, err
	}
	if !p.IsActive {
		return models.Purchase{}, repository.ErrNotFound
	}
	if p.OwnerID == renterID {
		return models.Purchase{}, ErrOwnSpace
	}
	space, err := s.fetchSpace(ctx, p.SpaceID)
	if err != nil {
		return models.Purchase{}, err
	}
	if _, err := space.ForRoom(p.RoomID); err != nil {
		return models.Purchase{}, err
	}
	country, ok := config.CountryByCurrency(p.Currency)
	if !ok {
		return models.Purchase{}, fmt.Errorf("mata uang paket %s tidak dikenal", p.Currency)
	}
	if method, err = s.method(method); err != nil {
		return models.Purchase{}, err
	}
	commission, err := s.repo.CommissionFor(ctx, p.OwnerID, p.Currency)
	if err != nil {
		return models.Purchase{}, err
	}
	tax, err := s.taxRate(ctx, country)
	if err != nil {
		return models.Purchase{}, err
	}
	price := models.Calculate(p.Price, 0, models.Fees{Admin: country.CustomerAdminFee, Tax: tax}, commission, nil)
	out := models.Purchase{
		PackageID: p.ID, RenterID: renterID, OwnerID: p.OwnerID, SpaceID: p.SpaceID, RoomID: p.RoomID, Title: p.Title, Name: p.Name,
		HoursTotal: p.Hours, Price: p.Price, AdminFee: price.AdminFeeAmount, TaxRate: price.TaxRate, TaxAmount: price.TaxAmount,
		Total: price.TotalPaidAmount, Commission: commission, Currency: p.Currency, ValidDays: p.ValidDays, PackageTerms: p.PackageTerms, Method: method,
	}
	if method == models.MethodCard {
		out.CardFee = models.CardFee.Of(out.Total)
		out.Total += out.CardFee
	}
	return out, nil
}

// BuyPackage membuat pembelian lalu memotong saldo atau membuat tagihan. ID tagihannya adalah ID pembelian.
func (s *Bookings) BuyPackage(ctx context.Context, renterID, id, method, key string) (models.Purchase, error) {
	quote, err := s.QuotePackage(ctx, renterID, id, method)
	if err != nil {
		return quote, err
	}
	p, err := s.repo.AddPurchase(ctx, quote, key)
	if errors.Is(err, repository.ErrRepeated) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	label := fmt.Sprintf("Paket %s, %s", p.Name, p.Title)
	if p.Method == models.MethodBalance {
		ref := "BAL-" + p.ID
		err = s.repo.SetPurchasePayment(ctx, p.ID, ref, "")
		if err == nil {
			err = s.balance.Debit(ctx, renterID, p.ID, p.Currency, label, p.Total)
		}
		if err == nil {
			err = s.ApplyPayment(ctx, payment.Event{PaymentRef: ref, BookingID: p.ID, Amount: p.Total, Currency: p.Currency, Status: payment.Paid})
		}
		if err == nil {
			return s.repo.Purchase(ctx, p.ID)
		}
	} else {
		var charge payment.Checkout
		charge, err = s.pay.CreateCharge(ctx, payment.Charge{
			BookingID: p.ID, Description: label, Amount: p.Total, Currency: p.Currency,
			ReturnURL: s.cfg.PublicAppURL + "/my-balance", ExpiresIn: s.cfg.HoldDuration, Method: p.Method,
		})
		if err == nil {
			err = s.repo.SetPurchasePayment(ctx, p.ID, charge.Ref, charge.URL)
		}
		if err == nil {
			p.PaymentURL = charge.URL
			return p, nil
		}
	}
	ctx = context.WithoutCancel(ctx)
	if cErr := s.repo.CancelPurchase(ctx, p.ID); cErr != nil {
		slog.Error("pembelian paket gagal dibatalkan", "purchase_id", p.ID, "err", cErr)
	}
	s.ReverseBalances(ctx)
	return models.Purchase{}, err
}

// applyPurchase menerima hasil pembayaran paket.
func (s *Bookings) applyPurchase(ctx context.Context, e payment.Event, paid bool) error {
	p, changed, err := s.repo.ApplyPurchase(ctx, e.BookingID, e.PaymentRef, e.Amount, e.Currency, paid)
	if errors.Is(err, repository.ErrNotFound) { // Bukan paket jam: mungkin tiket event.
		return s.applyTickets(ctx, e, paid)
	}
	if err != nil || !changed {
		return err
	}
	switch p.Status {
	case models.PurchaseActive:
		s.notify(p.RenterID, "Paket jam kamu aktif", fmt.Sprintf("Paket %s (%d jam) untuk %s sudah bisa dipakai saat booking.\n\nLihat sisa jamnya di %s/my-balance", p.Name, p.HoursTotal, p.Title, s.cfg.PublicAppURL))
		s.notify(p.OwnerID, "Paket jam terjual", fmt.Sprintf("Paket %s untuk %s baru saja dibeli. Bagianmu cair per sesi yang selesai.", p.Name, p.Title))
	case models.PurchaseRefunded:
		s.creditPurchases(context.WithoutCancel(ctx))
	}
	return nil
}

// closePackages menutup paket yang kedaluwarsa: sisa jam hangus untuk owner, atau di-refund kalau karena owner atau admin.
func (s *Bookings) closePackages(ctx context.Context) {
	list, err := s.repo.ExpiredPurchases(ctx)
	if err != nil {
		slog.Error("paket kedaluwarsa tidak bisa dibaca", "err", err)
		return
	}
	for _, p := range list {
		space, err := s.fetchSpaceFor(ctx, p.SpaceID, true)
		serving := err == nil
		if serving {
			room, rErr := space.ForRoom(p.RoomID)
			serving = rErr == nil && !room.Blocks(*p.ExpiresAt, p.ExpiresAt.Add(time.Hour))
		} else if !errors.Is(err, ErrSpaceNotFound) && !errors.Is(err, ErrSpaceInactive) {
			slog.Error("space paket tidak bisa dimuat, dicoba lagi", "purchase_id", p.ID, "err", err)
			continue
		}
		refund, net := p.Close(serving)
		if err := s.repo.ClosePurchase(ctx, p.ID, p.HoursUsed, refund, net); err != nil {
			slog.Error("paket belum ditutup", "purchase_id", p.ID, "err", err)
		}
	}
}

// creditPurchases memasukkan refund paket ke saldo. auth-service menolak ID yang sama dua kali, jadi aman diulang.
func (s *Bookings) creditPurchases(ctx context.Context) {
	list, err := s.repo.UncreditedPurchases(ctx)
	if err != nil {
		slog.Error("refund paket tidak bisa dibaca", "err", err)
		return
	}
	for _, p := range list {
		_, err := s.pay.Refund(ctx, models.Refund{UserID: p.RenterID, BookingID: p.ID, Amount: p.Refund, Currency: p.Currency, SpaceTitle: p.Title, Method: p.Method})
		if err == nil {
			err = s.repo.MarkPurchaseCredited(ctx, p.ID)
		}
		if err != nil {
			slog.Error("refund paket belum masuk ke saldo, akan dicoba lagi", "purchase_id", p.ID, "err", err)
		}
	}
}

// packagePrice memeriksa bahwa paketnya boleh dipakai untuk jadwal ini, lalu menghitung nilai jam yang terpakai.
// Voucher, item tambahan, dan diskon tidak digabung; item tambahan dipesan sesudah booking jadi.
func (s *Bookings) packagePrice(ctx context.Context, o Order, v checked) (models.Price, error) {
	p, err := s.repo.Purchase(ctx, o.PackageID)
	if err != nil {
		return models.Price{}, err
	}
	loc := v.price.Schedule.Location
	switch {
	case o.VoucherCode != "" || len(o.Addons) > 0:
		return models.Price{}, RuleError{"Jam paket tidak digabung dengan voucher atau item tambahan"}
	case p.Status != models.PurchaseActive || p.RoomID != v.room.ID || p.HoursLeft() < v.hours || !p.ExpiresAt.After(o.Start) || !p.Allows(o.Start, o.End, loc):
		return models.Price{}, models.ErrPackageHours
	}
	rent, tax := p.Share(p.Price, v.hours), p.Share(p.TaxAmount, v.hours)
	return models.Price{SubtotalAmount: rent, TaxRate: p.TaxRate, TaxAmount: tax, TotalPaidAmount: rent + tax}, nil
}

// createFromPackage: booking-nya langsung lunas, tanpa tagihan.
func (s *Bookings) createFromPackage(ctx context.Context, renterID string, o Order, v checked) (Created, error) {
	if _, err := s.packagePrice(ctx, o, v); err != nil {
		return Created{}, err
	}
	p, err := s.repo.Purchase(ctx, o.PackageID)
	if err != nil {
		return Created{}, err
	}
	if p.RenterID != renterID { // Dijawab sama seperti paket yang tidak bisa dipakai.
		return Created{}, models.ErrPackageHours
	}
	space, room := v.space, v.room
	url := s.cfg.PublicAppURL + "/my-bookings"
	b, err := s.repo.CreateFromPackage(ctx, models.Booking{
		SpaceID: space.ID, RoomID: room.ID, SpaceTitle: room.Title, RenterID: renterID, StartTime: o.Start, EndTime: o.End,
		DurationHours: v.hours, Currency: space.Currency, Timezone: space.Timezone, Policy: space.Policy, IdempotencyKey: o.Key,
	}, o.PackageID, "", room.Buffer())
	if errors.Is(err, repository.ErrRepeated) {
		return Created{b, url, b.CreatedAt}, nil
	}
	if err != nil {
		return Created{}, err
	}
	s.publish(events.BookingCreated, struct {
		models.Booking
		OwnerID string `json:"owner_id"`
	}{b, space.OwnerID})
	go s.sendReceipt(b, "Booking kamu sudah dikonfirmasi", fmt.Sprintf("Booking %s memakai %d jam dari paketmu. Kwitansinya terlampir.", b.SpaceTitle, b.DurationHours))
	return Created{b, url, b.CreatedAt}, nil
}

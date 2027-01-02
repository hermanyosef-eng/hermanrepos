package services

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"lockinspace/booking-service/internal/calendar"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
)

// ErrQuoteChanged: refund yang disetujui customer tidak sama lagi, misalnya karena hari sudah berganti.
var ErrQuoteChanged = errors.New("rincian pembatalan berubah")

// addActions mengisi apa yang masih bisa dilakukan customer pada bookingnya.
func (s *Bookings) addActions(b *models.MyBooking, now time.Time) {
	if b.Status != models.StatusConfirmed || !b.StartTime.After(now) || b.Cancellation != nil && !b.Cancellation.IsFinal() {
		return
	}
	b.CanReschedule = b.SpaceServing && b.CheckReschedule(now) == nil
	if q, err := b.Settle(now); err == nil {
		b.CancelQuote = &q
	}
}

// renterBooking memuat booking untuk penyewanya sendiri. Orang lain mendapat ErrNotFound.
func (s *Bookings) renterBooking(ctx context.Context, renterID, id string) (models.Booking, error) {
	b, err := s.repo.ByID(ctx, id)
	if err == nil && b.RenterID != renterID {
		return models.Booking{}, repository.ErrNotFound
	}
	return b, err
}

// Reschedule memindahkan booking lunas ke jadwal lain di room yang sama. Durasi dan harganya tetap. Tetap bisa saat space-nya dijeda
// pemiliknya, karena jeda hanya menghentikan booking baru.
// move adalah pindah jadwal yang sudah lolos pemeriksaan. diff: selisih sewa yang harus dibayar dulu.
type move struct {
	b          models.Booking
	space      models.SpaceRules
	room       models.SpaceRules
	start, end time.Time
	loc        *time.Location
	diff       int64
}

func (s *Bookings) planMove(ctx context.Context, renterID, id string, start time.Time) (move, error) {
	var none move
	b, err := s.renterBooking(ctx, renterID, id)
	if err != nil {
		return none, err
	}
	// Diskon last-minute berlaku untuk sesi besok saja, jadi tidak boleh ikut pindah ke tanggal lain.
	if b.DiscountAmount > 0 && b.VoucherCode == nil {
		return none, RuleError{"Booking dengan diskon last-minute tidak bisa pindah jadwal"}
	}
	now := time.Now()
	if b.Status != models.StatusConfirmed || !b.StartTime.After(now) {
		return none, repository.ErrState
	}
	if err := b.CheckReschedule(now); err != nil {
		return none, err
	}
	space, err := s.fetchSpaceFor(ctx, b.SpaceID, true)
	if err != nil {
		return none, err
	}
	room, err := space.ForRoom(b.RoomID)
	if err != nil {
		return none, err
	}
	loc, err := room.Location()
	if err != nil {
		return none, err
	}
	if err := models.CheckLead(start, now, loc); err != nil {
		return none, err
	}
	end := start.Add(time.Duration(b.DurationHours) * time.Hour)
	if start.Equal(b.StartTime) {
		return none, RuleError{"Pilih jadwal yang berbeda dari jadwal sekarang"}
	}
	if err := room.CheckOpen(start, end); err != nil {
		return none, RuleError{err.Error()}
	}
	// Booking yang memakai jam paket hanya boleh pindah ke jadwal yang diizinkan paketnya, sebelum paketnya habis.
	if b.PaymentMethod == models.MethodPackage {
		p, err := s.repo.BookingPurchase(ctx, b.ID)
		if err != nil {
			return none, err
		}
		if !p.ExpiresAt.After(start) || !p.Allows(start, end, loc) {
			return none, models.ErrPackageHours
		}
	}
	// Syarat voucher tetap berlaku di jadwal baru, supaya diskon hari kerja tidak bisa dipindah ke akhir pekan.
	if b.VoucherCode != nil {
		v, err := s.repo.VoucherByCode(ctx, *b.VoucherCode)
		if err != nil && !errors.Is(err, repository.ErrVoucherNotFound) {
			return none, err
		}
		if err == nil {
			if err := v.Allows(models.Schedule{RoomID: b.RoomID, Start: start, End: end, Location: loc}); err != nil {
				return none, RuleError{err.Error()}
			}
		}
	}
	// Jadwal yang lebih mahal membayar selisihnya; yang lebih murah tidak mendapat pengembalian.
	newRent := room.Rent(start, end, loc)
	diff := min(newRent-room.Rent(b.StartTime, b.EndTime, loc), newRent-b.SubtotalAmount)
	if b.PaymentMethod == models.MethodPackage {
		diff = 0
	}
	return move{b, space, room, start, end, loc, max(diff, 0)}, nil
}

// QuoteReschedule memperlihatkan biaya tambahan sebelum jadwalnya dipindah. Total 0 berarti gratis.
func (s *Bookings) QuoteReschedule(ctx context.Context, renterID, id string, start time.Time) (models.Charge, error) {
	m, err := s.planMove(ctx, renterID, id, start)
	if err != nil || m.diff == 0 {
		return models.Charge{Currency: m.b.Currency}, err
	}
	if err := s.retax(ctx, &m.b); err != nil {
		return models.Charge{}, err
	}
	return models.NewCharge(m.b, models.ChargeReschedule, m.diff, nil, m.b.PaymentMethod), nil
}

func (s *Bookings) Reschedule(ctx context.Context, renterID, id string, start time.Time) (models.Booking, error) {
	m, err := s.planMove(ctx, renterID, id, start)
	if err != nil {
		return m.b, err
	}
	b, space, room, end, loc := m.b, m.space, m.room, m.end, m.loc
	if m.diff > 0 {
		return s.chargeReschedule(ctx, b, room, start, end, m.diff)
	}
	open, _, err := s.pendingReschedule(ctx, b.ID)
	if err != nil {
		return b, err
	}
	if err := s.dropReschedule(ctx, open); err != nil {
		return b, err
	}
	moved, err := s.repo.Reschedule(ctx, b, start, end, room.Buffer())
	if err != nil {
		return b, err
	}
	when := func(t time.Time) string { return t.In(loc).Format("02/01/2006 15:04 MST") }
	body := fmt.Sprintf("Jadwal booking %s pindah dari %s ke %s.", b.SpaceTitle, when(b.StartTime), when(start))
	s.notify(b.RenterID, "Jadwal booking kamu sudah pindah", body+"\n\nLihat detailnya di "+s.cfg.PublicAppURL+"/my-bookings")
	s.notify(cmp.Or(b.OwnerID, space.OwnerID), "Customer memindahkan jadwal booking", body+"\n\nLihat detailnya di "+s.cfg.PublicAppURL+"/owner/dashboard?tab=bookings")
	return moved, nil
}

// Cancel membatalkan booking lunas atas permintaan penyewanya, dengan denda sesuai kebijakan yang tersimpan di booking.
// expected adalah refund yang dilihat customer sebelum menyetujui; nil berarti tidak diperiksa.
func (s *Bookings) Cancel(ctx context.Context, renterID, id, reason string, expected *int64) (models.Settlement, error) {
	b, err := s.renterBooking(ctx, renterID, id)
	if err != nil {
		return models.Settlement{}, err
	}
	now := time.Now()
	if b.Status != models.StatusConfirmed || !b.StartTime.After(now) {
		return models.Settlement{}, repository.ErrState
	}
	out, err := b.Settle(now)
	if err != nil {
		return out, err
	}
	if expected != nil && *expected != out.RefundAmount {
		return out, ErrQuoteChanged
	}
	cancellationID, err := s.repo.CancelByRenter(ctx, b, out, reason)
	if err != nil {
		return out, err
	}
	if out.RefundAmount > 0 {
		refund := models.Refund{CancellationID: cancellationID, UserID: b.RenterID, BookingID: b.ID, Amount: out.RefundAmount, Currency: b.Currency, SpaceTitle: b.SpaceTitle, Method: b.PaymentMethod}
		if err := s.creditRefund(context.WithoutCancel(ctx), refund); err != nil {
			slog.Error("refund belum masuk ke saldo, akan dicoba lagi", "booking_id", b.ID, "err", err)
		}
	}
	owner, err := s.bookingOwner(ctx, b)
	if err != nil {
		slog.Warn("pemilik space tidak bisa dimuat", "err", err)
	}
	if owner != "" {
		body := "Booking %s dibatalkan customer dan slotnya sudah kosong lagi."
		if out.PenaltyAmount > 0 {
			body += " Denda pembatalannya masuk ke pendapatanmu."
		}
		s.notify(owner, "Customer membatalkan booking", fmt.Sprintf(body, b.SpaceTitle)+"\n\nLihat detailnya di "+s.cfg.PublicAppURL+"/owner/dashboard?tab=finance")
	}
	return out, nil
}

// Calendar membuat file .ics satu booking untuk penyewa, pemilik space, atau admin.
func (s *Bookings) Calendar(ctx context.Context, actor Actor, id string) ([]byte, error) {
	b, err := s.repo.ByID(ctx, id)
	if err != nil {
		return nil, err
	}
	spaces, err := s.spacesByID(ctx, []string{b.SpaceID})
	if err != nil {
		return nil, err
	}
	sp := spaces[b.SpaceID]
	if actor.ID != b.RenterID && actor.ID != cmp.Or(b.OwnerID, sp.OwnerID) && !models.IsAdmin(actor.Role) {
		return nil, repository.ErrNotFound
	}
	if b.Status == models.StatusPending || b.Status == models.StatusCancelled {
		return nil, ErrUnpaid
	}
	return calendar.Render("LockinSpace", []calendar.Event{s.event(b, b.SpaceTitle, sp.Address, "/my-bookings")}, time.Now()), nil
}

// calendarHistory: feed tetap memuat booking yang baru lewat, supaya tidak langsung hilang dari kalender pemilik.
const calendarHistory = 30 * 24 * time.Hour

// RoomFeed membuat feed iCal satu room. Isinya hanya jadwal, tanpa nama customer, karena siapa pun yang memegang URL-nya bisa membacanya.
func (s *Bookings) RoomFeed(ctx context.Context, roomID, token string) ([]byte, error) {
	if token == "" || len(token) > 64 {
		return nil, repository.ErrNotFound
	}
	room, err := s.roomCalendar(ctx, roomID, token)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	list, err := s.repo.ActiveInRoom(ctx, roomID, now.Add(-calendarHistory))
	if err != nil {
		return nil, err
	}
	items := make([]calendar.Event, len(list))
	for i, b := range list {
		items[i] = s.event(b, room.Title, room.Location, "/owner/dashboard?tab=bookings")
	}
	return calendar.Render(room.Title, items, now), nil
}

func (s *Bookings) event(b models.Booking, title, location, page string) calendar.Event {
	e := calendar.Event{UID: b.ID + "@lockinspace", Start: b.StartTime, End: b.EndTime, Sequence: b.RescheduleCount,
		Summary: "LockinSpace: " + title, Location: location, Description: s.cfg.PublicAppURL + page}
	if b.InvoiceNumber != nil {
		e.Description = *b.InvoiceNumber + "\n" + e.Description
	}
	return e
}

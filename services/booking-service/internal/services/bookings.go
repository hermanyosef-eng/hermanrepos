// Package services berisi alur pembuatan booking dan pembayaran.
package services

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"lockinspace/booking-service/internal/config"
	"lockinspace/booking-service/internal/events"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/payment"
	"lockinspace/booking-service/internal/repository"
	"lockinspace/booking-service/internal/storage"
)

// RuleError adalah pelanggaran aturan booking yang aman ditampilkan ke user.
type RuleError struct{ Msg string }

func (e RuleError) Error() string { return e.Msg }

// ErrRenterInactive: akun penyewa dinonaktifkan admin.
var ErrRenterInactive = errors.New("akun penyewa nonaktif")

// ErrOwnSpace: pemilik space yang juga customer mencoba menyewa space-nya sendiri.
var ErrOwnSpace = errors.New("space milik sendiri")

// ErrPaymentClosed: booking sudah dibayar, dibatalkan, atau batas waktu bayarnya lewat.
var ErrPaymentClosed = errors.New("booking tidak bisa dibayar lagi")

var (
	// ErrKeyReused: Idempotency-Key yang sama dikirim untuk jadwal atau voucher lain.
	ErrKeyReused = errors.New("kunci permintaan sudah dipakai")
	// ErrStillCreating: permintaan pertamanya masih membuat tagihan.
	ErrStillCreating = errors.New("booking masih diproses")
)

type Bookings struct {
	cfg  config.Config
	repo Store
	bus  Publisher
	pay     payment.PaymentProvider
	balance payment.Balance
	evidence storage.Provider
	// experiences diisi NewExperiences.
	experiences *Experiences
}

func NewBookings(cfg config.Config, repo Store, bus Publisher, pay payment.PaymentProvider) *Bookings {
	return &Bookings{cfg: cfg, repo: repo, bus: bus, pay: pay, balance: payment.NewBalance(cfg)}
}

// publish berjalan di belakang: RabbitMQ yang mati tidak boleh menggagalkan booking yang sudah tersimpan.
func (s *Bookings) publish(eventType string, data any) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := s.bus.Publish(ctx, eventType, data); err != nil {
			slog.Error("event gagal dikirim", "event", eventType, "err", err)
		}
	}()
}

type Created struct {
	Booking    models.Booking `json:"booking"`
	PaymentURL string         `json:"payment_url"`
	ExpiresAt  time.Time      `json:"expires_at"`
}

// Order adalah jadwal yang diminta customer. VoucherCode boleh kosong.
type Order struct {
	SpaceID, RoomID string
	Start, End      time.Time
	VoucherCode     string
	Key             string // Idempotency-Key, boleh kosong
	Method          string // metode bayar; kosong memakai pilihan bawaan
	Addons          []models.AddonChoice
	PackageID       string // ID pembelian paket; booking-nya dibayar dengan jam paket
}

// checked adalah Order yang sudah lolos aturan space, dan siap dihitung harganya.
type checked struct {
	space, room models.SpaceRules
	hours       int
	price       models.PriceInput
}

// check: ambil aturan space dan room -> validasi durasi dan jam operasional -> siapkan harga sewa dan biaya di negara space-nya.
func (s *Bookings) check(ctx context.Context, o Order) (out checked, err error) {
	if out.space, err = s.fetchSpace(ctx, o.SpaceID); err != nil {
		return out, err
	}
	if out.room, err = out.space.ForRoom(o.RoomID); err != nil {
		return out, err
	}
	loc, err := out.room.Location()
	if err != nil {
		return out, err
	}
	now := time.Now()
	if err = models.CheckLead(o.Start, now, loc); err != nil {
		return out, err
	}
	if out.hours, err = models.DurationHours(o.Start, o.End, now, out.room); err != nil {
		return out, RuleError{err.Error()}
	}
	if err = out.room.CheckOpen(o.Start, o.End); err != nil {
		return out, RuleError{err.Error()}
	}
	country, ok := config.CountryByCurrency(out.space.Currency)
	if !ok {
		return out, fmt.Errorf("mata uang space %s tidak dikenal: %q", out.space.ID, out.space.Currency)
	}
	tax, err := s.taxRate(ctx, country)
	if err != nil {
		return out, err
	}
	lines, err := models.AddonLines(out.space.Addons, o.Addons, out.space.Currency, out.hours)
	if err != nil {
		return out, err
	}
	out.price = models.PriceInput{
		Addons: lines, Offered: out.space.Addons,
		OwnerID: out.space.OwnerID, SpaceID: out.space.ID, Currency: out.space.Currency,
		Subtotal: out.room.Rent(o.Start, o.End, loc), LastMinute: out.room.LastMinute(o.Start, now, loc), VoucherCode: models.CleanCode(o.VoucherCode),
		Fees: models.Fees{Admin: country.CustomerAdminFee, Tax: tax},
		Schedule: models.Schedule{RoomID: out.room.ID, Start: o.Start, End: o.End, Location: loc},
	}
	if out.price.Method, err = s.method(o.Method); err != nil {
		return out, err
	}
	return out, nil
}

// Quote adalah jawaban POST /bookings/calculate. Slotnya belum dikunci.
type Quote struct {
	Currency      string `json:"currency"`
	DurationHours int    `json:"duration_hours"`
	models.Price
	Methods []string `json:"methods"` // pilihan metode bayar; kosong berarti dipilih di halaman gateway
}

func (s *Bookings) Calculate(ctx context.Context, o Order) (Quote, error) {
	v, err := s.check(ctx, o)
	if err != nil {
		return Quote{}, err
	}
	if o.PackageID != "" {
		p, err := s.packagePrice(ctx, o, v)
		return Quote{v.space.Currency, v.hours, p, []string{}}, err
	}
	p, err := s.repo.Quote(ctx, v.price)
	return Quote{v.space.Currency, v.hours, p, s.methods()}, err
}

// Create: periksa jadwal -> kunci slot dan voucher -> buat tagihan.
func (s *Bookings) Create(ctx context.Context, renterID string, o Order) (Created, error) {
	v, err := s.check(ctx, o)
	if v.space.OwnerID == renterID && v.space.OwnerID != "" {
		return Created{}, ErrOwnSpace
	}
	if err != nil {
		return Created{}, err
	}
	space, room := v.space, v.room
	// Sesi yang baru dinonaktifkan bisa lolos dari gateway selama beberapa detik, jadi statusnya dicek lagi di sini.
	renter, err := s.users(ctx, renterID)
	if err != nil {
		return Created{}, err
	}
	if !renter[renterID].IsActive {
		return Created{}, ErrRenterInactive
	}
	if o.PackageID != "" {
		return s.createFromPackage(ctx, renterID, o, v)
	}
	b, err := s.repo.Create(ctx, models.Booking{
		SpaceID: space.ID, RoomID: room.ID, SpaceTitle: room.Title, RenterID: renterID, StartTime: o.Start, EndTime: o.End,
		DurationHours: v.hours, Currency: space.Currency, Timezone: space.Timezone, Policy: space.Policy, IdempotencyKey: o.Key,
	}, v.price, room.Buffer())
	if errors.Is(err, repository.ErrRepeated) {
		o.Method = v.price.Method
		return s.repeated(ctx, b, room.ID, o)
	}
	if err != nil {
		return Created{}, err
	}
	if v.price.Method == models.MethodBalance {
		return s.payWithBalance(ctx, b, space.OwnerID)
	}
	charge, err := s.pay.CreateCharge(ctx, payment.Charge{
		BookingID: b.ID, Description: fmt.Sprintf("%s, %d jam", b.SpaceTitle, b.DurationHours), Amount: b.TotalPrice, Currency: b.Currency,
		ReturnURL: s.cfg.PublicAppURL + "/my-bookings", ExpiresIn: s.cfg.HoldDuration, Method: v.price.Method,
	})
	if err == nil {
		err = s.repo.SetPayment(ctx, b.ID, charge.Ref, charge.URL)
	}
	if err != nil {
		// Tanpa tagihan booking tidak bisa dibayar, jadi slotnya langsung dilepas.
		if cErr := s.repo.Cancel(context.WithoutCancel(ctx), b.ID); cErr != nil {
			slog.Error("gagal melepas slot", "booking_id", b.ID, "err", cErr)
		}
		return Created{}, err
	}
	b.PaymentRefID = &charge.Ref
	s.publish(events.BookingCreated, struct {
		models.Booking
		OwnerID string `json:"owner_id"`
	}{b, space.OwnerID})
	return Created{b, charge.URL, b.CreatedAt.Add(s.cfg.HoldDuration)}, nil
}

// repeated menjawab permintaan yang dikirim ulang dengan booking pertamanya, misalnya karena koneksi putus sebelum jawabannya sampai.
func (s *Bookings) repeated(ctx context.Context, b models.Booking, roomID string, o Order) (Created, error) {
	voucher := ""
	if b.VoucherCode != nil {
		voucher = *b.VoucherCode
	}
	if !strings.EqualFold(b.RoomID, roomID) || !b.StartTime.Equal(o.Start) || !b.EndTime.Equal(o.End) || voucher != models.CleanCode(o.VoucherCode) || b.PaymentMethod != "" && b.PaymentMethod != o.Method {
		return Created{}, ErrKeyReused
	}
	until := s.payableUntil(b, time.Now())
	// Booking saldo langsung lunas, jadi permintaan yang dikirim ulang dijawab dengan hasil yang sama.
	if until == nil && b.PaymentMethod == models.MethodBalance && b.Status == models.StatusConfirmed {
		until = &b.CreatedAt
	}
	if until == nil {
		return Created{}, ErrPaymentClosed
	}
	url, err := s.repo.PaymentURL(ctx, b.ID)
	if err == nil && url == "" {
		err = ErrStillCreating
	}
	return Created{b, url, *until}, err
}

// Payment adalah alamat pembayaran booking yang belum dibayar.
type Payment struct {
	PaymentURL string    `json:"payment_url"`
	ExpiresAt  time.Time `json:"expires_at"`
}

// ResumePayment mengembalikan alamat pembayaran yang sama, bukan tagihan baru, supaya satu booking tidak bisa terbayar dua kali.
func (s *Bookings) ResumePayment(ctx context.Context, renterID, id string) (Payment, error) {
	b, err := s.renterBooking(ctx, renterID, id)
	if err != nil {
		return Payment{}, err
	}
	until := s.payableUntil(b, time.Now())
	if until == nil {
		return Payment{}, ErrPaymentClosed
	}
	url, err := s.repo.PaymentURL(ctx, id)
	if err == nil && url == "" {
		err = ErrPaymentClosed
	}
	return Payment{url, *until}, err
}

// payableUntil adalah batas waktu bayar, atau nil kalau booking tidak bisa dibayar lagi.
func (s *Bookings) payableUntil(b models.Booking, now time.Time) *time.Time {
	until := b.CreatedAt.Add(s.cfg.HoldDuration)
	if b.Status != models.StatusPending || !until.After(now) {
		return nil
	}
	return &until
}

// ParseWebhook memeriksa webhook dengan aturan penyedia yang dipakai.
func (s *Bookings) ParseWebhook(h http.Header, body []byte) (payment.Event, error) { return s.pay.ParseWebhook(h, body) }

// ApplyPayment menerapkan hasil pembayaran. Uang yang masuk setelah slotnya dilepas dikembalikan ke saldo customer.
func (s *Bookings) ApplyPayment(ctx context.Context, e payment.Event) error {
	status, ok := map[string]string{payment.Paid: models.StatusConfirmed, payment.Failed: models.StatusCancelled}[e.Status]
	if !ok {
		return RuleError{"Status pembayaran tidak dikenal"}
	}
	b, changed, err := s.repo.ApplyPayment(ctx, e.BookingID, e.PaymentRef, e.Amount, e.Currency, status)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) { // Bukan booking: mungkin tagihan tambahan.
			return s.applyCharge(ctx, e, status == models.StatusConfirmed)
		}
		if errors.Is(err, repository.ErrState) && status == models.StatusConfirmed && s.pay.ChargesMoney() {
			return s.refundLate(ctx, b)
		}
		slog.Warn("webhook pembayaran ditolak", "ref", e.PaymentRef, "payment_status", e.Status, "err", err)
		return err
	}
	// changed false berarti webhook yang sama datang lagi; event-nya sudah pernah dikirim.
	if changed && status == models.StatusConfirmed {
		s.publish(events.PaymentSucceeded, b)
		go s.sendReceipt(b, "Booking kamu sudah dikonfirmasi",
			fmt.Sprintf("Pembayaran untuk %s (%d jam) sudah kami terima dan jadwalmu sudah dikunci. Kwitansinya terlampir.", b.SpaceTitle, b.DurationHours))
	}
	return nil
}

// refundLate gagal kalau auth-service tidak menjawab; payment gateway akan mengirim webhook-nya lagi.
func (s *Bookings) refundLate(ctx context.Context, b models.Booking) error {
	first, err := s.pay.Refund(ctx, models.Refund{UserID: b.RenterID, BookingID: b.ID, Amount: b.TotalPrice, Currency: b.Currency, SpaceTitle: b.SpaceTitle, Method: b.PaymentMethod})
	if err != nil {
		return err
	}
	if first {
		slog.Warn("pembayaran masuk setelah slot dilepas, dikembalikan ke saldo customer", "booking_id", b.ID)
		s.publish(events.RefundCredited, events.Refund{UserID: b.RenterID, BookingID: b.ID, SpaceTitle: b.SpaceTitle, Amount: b.TotalPrice, Currency: b.Currency, Method: b.PaymentMethod})
	}
	return nil
}

func (s *Bookings) Mine(ctx context.Context, renterID string) ([]models.MyBooking, error) {
	list, err := s.repo.ByRenter(ctx, renterID)
	if err != nil {
		return nil, err
	}
	return s.mine(ctx, renterID, list)
}

// MineByID mengembalikan satu booking milik renterID. Booking orang lain dijawab ErrNotFound, sama seperti ID yang tidak ada.
func (s *Bookings) MineByID(ctx context.Context, renterID, id string) (models.MyBooking, error) {
	b, err := s.repo.ByID(ctx, id)
	if err != nil {
		return models.MyBooking{}, err
	}
	if b.RenterID != renterID {
		return models.MyBooking{}, repository.ErrNotFound
	}
	list, err := s.mine(ctx, renterID, []models.Booking{b})
	if err != nil {
		return models.MyBooking{}, err
	}
	return list[0], nil
}

// mine melengkapi booking milik renterID dengan data space, pembatalan, ulasan, dan kontak host.
func (s *Bookings) mine(ctx context.Context, renterID string, list []models.Booking) ([]models.MyBooking, error) {
	var ids, spaces []string
	for _, b := range list {
		ids, spaces = append(ids, b.ID), append(spaces, b.SpaceID)
	}
	cancellations, err := s.repo.LatestCancellations(ctx, ids)
	if err != nil {
		return nil, err
	}
	info, err := s.spacesByID(ctx, spaces)
	if err != nil { // Daftar booking tetap berguna tanpa link ke space.
		slog.Warn("data space tidak bisa dimuat", "err", err)
	}
	reviewed, err := s.reviewedBookings(ctx, renterID, list)
	if err != nil { // Tombol ulasan disembunyikan dulu daripada menawarkan ulasan kedua.
		slog.Warn("data ulasan tidak bisa dimuat", "err", err)
	}
	contacts := s.hostContacts(ctx, list, info)
	notes := s.accessNotes(ctx, list)
	billings, err := s.repo.Billings(ctx, ids)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	out := make([]models.MyBooking, len(list))
	for i, b := range list {
		sp := info[b.SpaceID]
		out[i] = models.MyBooking{Booking: b, SpaceAvailable: sp.IsAvailable, SpaceServing: sp.IsServing, SpaceAddress: sp.Address, Cancellation: cancellations[b.ID], HostContact: contacts[b.ID], AccessNote: notes[b.ID], Billing: billings[b.ID], CanBill: b.CanBill(now), CanOrder: b.CanOrder(now)}
		out[i].CanReview = b.Status == models.StatusCompleted && reviewed != nil && !reviewed[b.ID]
		s.addActions(&out[i], now)
		out[i].PayableUntil = s.payableUntil(b, now)
		if sp.IsActive {
			out[i].SpaceSlug = sp.Slug
		}
	}
	return out, nil
}

// Availability adalah jawaban GET /spaces/:id/availability. Jam buka kosong berarti tutup.
type Availability struct {
	SpaceID       string              `json:"space_id"`
	RoomID        string              `json:"room_id"`
	Date          string              `json:"date"`
	Timezone      string              `json:"timezone"`
	IsClosed      bool                `json:"is_closed"`
	OpenTime      string              `json:"open_time,omitempty"`
	CloseTime     string              `json:"close_time,omitempty"`
	DurationHours int                 `json:"duration_hours"`
	TotalPrice    int64               `json:"total_price"` // harga sewa, sebelum biaya admin dan pajak
	Currency      string              `json:"currency"`
	Slots         []models.SlotOption `json:"slots"`
}

// Availability menyusun slot satu room. roomID boleh kosong kalau space-nya punya satu room, dan hours 0 berarti durasi minimalnya.
// except adalah booking yang akan dipindah, jadi jamnya sendiri dihitung kosong. Hanya berlaku untuk penyewa booking itu di space
// ini; untuk orang lain diabaikan, supaya jam booking orang tidak bisa ditebak dan space yang dijeda tetap tertutup.
func (s *Bookings) Availability(ctx context.Context, spaceID, roomID, date string, hours int, except, renterID string) (Availability, error) {
	if except != "" {
		b, err := s.renterBooking(ctx, renterID, except)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			except = ""
		case err != nil:
			return Availability{}, err
		case b.SpaceID != spaceID:
			except = ""
		}
	}
	space, err := s.fetchSpaceFor(ctx, spaceID, except != "")
	if err != nil {
		return Availability{}, err
	}
	room, err := space.ForRoom(roomID)
	if err != nil {
		return Availability{}, err
	}
	if hours == 0 {
		hours = room.MinDurationHours
	}
	if err := room.CheckDuration(hours); err != nil {
		return Availability{}, RuleError{err.Error()}
	}
	slots, err := s.slots(ctx, []models.SpaceRules{room}, date, hours, except)
	if err != nil {
		return Availability{}, err
	}
	out := Availability{
		SpaceID: space.ID, RoomID: room.ID, Date: date, Timezone: space.Timezone, IsClosed: true, DurationHours: hours,
		TotalPrice: models.Subtotal(hours, room.PricePerHour), Currency: space.Currency, Slots: slots[room.ID],
	}
	day, _ := time.Parse(time.DateOnly, date) // Sudah divalidasi di s.slots.
	if h := space.HoursOn(day); h != nil {
		out.IsClosed, out.OpenTime, out.CloseTime = false, h.OpenTime, h.CloseTime
	}
	return out, nil
}

// AvailableSpaces mengembalikan ID yang masih punya minimal satu slot kosong pada date. space-service mengirim satu entri per room, dengan ID room.
func (s *Bookings) AvailableSpaces(ctx context.Context, spaces []models.SpaceRules, date string, hours int) ([]string, error) {
	slots, err := s.slots(ctx, spaces, date, hours, "")
	if err != nil {
		return nil, err
	}
	ids := []string{}
	for _, sp := range spaces {
		if slices.ContainsFunc(slots[sp.ID], func(o models.SlotOption) bool { return o.Available }) {
			ids = append(ids, sp.ID)
		}
	}
	return ids, nil
}

func (s *Bookings) slots(ctx context.Context, spaces []models.SpaceRules, date string, hours int, except string) (map[string][]models.SlotOption, error) {
	day, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return nil, RuleError{"date harus berformat YYYY-MM-DD"}
	}
	ids := make([]string, len(spaces))
	for i, sp := range spaces {
		ids[i] = sp.ID
	}
	// Rentang dilebihkan supaya mencakup semua zona waktu dan slot yang melewati tengah malam.
	busy, err := s.repo.Busy(ctx, ids, day.AddDate(0, 0, -1), day.Add(48*time.Hour+models.MaxDurationHours*time.Hour), except)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	out := make(map[string][]models.SlotOption, len(spaces))
	for _, sp := range spaces {
		loc, err := sp.Location()
		if err != nil {
			return nil, err
		}
		h := hours
		if h == 0 {
			h = sp.MinDurationHours
		}
		local := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, loc)
		out[sp.ID] = sp.Slots(local, h, busy[sp.ID], now)
	}
	return out, nil
}

// Methods dipakai UI supaya tidak mengirim metode yang ditolak gateway.
func (s *Bookings) Methods() []string { return s.methods() }

// methods: metode yang dipilih sebelum membayar. Gateway sungguhan menampilkan pilihannya sendiri, dan biaya kartu serta refund ke
// kartu belum disambungkan ke sana. Saldo tidak lewat gateway, jadi tetap ditawarkan.
func (s *Bookings) methods() []string {
	if s.pay.ChargesMoney() {
		return []string{"", models.MethodBalance} // "" berarti metodenya dipilih di halaman gateway
	}
	return []string{models.MethodQRIS, models.MethodVA, models.MethodCard, models.MethodBalance}
}

func (s *Bookings) method(chosen string) (string, error) {
	list := s.methods()
	switch {
	case chosen == "" && len(list) > 0:
		return list[0], nil
	case chosen != "" && !slices.Contains(list, chosen):
		return "", RuleError{"Metode pembayaran tidak tersedia"}
	}
	return chosen, nil
}

// payWithBalance memotong saldo lalu langsung mengonfirmasi. Kalau salah satu langkahnya gagal, slotnya dilepas dan saldo yang
// sempat terpotong dikembalikan oleh ReverseBalances, termasuk kalau service mati di tengah jalan.
func (s *Bookings) payWithBalance(ctx context.Context, b models.Booking, ownerID string) (Created, error) {
	ref, url := "BAL-"+b.ID, s.cfg.PublicAppURL+"/my-bookings"
	err := s.repo.SetPayment(ctx, b.ID, ref, url)
	if err == nil {
		err = s.balance.Debit(ctx, b.RenterID, b.ID, b.Currency, b.SpaceTitle, b.TotalPrice)
	}
	if err == nil {
		err = s.ApplyPayment(ctx, payment.Event{PaymentRef: ref, BookingID: b.ID, Amount: b.TotalPrice, Currency: b.Currency, Status: payment.Paid})
	}
	if err != nil {
		ctx = context.WithoutCancel(ctx)
		if cErr := s.repo.Cancel(ctx, b.ID); cErr != nil {
			slog.Error("gagal melepas slot", "booking_id", b.ID, "err", cErr)
		}
		s.ReverseBalances(ctx)
		return Created{}, err
	}
	b.PaymentRefID, b.Status = &ref, models.StatusConfirmed
	s.publish(events.BookingCreated, struct {
		models.Booking
		OwnerID string `json:"owner_id"`
	}{b, ownerID})
	return Created{b, url, b.CreatedAt.Add(s.cfg.HoldDuration)}, nil
}

// ReverseBalances memastikan booking saldo yang batal tidak menahan uang customer. Yang gagal dicoba lagi pada putaran berikutnya.
func (s *Bookings) ReverseBalances(ctx context.Context) {
	ids, err := s.repo.VoidedCandidates(ctx)
	if err != nil {
		slog.Error("gagal mencari pembayaran saldo yang batal", "err", err)
		return
	}
	for _, id := range ids {
		if err = s.balance.Reverse(ctx, id); err == nil {
			err = s.repo.MarkBalanceVoided(ctx, id)
		}
		if err != nil {
			slog.Error("saldo booking yang batal belum dipastikan", "booking_id", id, "err", err)
		}
	}
}

// randomName membuat nama file yang tidak bisa ditebak.
func randomName() string { return strings.ToLower(rand.Text()) }

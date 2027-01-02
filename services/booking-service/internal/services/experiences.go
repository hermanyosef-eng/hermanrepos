package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"lockinspace/booking-service/internal/config"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/payment"
	"lockinspace/booking-service/internal/repository"
)

// ExperienceStore menyimpan experience, jadwal, dan pesanannya. Implementasinya repository.Bookings.
type ExperienceStore interface {
	ExperienceList(ctx context.Context, f models.ExperienceFilter) (models.ExperienceList, error)
	Experiences(ctx context.Context, hostID string) ([]models.Experience, error)
	Experience(ctx context.Context, id, slug string) (models.Experience, error)
	SaveExperience(ctx context.Context, e models.Experience) (string, error)
	SetExperienceStatus(ctx context.Context, id string, from []string, to, note, adminID string) (string, string, error)
	DetachExperienceCommunity(ctx context.Context, id string) error
	AddSlots(ctx context.Context, experienceID, mode, start, end string, capacity int, dates []string) (int, error)
	Slots(ctx context.Context, experienceID, month string, open bool) ([]models.ExperienceSlot, error)
	CancelSlot(ctx context.Context, slotID, hostID string) (string, string, []string, error)
	ExperienceSale(ctx context.Context, slotID string) (models.ExperienceSale, error)
	AddExperienceBooking(ctx context.Context, slotID, userID string, guests int, method, key string, price func(models.ExperienceSale) (models.ExperiencePrice, error)) (models.ExperienceBooking, error)
	ExperienceBooking(ctx context.Context, id string) (models.ExperienceBooking, error)
	MyExperiences(ctx context.Context, userID string) ([]models.ExperienceBooking, error)
	SetExperiencePayment(ctx context.Context, id, ref, url string) error
	CancelExperienceBooking(ctx context.Context, id string) error
	SweepExperiences(ctx context.Context) error
	ApplyExperiencePayment(ctx context.Context, id, ref string, amount int64, currency string, paid bool) (models.ExperienceBooking, bool, error)
	UncreditedExperiences(ctx context.Context) ([]models.ExperienceBooking, error)
	MarkExperienceCredited(ctx context.Context, id string) error
}

// ErrOwnExperience: host tidak membooking experience-nya sendiri.
var ErrOwnExperience = errors.New("experience milik sendiri")

// Experiences memakai jalur pembayaran, saldo, dan notifikasi yang sama dengan booking.
type Experiences struct {
	b     *Bookings
	store ExperienceStore
}

// NewExperiences juga mendaftarkan dirinya ke Bookings, supaya webhook pembayaran dan penyapu berkala menjangkaunya.
func NewExperiences(b *Bookings, store ExperienceStore) *Experiences {
	s := &Experiences{b, store}
	b.experiences = s
	return s
}

// ExperienceActor adalah host (space owner) atau admin yang sedang mengelola.
type ExperienceActor struct {
	UserID string
	Admin  bool
}

func (a ExperienceActor) host() string {
	if a.Admin {
		return ""
	}
	return a.UserID
}

func (s *Experiences) CommunityListings(ctx context.Context, communityID, userID string) ([]models.CommunityListing, error) {
	return s.b.CommunityListings(ctx, communityID, userID)
}

func (s *Experiences) Directory(ctx context.Context, f models.ExperienceFilter) (models.ExperienceList, error) {
	f.Query = strings.TrimSpace(f.Query)
	if utf8.RuneCountInString(f.Query) > 80 {
		f.Query = string([]rune(f.Query)[:80])
	}
	if f.Mode != models.ModeOpen && f.Mode != models.ModePrivate {
		f.Mode = ""
	}
	return s.store.ExperienceList(ctx, f)
}

// Detail publik: nama host, titik kumpul, dan komunitas yang masih tayang.
func (s *Experiences) Detail(ctx context.Context, slug string) (models.Experience, error) {
	e, err := s.store.Experience(ctx, "", slug)
	if err != nil {
		return e, err
	}
	users, err := s.b.users(ctx, e.HostID)
	if err != nil {
		slog.Warn("nama host belum bisa dimuat", "err", err)
	}
	e.HostName = users[e.HostID].PublicName
	if e.MeetingSpaceSlug != "" {
		e.MeetingSpace = &models.ExperienceSpace{ID: e.MeetingSpaceID, Name: e.MeetingSpaceName, Slug: e.MeetingSpaceSlug}
	}
	if e.CommunityID != "" {
		if c, err := s.b.community(ctx, e.CommunityID, e.HostID); err == nil && c.Approved {
			e.Community = &c
		}
	}
	e.FeeLabel = s.b.cfg.ExperienceFeeLabel
	return e, nil
}

func (s *Experiences) MonthSlots(ctx context.Context, slug, month string) ([]models.ExperienceSlot, error) {
	if _, err := time.Parse("2006-01", month); err != nil {
		return nil, RuleError{"Bulan tidak valid"}
	}
	e, err := s.store.Experience(ctx, "", slug)
	if err != nil {
		return nil, err
	}
	return s.store.Slots(ctx, e.ID, month, true)
}

// Quote menghitung harga tanpa mengambil kursi.
func (s *Experiences) Quote(ctx context.Context, slotID string, guests int) (models.ExperiencePrice, []string, error) {
	sale, err := s.store.ExperienceSale(ctx, slotID)
	if err != nil {
		return models.ExperiencePrice{}, nil, err
	}
	if !sale.Open {
		return models.ExperiencePrice{}, nil, repository.ErrSlotFull
	}
	if guests < 1 || guests > sale.Capacity {
		return models.ExperiencePrice{}, nil, RuleError{"Jumlah tamu tidak valid"}
	}
	price, err := s.price(ctx, guests)(sale)
	methods := slices.DeleteFunc(s.b.methods(), func(m string) bool { return m == models.MethodCard })
	return price, methods, err
}

func (s *Experiences) price(ctx context.Context, guests int) func(models.ExperienceSale) (models.ExperiencePrice, error) {
	return func(sale models.ExperienceSale) (models.ExperiencePrice, error) {
		country, ok := config.CountryByCurrency(sale.Currency)
		if !ok {
			return models.ExperiencePrice{}, RuleError{"Mata uang tidak didukung"}
		}
		tax, err := s.b.taxRate(ctx, country)
		if err != nil {
			return models.ExperiencePrice{}, err
		}
		return models.PriceExperience(sale.Unit, sale.Mode, guests, country.CustomerAdminFee, tax, sale.CommissionPct, sale.HostRole, sale.Currency), nil
	}
}

// Book mengambil kursi lalu membuat tagihan. Kalau tagihannya gagal, kursinya dilepas lagi.
func (s *Experiences) Book(ctx context.Context, userID, slotID string, guests int, method, key string) (models.ExperienceBooking, error) {
	var none models.ExperienceBooking
	sale, err := s.store.ExperienceSale(ctx, slotID)
	if err != nil {
		return none, err
	}
	if sale.HostID == userID {
		return none, ErrOwnExperience
	}
	if guests < 1 || guests > sale.Capacity {
		return none, RuleError{"Jumlah tamu tidak valid"}
	}
	if method == models.MethodCard {
		return none, RuleError{"Metode pembayaran tidak tersedia"}
	}
	if method, err = s.b.method(method); err != nil {
		return none, err
	}
	// Tarif pajak dibaca sebelum transaksi, supaya baris slot tidak dikunci selama kueri lain.
	price := s.price(ctx, guests)
	quoted, err := price(sale)
	if err != nil {
		return none, err
	}
	o, err := s.store.AddExperienceBooking(ctx, slotID, userID, guests, method, key, func(locked models.ExperienceSale) (models.ExperiencePrice, error) {
		return models.PriceExperience(locked.Unit, locked.Mode, guests, quoted.Fee, quoted.TaxRate, locked.CommissionPct, locked.HostRole, locked.Currency), nil
	})
	if errors.Is(err, repository.ErrRepeated) {
		return o, nil
	}
	if err != nil {
		return none, err
	}
	label := fmt.Sprintf("%s, %s %s", o.Title, o.Date, o.Start)
	if o.Method == models.MethodBalance {
		ref := "BAL-" + o.ID
		err = s.store.SetExperiencePayment(ctx, o.ID, ref, "")
		if err == nil {
			err = s.b.balance.Debit(ctx, userID, o.ID, o.Currency, label, o.Total)
		}
		if err == nil {
			err = s.b.ApplyPayment(ctx, payment.Event{PaymentRef: ref, BookingID: o.ID, Amount: o.Total, Currency: o.Currency, Status: payment.Paid})
		}
	} else {
		var charge payment.Checkout
		charge, err = s.b.pay.CreateCharge(ctx, payment.Charge{
			BookingID: o.ID, Description: label, Amount: o.Total, Currency: o.Currency,
			ReturnURL: s.b.cfg.PublicAppURL + "/my-bookings", ExpiresIn: s.b.cfg.HoldDuration, Method: o.Method,
		})
		if err == nil {
			err = s.store.SetExperiencePayment(ctx, o.ID, charge.Ref, charge.URL)
		}
	}
	if err == nil {
		return s.store.ExperienceBooking(ctx, o.ID)
	}
	ctx = context.WithoutCancel(ctx)
	if cErr := s.store.CancelExperienceBooking(ctx, o.ID); cErr != nil {
		slog.Error("pesanan experience gagal dibatalkan", "booking_id", o.ID, "err", cErr)
	}
	s.b.ReverseBalances(ctx)
	return none, err
}

func (s *Experiences) Mine(ctx context.Context, userID string) ([]models.ExperienceBooking, error) {
	return s.store.MyExperiences(ctx, userID)
}

// apply menerima hasil pembayaran.
func (s *Experiences) apply(ctx context.Context, e payment.Event, paid bool) error {
	o, changed, err := s.store.ApplyExperiencePayment(ctx, e.BookingID, e.PaymentRef, e.Amount, e.Currency, paid)
	if err != nil || !changed {
		return err
	}
	switch {
	case o.Status == models.ExperiencePaid:
		s.b.notify(o.UserID, "Booking experience kamu siap", fmt.Sprintf("%q, %s pukul %s untuk %d orang.\n\nTitik kumpul: %s\n\n%s/my-bookings",
			o.Title, o.Date, o.Start, o.Guests, o.MeetingText, s.b.cfg.PublicAppURL))
	case o.Refunded:
		s.credit(context.WithoutCancel(ctx))
	}
	return nil
}

// credit mengembalikan uang pesanan batal yang sudah dibayar ke saldo pembelinya.
func (s *Experiences) credit(ctx context.Context) {
	list, err := s.store.UncreditedExperiences(ctx)
	if err != nil {
		slog.Error("refund experience tidak bisa dibaca", "err", err)
		return
	}
	for _, o := range list {
		_, err := s.b.pay.Refund(ctx, models.Refund{UserID: o.UserID, BookingID: o.ID, Amount: o.Total, Currency: o.Currency, SpaceTitle: o.Title, Method: o.Method})
		if err == nil {
			err = s.store.MarkExperienceCredited(ctx, o.ID)
		}
		if err != nil {
			slog.Error("refund experience belum masuk ke saldo, akan dicoba lagi", "booking_id", o.ID, "err", err)
		}
	}
}

func (s *Experiences) sweep(ctx context.Context) {
	if err := s.store.SweepExperiences(ctx); err != nil {
		slog.Error("pesanan experience kedaluwarsa belum dilepas", "err", err)
	}
	s.credit(ctx)
}

// ---- pengelolaan oleh host dan admin ----

func (s *Experiences) List(ctx context.Context, a ExperienceActor) ([]models.Experience, error) {
	return s.store.Experiences(ctx, a.host())
}

// owned menjawab ErrNotFound untuk experience milik orang lain.
func (s *Experiences) owned(ctx context.Context, a ExperienceActor, id string) (models.Experience, error) {
	e, err := s.store.Experience(ctx, id, "")
	if err == nil && !a.Admin && e.HostID != a.UserID {
		err = repository.ErrNotFound
	}
	return e, err
}

func (s *Experiences) Manage(ctx context.Context, a ExperienceActor, id string) (models.Experience, error) {
	e, err := s.owned(ctx, a, id)
	if err != nil {
		return e, err
	}
	e.Slots, err = s.store.Slots(ctx, e.ID, "", false)
	return e, err
}

// Save membuat (id kosong) atau mengubah experience. Kesalahan isian dikembalikan sebagai daftar.
func (s *Experiences) Save(ctx context.Context, a ExperienceActor, id string, in models.ExperienceInput) (models.Experience, []string, error) {
	var none models.Experience
	e := models.Experience{HostID: a.UserID, HostRole: models.RoleSpaceowner, CommissionPct: s.b.cfg.ExperienceCommissionPct}
	if a.Admin {
		e.HostRole, e.CommissionPct = "admin", 100
	}
	if id != "" {
		old, err := s.owned(ctx, a, id)
		if err != nil {
			return none, nil, err
		}
		if old.Status != models.ExperienceDraft && old.Status != models.ExperiencePaused {
			return none, nil, repository.ErrState
		}
		e.ID, e.HostID = old.ID, old.HostID
	}
	errs := in.Normalize()
	// Foto harus hasil upload di LockinSpace, bukan URL sembarang.
	for _, url := range append(slices.Clone(in.GalleryURLs), in.CoverImageURL) {
		name, ours := strings.CutPrefix(url, s.b.cfg.PublicAPIURL+"/media/")
		if url != "" && (s.b.cfg.PublicAPIURL == "" || !ours || name == "" || strings.ContainsAny(name, "/\\?#")) {
			errs = append(errs, "Foto experience harus hasil upload")
			break
		}
	}
	e.Title, e.Summary, e.Description, e.City, e.Category = in.Title, in.Summary, in.Description, in.City, in.Category
	e.DurationMinutes, e.MeetingPointText, e.MaxGroupSize, e.Itinerary = in.DurationMinutes, in.MeetingPointText, in.MaxGroupSize, in.Itinerary
	e.IncludedItems, e.ExcludedItems, e.CoverImageURL, e.GalleryURLs = in.IncludedItems, in.ExcludedItems, in.CoverImageURL, in.GalleryURLs
	e.OpenPricePerPerson, e.PrivatePricePerGroup = in.OpenPricePerPerson, in.PrivatePricePerGroup
	e.Currency, e.Timezone = "IDR", "Asia/Jakarta"
	e.Latitude, e.Longitude = in.Latitude, in.Longitude
	e.Transport, e.ActivityLevel = in.Transport, in.ActivityLevel
	if !models.ValidPoint(in.Latitude, in.Longitude) {
		errs = append(errs, "Koordinat titik kumpul tidak valid")
	}
	if in.MeetingSpaceID != "" {
		var space models.SpaceRules
		var err error
		// Space owner hanya memakai space miliknya sendiri sebagai titik kumpul.
		if a.Admin {
			space, err = s.b.fetchSpace(ctx, in.MeetingSpaceID)
		} else {
			space, err = s.b.ownSpace(ctx, a.UserID, in.MeetingSpaceID)
		}
		if err != nil {
			return none, nil, err
		}
		e.MeetingSpaceID, e.MeetingSpaceName, e.MeetingSpaceSlug = space.ID, space.Title, space.Slug
		e.Currency, e.Timezone = space.Currency, space.Timezone
	}
	if in.CommunityID != "" {
		c, err := s.b.community(ctx, in.CommunityID, e.HostID)
		if err != nil || !c.Approved || !c.Leader {
			errs = append(errs, "Pilih komunitas tayang yang kamu pimpin")
		}
		e.CommunityID = in.CommunityID
	}
	if len(errs) > 0 {
		return none, errs, nil
	}
	e.Slug = models.EventSlug(e.Title, randomName()[:8])
	saved, err := s.store.SaveExperience(ctx, e)
	if err != nil {
		return none, nil, err
	}
	out, err := s.Manage(ctx, a, saved)
	return out, nil, err
}

// Submit mengajukan draf ke admin.
func (s *Experiences) Submit(ctx context.Context, a ExperienceActor, id string) error {
	e, err := s.owned(ctx, a, id)
	if err != nil {
		return err
	}
	if e.CoverImageURL == "" {
		return RuleError{"Unggah foto sampul sebelum diajukan"}
	}
	_, _, err = s.store.SetExperienceStatus(ctx, id, []string{models.ExperienceDraft}, models.ExperiencePending, "", "")
	return err
}

// SetPaused menjeda experience yang tayang atau menayangkannya lagi. Pesanan yang sudah ada tetap berlaku.
func (s *Experiences) SetPaused(ctx context.Context, a ExperienceActor, id string, paused bool) error {
	if _, err := s.owned(ctx, a, id); err != nil {
		return err
	}
	from, to := models.ExperiencePaused, models.ExperiencePublished
	if paused {
		from, to = to, from
	}
	_, _, err := s.store.SetExperienceStatus(ctx, id, []string{from}, to, "", "")
	return err
}

func (s *Experiences) Approve(ctx context.Context, adminID, id string) error {
	e, err := s.store.Experience(ctx, id, "")
	if err != nil {
		return err
	}
	if e.HostRole == models.RoleSpaceowner { // experience buatan admin tidak memakai verifikasi pribadi
		if err := s.b.requireVerifiedHost(ctx, e.HostID); err != nil {
			return err
		}
	}
	if e.CommunityID != "" {
		leads, err := s.b.stillLeads(ctx, e.CommunityID, e.HostID)
		if err != nil {
			return err
		}
		if !leads {
			if err := s.store.DetachExperienceCommunity(ctx, id); err != nil {
				return err
			}
		}
	}
	host, title, err := s.store.SetExperienceStatus(ctx, id, []string{models.ExperiencePending}, models.ExperiencePublished, "", adminID)
	if err == nil {
		s.b.notify(host, "Experience kamu sudah tayang", fmt.Sprintf("%q disetujui. Tambahkan jadwalnya supaya bisa dibooking.", title))
	}
	return err
}

// Reject juga dipakai untuk menurunkan experience yang sudah tayang; keduanya kembali jadi draf dengan catatan.
func (s *Experiences) Reject(ctx context.Context, adminID, id, reason string) error {
	reason = strings.TrimSpace(reason)
	if n := utf8.RuneCountInString(reason); n < 3 || n > 500 {
		return RuleError{"Alasan 3 sampai 500 karakter"}
	}
	host, title, err := s.store.SetExperienceStatus(ctx, id, []string{models.ExperiencePending, models.ExperiencePublished, models.ExperiencePaused}, models.ExperienceDraft, reason, adminID)
	if err == nil {
		s.b.notify(host, "Experience kamu perlu diperbaiki", fmt.Sprintf("%q: %s", title, reason))
	}
	return err
}

func (s *Experiences) AddSlots(ctx context.Context, a ExperienceActor, id string, batch models.SlotBatch) (int, []string, error) {
	e, err := s.owned(ctx, a, id)
	if err != nil {
		return 0, nil, err
	}
	dates, end, capacity, errs := batch.Build(e, time.Now())
	if len(errs) > 0 {
		return 0, errs, nil
	}
	n, err := s.store.AddSlots(ctx, e.ID, batch.Mode, batch.Start, end, capacity, dates)
	return n, nil, err
}

// CancelSlot: semua pesanan lunas di jadwal itu kembali penuh ke saldo pembelinya.
func (s *Experiences) CancelSlot(ctx context.Context, a ExperienceActor, slotID string) error {
	title, date, buyers, err := s.store.CancelSlot(ctx, slotID, a.host())
	if err != nil {
		return err
	}
	slices.Sort(buyers)
	for _, buyer := range slices.Compact(buyers) {
		s.b.notify(buyer, "Jadwal experience dibatalkan", fmt.Sprintf("Host membatalkan %q tanggal %s.\n\nUang yang sudah kamu bayar dikembalikan penuh ke saldo LockinSpace.", title, date))
	}
	s.credit(context.WithoutCancel(ctx))
	return nil
}

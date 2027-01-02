package models

import (
	"cmp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	ExperienceDraft     = "DRAFT"
	ExperiencePending   = "PENDING_APPROVAL"
	ExperiencePublished = "PUBLISHED"
	ExperiencePaused    = "PAUSED"

	ModeOpen    = "OPEN"
	ModePrivate = "PRIVATE"

	SlotAvailable = "AVAILABLE"

	ExperienceAwaiting  = "PENDING_PAYMENT"
	ExperiencePaid      = "PAID"
	ExperienceCancelled = "CANCELLED"

	// MaxSlotsPerBatch membatasi satu kali pembuatan jadwal berulang.
	MaxSlotsPerBatch = 120
)

var ExperienceCategories = []string{"walking-tour", "photo-walk", "culinary", "craft", "culture", "other"}

type ItineraryStep struct {
	TimeLabel   string `json:"time_label"`
	Title       string `json:"title"`
	Description string `json:"description"`
	StayMinutes int    `json:"stay_minutes"` // 0 berarti tidak disebutkan
}

var (
	ExperienceTransports = []string{"walk", "public", "vehicle", "mixed"}
	ExperienceActivities = []string{"light", "moderate", "high"}
)

// ExperienceInput adalah isian host. Harga nil berarti mode itu tidak ditawarkan.
type ExperienceInput struct {
	Title                string          `json:"title"`
	Summary              string          `json:"summary"`
	Description          string          `json:"description"`
	City                 string          `json:"city"`
	Category             string          `json:"category"`
	DurationMinutes      int             `json:"duration_minutes"`
	MeetingPointText     string          `json:"meeting_point_text"`
	MeetingSpaceID       string          `json:"meeting_space_id"`
	Latitude             *float64        `json:"latitude"`
	Longitude            *float64        `json:"longitude"`
	CommunityID          string          `json:"community_id"`
	IncludedItems        []string        `json:"included_items"`
	ExcludedItems        []string        `json:"excluded_items"`
	CoverImageURL        string          `json:"cover_image_url"`
	GalleryURLs          []string        `json:"gallery_urls"`
	OpenPricePerPerson   *int64          `json:"open_price_per_person"`
	PrivatePricePerGroup *int64          `json:"private_price_per_group"`
	MaxGroupSize         int             `json:"max_group_size"`
	Itinerary            []ItineraryStep `json:"itinerary"`
	Transport            string          `json:"transport"`      // kosong berarti jalan kaki
	ActivityLevel        string          `json:"activity_level"` // kosong berarti ringan
}

func trimItems(in []string) []string {
	out := []string{}
	for _, s := range in {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// Normalize merapikan isian dan mengembalikan semua yang perlu diperbaiki.
func (in *ExperienceInput) Normalize() []string {
	for _, s := range []*string{&in.Title, &in.Summary, &in.Description, &in.City, &in.MeetingPointText, &in.MeetingSpaceID, &in.CommunityID, &in.CoverImageURL} {
		*s = strings.TrimSpace(*s)
	}
	in.IncludedItems, in.ExcludedItems, in.GalleryURLs = trimItems(in.IncludedItems), trimItems(in.ExcludedItems), trimItems(in.GalleryURLs)
	var errs []string
	between := func(s string, min, max int) bool {
		n := utf8.RuneCountInString(s)
		return n >= min && n <= max
	}
	check := func(ok bool, msg string) {
		if !ok {
			errs = append(errs, msg)
		}
	}
	check(between(in.Title, 5, 120), "Judul experience 5 sampai 120 karakter")
	check(between(in.Summary, 10, 200), "Ringkasan 10 sampai 200 karakter")
	check(between(in.Description, 30, 4000), "Deskripsi experience 30 sampai 4000 karakter")
	check(between(in.City, 2, 80), "Kota experience wajib diisi")
	check(slices.Contains(ExperienceCategories, in.Category), "Kategori experience tidak dikenal")
	check(in.DurationMinutes >= 30 && in.DurationMinutes <= 720, "Durasi 30 menit sampai 12 jam")
	check(between(in.MeetingPointText, 5, 300), "Titik kumpul 5 sampai 300 karakter")
	long := func(s string) bool { return !between(s, 1, 120) }
	check(len(in.IncludedItems) <= 15 && len(in.ExcludedItems) <= 15 && !slices.ContainsFunc(in.IncludedItems, long) && !slices.ContainsFunc(in.ExcludedItems, long),
		"Daftar termasuk dan tidak termasuk paling banyak 15 butir, tiap butir 120 karakter")
	check(len(in.GalleryURLs) <= 8, "Galeri paling banyak 8 foto")
	price := func(p *int64) bool { return p == nil || *p > 0 && *p <= 100_000_000 }
	check(price(in.OpenPricePerPerson) && price(in.PrivatePricePerGroup) && (in.OpenPricePerPerson != nil || in.PrivatePricePerGroup != nil),
		"Isi harga sesi terbuka, tur privat, atau keduanya")
	check(in.MaxGroupSize >= 1 && in.MaxGroupSize <= 50, "Ukuran grup 1 sampai 50 orang")
	in.Transport, in.ActivityLevel = cmp.Or(in.Transport, ExperienceTransports[0]), cmp.Or(in.ActivityLevel, ExperienceActivities[0])
	check(slices.Contains(ExperienceTransports, in.Transport) && slices.Contains(ExperienceActivities, in.ActivityLevel), "Moda transportasi atau tingkat aktivitas tidak dikenal")
	steps := len(in.Itinerary) >= 2 && len(in.Itinerary) <= 20
	for i := range in.Itinerary {
		s := &in.Itinerary[i]
		s.TimeLabel, s.Title, s.Description = strings.TrimSpace(s.TimeLabel), strings.TrimSpace(s.Title), strings.TrimSpace(s.Description)
		steps = steps && between(s.TimeLabel, 1, 10) && between(s.Title, 2, 120) && utf8.RuneCountInString(s.Description) <= 600 && s.StayMinutes >= 0 && s.StayMinutes <= 600
	}
	check(steps, "Itinerary 2 sampai 20 langkah, tiap langkah punya jam dan judul")
	return errs
}

type ExperienceSpace struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// ExperienceCard dipakai di daftar publik.
type ExperienceCard struct {
	ID              string `json:"id"`
	Slug            string `json:"slug"`
	Title           string `json:"title"`
	Summary         string `json:"summary"`
	City            string `json:"city"`
	Category        string `json:"category"`
	DurationMinutes int    `json:"duration_minutes"`
	CoverImageURL   string `json:"cover_image_url"`
	OpenPrice       *int64 `json:"open_price_per_person"`
	PrivatePrice    *int64 `json:"private_price_per_group"`
	Currency        string `json:"currency"`
	// NextDate dan NextTime: jadwal terdekat yang masih bisa dibooking, kosong kalau belum ada.
	NextDate string `json:"next_date"`
	NextTime string `json:"next_time"`
}

type ExperienceList struct {
	Experiences []ExperienceCard `json:"experiences"`
	Cities      []string         `json:"cities"`
	TotalPages  int              `json:"total_pages"`
}

type ExperienceFilter struct {
	City, Category, Mode, Query string
	Page                        int
}

// Experience adalah data lengkap satu experience.
type Experience struct {
	ID                   string   `json:"id"`
	Slug                 string   `json:"slug"`
	Title                string   `json:"title"`
	Summary              string   `json:"summary"`
	Description          string   `json:"description"`
	City                 string   `json:"city"`
	Category             string   `json:"category"`
	DurationMinutes      int      `json:"duration_minutes"`
	MeetingPointText     string   `json:"meeting_point_text"`
	MeetingSpaceID       string   `json:"meeting_space_id"`
	MeetingSpaceName     string   `json:"-"`
	MeetingSpaceSlug     string   `json:"-"`
	HostID               string   `json:"-"`
	HostRole             string   `json:"-"`
	CommunityID          string   `json:"community_id"`
	IncludedItems        []string `json:"included_items"`
	ExcludedItems        []string `json:"excluded_items"`
	CoverImageURL        string   `json:"cover_image_url"`
	GalleryURLs          []string `json:"gallery_urls"`
	OpenPricePerPerson   *int64   `json:"open_price_per_person"`
	PrivatePricePerGroup *int64   `json:"private_price_per_group"`
	MaxGroupSize         int      `json:"max_group_size"`
	Currency             string   `json:"currency"`
	Timezone             string   `json:"timezone"`
	CommissionPct        int      `json:"-"`
	Transport            string   `json:"transport"`
	ActivityLevel        string   `json:"activity_level"`
	Status               string   `json:"status"`
	ReviewNote           string   `json:"review_note"`
	Latitude             *float64 `json:"latitude"`
	Longitude            *float64 `json:"longitude"`

	Itinerary    []ItineraryStep  `json:"itinerary" db:"-"`
	HostName     string           `json:"host_name" db:"-"`
	MeetingSpace *ExperienceSpace `json:"meeting_space" db:"-"`
	Community    *CommunityRef    `json:"community" db:"-"`
	// FeeLabel kosong berarti frontend memakai terjemahan bawaan "Platform Fee".
	FeeLabel string           `json:"fee_label" db:"-"`
	Slots    []ExperienceSlot `json:"slots,omitempty" db:"-"`
}

// CommunityRef adalah jawaban auth-service tentang satu komunitas.
type CommunityRef struct {
	// Leader: penanya adalah FOUNDER atau LEADER komunitas ini.
	Leader   bool   `json:"leader"`
	ID       string `json:"id"`
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	Approved bool   `json:"approved"`
	Member   bool   `json:"member"`
}

type ExperienceSlot struct {
	ID       string `json:"id"`
	Date     string `json:"slot_date"`
	Start    string `json:"start_time"`
	End      string `json:"end_time"`
	Mode     string `json:"booking_mode"`
	Capacity int    `json:"capacity"`
	Booked   int    `json:"booked_count"`
	Status   string `json:"status"`
}

// SlotBatch membuat jadwal: tanggal satuan, atau berulang antara From dan To pada hari yang dipilih (0 = Minggu).
type SlotBatch struct {
	Mode     string   `json:"booking_mode"`
	Start    string   `json:"start_time"`
	Capacity int      `json:"capacity"`
	Dates    []string `json:"dates"`
	From     string   `json:"from"`
	To       string   `json:"to"`
	Weekdays []int    `json:"weekdays"`
}

// Build menyusun tanggal dan jam selesai untuk sebuah experience.
func (b SlotBatch) Build(e Experience, now time.Time) (dates []string, end string, capacity int, errs []string) {
	loc, err := time.LoadLocation(e.Timezone)
	if err != nil {
		loc = time.UTC
	}
	switch {
	case b.Mode == ModeOpen && e.OpenPricePerPerson != nil:
		capacity = b.Capacity
		if capacity == 0 {
			capacity = e.MaxGroupSize
		}
	case b.Mode == ModePrivate && e.PrivatePricePerGroup != nil:
		capacity = e.MaxGroupSize
	default:
		errs = append(errs, "Mode jadwal belum punya harga")
	}
	if capacity < 0 || capacity > e.MaxGroupSize {
		errs = append(errs, "Kapasitas melebihi ukuran grup")
	}
	start, err := time.Parse("15:04", b.Start)
	if err != nil {
		return nil, "", 0, append(errs, "Jam mulai tidak valid")
	}
	finish := start.Add(time.Duration(e.DurationMinutes) * time.Minute)
	if finish.Day() != start.Day() {
		errs = append(errs, "Sesi harus selesai di hari yang sama")
	}
	add := func(day time.Time) {
		at := time.Date(day.Year(), day.Month(), day.Day(), start.Hour(), start.Minute(), 0, 0, loc)
		d := day.Format(time.DateOnly)
		if at.After(now) && at.Before(now.AddDate(1, 0, 0)) && !slices.Contains(dates, d) && len(dates) <= MaxSlotsPerBatch {
			dates = append(dates, d)
		}
	}
	for _, raw := range b.Dates[:min(len(b.Dates), MaxSlotsPerBatch+1)] {
		if day, err := time.Parse(time.DateOnly, raw); err == nil {
			add(day)
		}
	}
	if b.From != "" {
		from, errFrom := time.Parse(time.DateOnly, b.From)
		to, errTo := time.Parse(time.DateOnly, b.To)
		if errFrom != nil || errTo != nil || to.Before(from) || to.Sub(from) > 366*24*time.Hour || len(b.Weekdays) == 0 {
			errs = append(errs, "Rentang tanggal atau hari berulang tidak valid")
		} else {
			for day := from; !day.After(to); day = day.AddDate(0, 0, 1) {
				if slices.Contains(b.Weekdays, int(day.Weekday())) {
					add(day)
				}
			}
		}
	}
	if len(dates) == 0 || len(dates) > MaxSlotsPerBatch {
		errs = append(errs, "Pilih 1 sampai 120 tanggal mendatang, paling jauh setahun")
	}
	return dates, finish.Format("15:04"), capacity, errs
}

// ExperiencePrice adalah rincian harga satu booking. Dihitung di server; client hanya menampilkannya.
type ExperiencePrice struct {
	Base     int64  `json:"base_amount"`
	Addons   int64  `json:"addons_amount"`
	Fee      int64  `json:"platform_fee"`
	Tax      int64  `json:"tax_amount"`
	TaxRate  Rate   `json:"tax_rate"`
	Total    int64  `json:"total_amount"`
	OwnerNet int64  `json:"-"`
	Currency string `json:"currency"`
}

// PriceExperience: tur privat berharga per grup, sesi terbuka per orang. Pajak dihitung dari harga dasar, sama dengan booking space.
// Experience buatan admin sepenuhnya milik platform.
func PriceExperience(unit int64, mode string, guests int, fee int64, tax Rate, commissionPct int, hostRole, currency string) ExperiencePrice {
	p := ExperiencePrice{Base: unit, Fee: fee, TaxRate: tax, Currency: currency}
	if mode == ModeOpen {
		p.Base = unit * int64(guests)
	}
	p.Tax = tax.Of(p.Base)
	p.Total = p.Base + p.Fee + p.Tax
	if hostRole == RoleSpaceowner {
		p.OwnerNet = p.Base - p.Base*int64(commissionPct)/100
	}
	return p
}

// ExperienceSale adalah slot beserta harga saat ini.
type ExperienceSale struct {
	SlotID, ExperienceID, Title, Mode, HostID, HostRole, Currency string
	Unit                                                          int64
	CommissionPct, Capacity, Booked                               int
	Open                                                          bool
}

type ExperienceBooking struct {
	ID          string `json:"id"`
	UserID      string `json:"-"`
	Slug        string `json:"experience_slug"`
	Title       string `json:"experience_title"`
	City        string `json:"city"`
	MeetingText string `json:"meeting_point_text"`
	Date        string `json:"slot_date"`
	Start       string `json:"start_time"`
	End         string `json:"end_time"`
	Mode        string `json:"booking_mode"`
	Guests      int    `json:"guests_count"`
	Base        int64  `json:"base_amount"`
	Addons      int64  `json:"addons_amount"`
	Fee         int64  `json:"platform_fee"`
	Tax         int64  `json:"tax_amount"`
	OwnerNet    int64  `json:"-"`
	Total       int64  `json:"total_amount"`
	Currency    string `json:"currency"`
	Method      string `json:"payment_method"`
	PaymentURL  string `json:"payment_url"`
	Status      string `json:"status"`
	Refunded    bool   `json:"refunded"`
}

// CommunityListing adalah satu baris di panel leader komunitas.
type CommunityListing struct {
	Kind   string `json:"kind"`
	Title  string `json:"title"`
	Slug   string `json:"slug"`
	Status string `json:"status"`
}

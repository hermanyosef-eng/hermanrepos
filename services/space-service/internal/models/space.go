// Package models berisi entitas space beserta aturan validasinya.
package models

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	MediaVideo = "VIDEO"
	MediaImage = "IMAGE"

	// Aturan bisnis: setiap listing wajib punya minimal 1 video tour dan 5 foto.
	MinVideos = 1
	MinImages = 5
	maxMedia  = 30

	// MaxBufferMinutes adalah jeda terpanjang di antara dua booking.
	MaxBufferMinutes = 240
)

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)

func IsUUID(s string) bool { return uuidRe.MatchString(s) }

type Media struct {
	MediaType string `json:"media_type" binding:"max=10"`
	URL       string `json:"url" binding:"max=2048"`
	SortOrder int    `json:"sort_order"`
}

type Space struct {
	ID                string    `json:"id"`
	ProviderID        string    `json:"provider_id"`
	CategoryID        string    `json:"category_id"`
	CategoryName      string    `json:"category_name"`
	CategorySlug      string    `json:"category_slug"`
	Title             string    `json:"title"`
	Slug              string    `json:"slug"`
	Description       string    `json:"description"`
	AreaSqm           float64   `json:"area_sqm"`
	MaxCapacity       int       `json:"max_capacity"`
	PricePerHour      int64     `json:"price_per_hour"` // dalam Currency
	Currency          string    `json:"currency"`       // IDR, AUD, atau JPY, menurut negaranya
	MinDurationHours  int       `json:"min_duration_hours"`
	DurationStepHours int       `json:"duration_step_hours"`
	BufferMinutes     int       `json:"buffer_minutes"`
	LocationCity      string    `json:"location_city"`
	Address           string    `json:"address"`
	// HostDisplayName kosong berarti memakai nama host di akun pemiliknya. Nama yang tampil ke publik ada di Owner.
	HostDisplayName   string    `json:"host_display_name"`
	// ContactPhone adalah nomor khusus lokasi ini, hanya untuk pemiliknya. Kosong berarti memakai kontak brand.
	ContactPhone string `json:"contact_phone,omitempty"`
	Region
	Location
	IsActive          bool      `json:"is_active"`
	CreatedAt         time.Time `json:"created_at"`
	Media             []Media   `json:"media"`
	// AddonKinds: kategori add-on aktif yang tersedia di space ini, untuk ikon di kartu.
	AddonKinds []string `json:"addon_kinds"`

	Timezone       string           `json:"timezone"`
	OperatingHours []OperatingHours `json:"operating_hours"`
	Policy

	// IsAvailable: sudah disetujui admin, tidak dijeda, dan akun pemiliknya aktif. Hanya space seperti ini yang bisa dibooking.
	IsAvailable bool `json:"is_available"`

	// ApprovedAt kosong berarti belum pernah disetujui. Kalau terisi tetapi IsActive false, space diturunkan admin.
	ApprovedAt *time.Time `json:"approved_at"`

	// IsPaused: dijeda pemiliknya sendiri. TakedownReason terisi hanya selama space diturunkan admin, jadi tidak pernah tampil ke publik.
	IsPaused       bool   `json:"is_paused"`
	// IsServing: booking yang sudah ada tetap dilayani, termasuk pindah jadwal, walau space-nya dijeda.
	IsServing bool `json:"is_serving"`
	TakedownReason string `json:"takedown_reason,omitempty"`

	// Rooms berisi room yang aktif. Harga, kapasitas, dan durasi minimal di atas adalah yang termurah, terbesar, dan tersingkat.
	Rooms []Room `json:"rooms"`
	// Addons hanya diisi di jawaban internal untuk booking-service.
	Addons []SpaceAddon `json:"addons,omitempty"`

	AvgRating   float64 `json:"avg_rating"` // 0 kalau belum ada ulasan
	ReviewCount int     `json:"review_count"`

	// Owner hanya diisi di halaman detail, dan kosong kalau auth-service tidak menjawab.
	Owner *Owner `json:"owner,omitempty"`
}

// Owner adalah profil publik pemilik space. Name tidak pernah berisi nama asli pemiliknya.
type Owner struct {
	Name      string  `json:"name"`
	AvatarURL *string `json:"avatar_url"`
}

// SpaceSummary dikirim ke booking-service untuk daftar booking dan dashboard owner.
type SpaceSummary struct {
	ID          string `json:"id"`
	ProviderID  string `json:"provider_id"`
	Title       string `json:"title"`
	Slug        string `json:"slug"`
	IsActive    bool   `json:"is_active"`
	IsAvailable bool   `json:"is_available"`
	Views       int64  `json:"views"`
	Address     string `json:"address"` // jalan dan kota, untuk kalender
	// Nomor khusus lokasi ini. booking-service hanya meneruskannya ke customer yang sudah membayar.
	ContactPhone string `json:"contact_phone"`
	IsServing    bool   `json:"is_serving"`
}

// RoomSchedule adalah room aktif beserta jam buka space-nya, untuk menghitung okupansi di booking-service.
type RoomSchedule struct {
	RoomID         string           `json:"room_id"`
	Name           string           `json:"name"`
	SpaceTitle     string           `json:"space_title"`
	Timezone       string           `json:"timezone"`
	CreatedAt      time.Time        `json:"created_at"`
	OperatingHours []OperatingHours `json:"operating_hours"`
}

// City adalah pilihan lokasi di Explore.
type City struct {
	Name    string `json:"name"`
	Country string `json:"country"`
}

type SpaceInput struct {
	CategoryID        string  `json:"category_id" binding:"max=36"`
	Title             string  `json:"title" binding:"max=1000"`
	Description       string  `json:"description" binding:"max=10000"`
	AreaSqm           float64 `json:"area_sqm"`
	MaxCapacity       int     `json:"max_capacity"`
	PricePerHour      int64   `json:"price_per_hour"`
	MinDurationHours  int     `json:"min_duration_hours"`
	DurationStepHours int     `json:"duration_step_hours"`
	BufferMinutes     int     `json:"buffer_minutes"` // opsional, jeda antar booking
	LocationCity      string  `json:"location_city" binding:"max=120"`
	Address           string  `json:"address" binding:"max=500"` // jalan dan nomor
	HostDisplayName   string  `json:"host_display_name" binding:"max=1000"` // opsional
	ContactPhone      string  `json:"contact_phone" binding:"max=100"`       // opsional
	Region
	Location
	Media             []Media `json:"media" binding:"max=100,dive"`

	Timezone       string           `json:"timezone" binding:"max=40"`
	OperatingHours []OperatingHours `json:"operating_hours" binding:"max=50,dive"`
	PolicyInput

	// Rooms hanya dibaca saat space didaftarkan. Kalau kosong, satu room default dibuat dari isian di atas.
	Rooms []RoomInput `json:"rooms" binding:"max=20,dive"`
}

// Input adalah isi space sekarang dalam bentuk formulir, dasar untuk perubahan sebagian.
func (s Space) Input() SpaceInput {
	return SpaceInput{
		CategoryID: s.CategoryID, Title: s.Title, Description: s.Description, AreaSqm: s.AreaSqm, MaxCapacity: s.MaxCapacity,
		PricePerHour: s.PricePerHour, MinDurationHours: s.MinDurationHours, DurationStepHours: s.DurationStepHours,
		BufferMinutes: s.BufferMinutes, LocationCity: s.LocationCity, Address: s.Address, HostDisplayName: s.HostDisplayName, ContactPhone: s.ContactPhone, Region: s.Region, Location: s.Location,
		Media: s.Media, Timezone: s.Timezone, OperatingHours: s.OperatingHours, PolicyInput: s.Policy.Input(),
	}
}

// Validate mengembalikan semua masalah sekaligus supaya provider bisa memperbaikinya dalam satu kali jalan.
func (in *SpaceInput) Validate() []string {
	var errs []string
	check := func(ok bool, msg string) {
		if !ok {
			errs = append(errs, msg)
		}
	}
	for _, s := range []*string{&in.Title, &in.Description, &in.LocationCity, &in.Address, &in.ContactPhone} {
		*s = strings.TrimSpace(*s)
	}
	in.HostDisplayName = CleanAlias(in.HostDisplayName)
	for i := range in.Rooms {
		for _, msg := range in.Rooms[i].Validate(in.OperatingHours) {
			if !slices.Contains(errs, msg) {
				errs = append(errs, msg)
			}
		}
	}
	if len(in.Rooms) > 0 {
		in.summarize()
	}
	if in.DurationStepHours == 0 {
		in.DurationStepHours = 1
	}
	region := in.Region.Validate()
	if in.Timezone == "" {
		in.Timezone = in.Region.timezone()
	}
	if city := in.Region.city(); city != "" {
		in.LocationCity = city
	}
	n := utf8.RuneCountInString(in.Title)
	check(n >= 3 && n <= 100, "Judul harus 3 sampai 100 karakter")
	check(in.Description != "", "Deskripsi wajib diisi")
	check(!HasContact(in.Title) && !HasContact(in.Description) && !HasContact(in.HostDisplayName), contactTextRule)
	check(IsUUID(in.CategoryID), "Kategori wajib dipilih")
	check(validArea(in.AreaSqm), areaRule)
	if len(in.Rooms) == 0 { // Dengan daftar room, nilainya sudah diperiksa per room.
		errs = append(errs, bookingRules(in.MaxCapacity, in.PricePerHour, in.MinDurationHours, in.DurationStepHours, in.BufferMinutes)...)
	}
	errs = append(errs, region...)
	check(in.LocationCity != "" || len(region) > 0, "Kota wajib diisi")
	check(in.Address != "", "Alamat wajib diisi")
	if host := utf8.RuneCountInString(in.HostDisplayName); host > 0 {
		check(host >= 2 && host <= 100, "Nama host harus 2 sampai 100 karakter")
		check(!strings.ContainsAny(in.HostDisplayName, "<>"), "Nama alias tidak boleh berisi tanda < atau >")
	}
	if in.ContactPhone != "" {
		var ok bool
		in.ContactPhone, ok = NormalizeContactPhone(in.Country, in.ContactPhone)
		check(ok, contactPhoneRule)
	}
	errs = append(errs, in.Location.Validate()...)
	check(ValidTimezone(in.Country, in.Timezone), "Zona waktu tidak sesuai dengan negara space")
	if len(in.Rooms) == 0 {
		errs = append(errs, ValidateHours(in.OperatingHours, in.MinDurationHours)...)
	}
	errs = append(errs, in.PolicyInput.Validate()...)
	return append(errs, ValidateMedia(in.Media)...)
}

// ValidateMedia menegakkan minimal 1 VIDEO dan 5 IMAGE. URL yang sama hanya dihitung sekali,
// jadi satu foto tidak bisa diulang lima kali untuk memenuhi syarat.
func ValidateMedia(media []Media) []string {
	var errs []string
	seen := map[string]bool{}
	videos, images := 0, 0
	for i, m := range media {
		switch {
		case !ValidMediaURL(m.URL):
			errs = append(errs, fmt.Sprintf("Media ke-%d: URL tidak valid", i+1))
		case seen[m.URL]:
			errs = append(errs, fmt.Sprintf("Media ke-%d: URL sudah dipakai", i+1))
		case m.MediaType == MediaVideo:
			videos++
		case m.MediaType == MediaImage:
			images++
		default:
			errs = append(errs, fmt.Sprintf("Media ke-%d: tipe harus VIDEO atau IMAGE", i+1))
		}
		seen[m.URL] = true
	}
	if videos < MinVideos {
		errs = append(errs, fmt.Sprintf("Minimal %d video ruangan, baru ada %d", MinVideos, videos))
	}
	if images < MinImages {
		errs = append(errs, fmt.Sprintf("Minimal %d foto ruangan, baru ada %d", MinImages, images))
	}
	if len(media) > maxMedia {
		errs = append(errs, fmt.Sprintf("Maksimal %d media", maxMedia))
	}
	return errs
}

// ValidMediaURL menerima http(s) atau path lokal frontend seperti /seed/tour.mp4.
func ValidMediaURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || len(raw) > 2048 {
		return false
	}
	if u.Scheme == "" && u.Host == "" {
		return strings.HasPrefix(raw, "/")
	}
	return (u.Scheme == "https" || u.Scheme == "http") && u.Host != ""
}

// PromoSpace adalah kartu space di halaman Promo.
type PromoSpace struct {
	ID        string `json:"id"`
	OwnerID   string `json:"provider_id"`
	Title     string `json:"title"`
	Slug      string `json:"slug"`
	City      string `json:"city"`
	ImageURL  string `json:"image_url"`
	Currency  string `json:"currency"`
	PriceFrom int64  `json:"price_from"`
	Rooms     []PromoRoom `json:"rooms"`
}

type PromoRoom struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

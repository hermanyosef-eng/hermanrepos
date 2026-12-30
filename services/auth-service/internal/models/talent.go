package models

import (
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Status profil talent. Hanya PUBLISHED yang terlihat publik.
const (
	TalentDraft     = "DRAFT"
	TalentPending   = "PENDING"
	TalentPublished = "PUBLISHED"
	TalentRejected  = "REJECTED"
	TalentHidden    = "HIDDEN"
)

// Status job. REQUESTED -> CONFIRMED -> COMPLETED, atau REJECTED; keduanya yang pertama bisa CANCELLED.
const (
	JobRequested = "REQUESTED"
	JobConfirmed = "CONFIRMED"
	JobCompleted = "COMPLETED"
	JobRejected  = "REJECTED"
	JobCancelled = "CANCELLED"
)

const (
	MaxPackages  = 3 // paket aktif per akun
	MaxPortfolio = 12
	PortfolioImage = "IMAGE"
	PortfolioLink  = "LINK"
)

// TalentCategories adalah pilihan kategori. Nama tampilannya diterjemahkan di frontend.
var TalentCategories = []string{"event-organizer", "photographer", "videographer", "sound-engineer", "mc-moderator", "photo-model", "gym-trainer", "other"}

// PortfolioHosts adalah alamat yang boleh ditautkan di portofolio.
var PortfolioHosts = []string{"instagram.com", "www.instagram.com", "youtube.com", "www.youtube.com", "youtu.be"}

const noContact = " tidak boleh berisi nomor telepon, email, atau link chat"

type TalentProfile struct {
	ID              string   `json:"id"`
	UserID          string   `json:"-"`
	Slug            string   `json:"slug"`
	Name            string   `json:"name"`
	Headline        string   `json:"headline"`
	Bio             string   `json:"bio"`
	PhotoURL        string   `json:"photo_url"`
	Categories      []string `json:"categories"`
	Cities          []string `json:"cities"`
	Availability    string   `json:"availability"`
	Status          string   `json:"status"`
	RejectionReason string   `json:"rejection_reason,omitempty"`
}

type TalentPackage struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	Price         int64  `json:"price"`
	Currency      string `json:"currency"`
	DurationHours int    `json:"duration_hours"`
}

type PortfolioItem struct {
	ID      string `json:"id"`
	URL     string `json:"media_url"`
	Type    string `json:"media_type"`
	Caption string `json:"caption"`
}

// TalentDetail adalah profil beserta paket aktif dan portofolionya.
type TalentDetail struct {
	TalentProfile
	Packages  []TalentPackage `json:"packages"`
	Portfolio []PortfolioItem `json:"portfolio"`
}

// TalentCard adalah satu kartu di direktori.
type TalentCard struct {
	Slug         string   `json:"slug"`
	Name         string   `json:"name"`
	Headline     string   `json:"headline"`
	PhotoURL     string   `json:"photo_url"`
	Categories   []string `json:"categories"`
	Cities       []string `json:"cities"`
	Availability string   `json:"availability"`
	PriceFrom    int64    `json:"price_from"`
	Currency     string   `json:"currency"`
}

type TalentFilter struct {
	Category, City     string
	MinPrice, MaxPrice int64
	Page               int
}

type TalentPage struct {
	Talents    []TalentCard `json:"talents"`
	TotalPages int          `json:"total_pages"`
}

// TalentAdminRow adalah satu baris antrean moderasi.
type TalentAdminRow struct {
	TalentDetail
	FullName  string  `json:"full_name"`
	Email     string  `json:"email"`
	KYCStatus *string `json:"kyc_status"`
}

// Contact adalah kontak pihak lain di sebuah job.
type Contact struct {
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
	Phone string `json:"phone,omitempty"`
}

type TalentJob struct {
	ID              string    `json:"id"`
	ProfileID       string    `json:"-"`
	TalentUserID    string    `json:"-"`
	CustomerID      string    `json:"-"`
	TalentSlug      string    `json:"talent_slug"`
	Title           string    `json:"title"`
	Price           int64     `json:"price"`
	Currency        string    `json:"currency"`
	DurationHours   int       `json:"duration_hours"`
	Date            string    `json:"job_date"` // YYYY-MM-DD
	Location        string    `json:"location"`
	Note            string    `json:"note"`
	Status          string    `json:"status"`
	RejectionReason string    `json:"rejection_reason,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	Other           Contact   `json:"other"`
}

// ContactShared: nomor dan email baru dibuka setelah talent menerima job.
func (j TalentJob) ContactShared() bool { return j.Status == JobConfirmed || j.Status == JobCompleted }

// TalentInput adalah isian profil talent.
type TalentInput struct {
	Name       string   `json:"name"`
	Headline   string   `json:"headline"`
	Bio        string   `json:"bio"`
	Categories []string `json:"categories"`
	Cities     []string `json:"cities"`
}

func checkText(errs []string, field, value string, min, max int) []string {
	switch n := utf8.RuneCountInString(value); {
	case n < min || n > max:
		return append(errs, field+" tidak sesuai panjang yang diizinkan")
	case HasContact(value):
		return append(errs, field+noContact)
	}
	return errs
}

// Normalize merapikan isian dan mengembalikan semua yang perlu diperbaiki.
func (in *TalentInput) Normalize() (errs []string) {
	in.Name, in.Headline, in.Bio = CleanAlias(in.Name), CleanAlias(in.Headline), strings.TrimSpace(in.Bio)
	errs = checkText(errs, "Nama talent", in.Name, 2, 80)
	errs = checkText(errs, "Judul singkat", in.Headline, 0, 120)
	errs = checkText(errs, "Deskripsi", in.Bio, 0, 2000)
	categories := []string{}
	for _, c := range in.Categories {
		if slices.Contains(TalentCategories, c) && !slices.Contains(categories, c) {
			categories = append(categories, c)
		}
	}
	cities := []string{}
	for _, c := range in.Cities {
		if c = CleanAlias(c); c != "" && !slices.ContainsFunc(cities, func(x string) bool { return strings.EqualFold(x, c) }) {
			errs = checkText(errs, "Kota", c, 2, 60)
			cities = append(cities, c)
		}
	}
	in.Categories, in.Cities = categories, cities
	if len(categories) == 0 || len(categories) > 3 {
		errs = append(errs, "Pilih 1 sampai 3 kategori")
	}
	if len(cities) == 0 || len(cities) > 5 {
		errs = append(errs, "Isi 1 sampai 5 kota jangkauan")
	}
	return errs
}

type PackageInput struct {
	Title         string `json:"title"`
	Description   string `json:"description"`
	Price         int64  `json:"price"`
	DurationHours int    `json:"duration_hours"`
}

func (in *PackageInput) Normalize() (errs []string) {
	in.Title, in.Description = CleanAlias(in.Title), strings.TrimSpace(in.Description)
	errs = checkText(errs, "Nama paket", in.Title, 2, 80)
	errs = checkText(errs, "Isi paket", in.Description, 0, 1000)
	if in.Price <= 0 || in.Price > 1_000_000_000_000 {
		errs = append(errs, "Harga harus lebih dari 0")
	}
	if in.DurationHours < 1 || in.DurationHours > 72 {
		errs = append(errs, "Durasi harus 1 sampai 72 jam")
	}
	return errs
}

type PortfolioLinkInput struct {
	URL     string `json:"url"`
	Caption string `json:"caption"`
}

func (in *PortfolioLinkInput) Normalize() (errs []string) {
	in.URL, in.Caption = strings.TrimSpace(in.URL), CleanAlias(in.Caption)
	u, err := url.Parse(in.URL)
	if err != nil || u.Scheme != "https" || u.User != nil || !slices.Contains(PortfolioHosts, u.Host) || len(in.URL) > 300 {
		errs = append(errs, "Link portofolio harus alamat https Instagram atau YouTube")
	}
	return checkText(errs, "Keterangan", in.Caption, 0, 120)
}

type JobInput struct {
	PackageID string `json:"package_id"`
	Date      string `json:"job_date"`
	Location  string `json:"location"`
	Note      string `json:"note"`
}

// Normalize: today adalah hari ini (YYYY-MM-DD) di zona waktu deployment.
func (in *JobInput) Normalize(today string) (errs []string) {
	in.Location, in.Note = CleanAlias(in.Location), strings.TrimSpace(in.Note)
	if d, err := time.Parse(time.DateOnly, in.Date); err != nil || in.Date < today || d.Year() > 2100 {
		errs = append(errs, "Tanggal job tidak boleh sebelum hari ini")
	}
	errs = checkText(errs, "Lokasi", in.Location, 0, 200)
	return checkText(errs, "Catatan", in.Note, 0, 1000)
}

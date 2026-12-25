package models

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	MaxActiveBanners = 5
	MinBannerWidth   = 1200
	MinBannerHeight  = 400
)

var bannerCategories = []string{"seasonal", "promo", "announcement", "other"}

// PublicBanner adalah bagian banner yang dikirim ke pengunjung.
type PublicBanner struct {
	ID           string     `json:"id"`
	Title        string     `json:"title"`
	Category     string     `json:"category"`
	ImageURL     string     `json:"image_url"`
	ImageWidth   int        `json:"image_width"`
	ImageHeight  int        `json:"image_height"`
	LinkURL      *string    `json:"link_url"` // nil berarti tidak bisa diklik
	OpenInNewTab bool       `json:"open_in_new_tab"`
	EndsAt       *time.Time `json:"ends_at"` // dipakai browser untuk menyembunyikan banner yang baru saja kedaluwarsa
}

type Banner struct {
	PublicBanner
	DisplayOrder int        `json:"display_order"`
	IsActive     bool       `json:"is_active"`
	StartsAt     *time.Time `json:"starts_at"`
	CreatedBy    *string    `json:"created_by"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// UsesQuota: banner aktif yang belum kedaluwarsa, termasuk yang jadwalnya belum mulai.
func (b Banner) UsesQuota(now time.Time) bool {
	return b.IsActive && (b.EndsAt == nil || b.EndsAt.After(now))
}

// BannerInput tidak memuat ukuran gambar, karena ukurannya dibaca server dari filenya.
type BannerInput struct {
	Title        string     `json:"title"`
	Category     string     `json:"category"`
	ImageURL     string     `json:"image_url"`
	LinkURL      *string    `json:"link_url"`
	OpenInNewTab bool       `json:"open_in_new_tab"`
	DisplayOrder *int       `json:"display_order"` // nil berarti paling akhir
	IsActive     bool       `json:"is_active"`
	StartsAt     *time.Time `json:"starts_at"`
	EndsAt       *time.Time `json:"ends_at"`
}

// Input dipakai sebagai isi awal PATCH, supaya kolom yang tidak dikirim tetap seperti semula.
func (b Banner) Input() BannerInput {
	return BannerInput{b.Title, b.Category, b.ImageURL, b.LinkURL, b.OpenInNewTab, &b.DisplayOrder, b.IsActive, b.StartsAt, b.EndsAt}
}

// ValidSchedule: waktu kedaluwarsa harus setelah waktu mulai, kalau keduanya diisi.
func (in BannerInput) ValidSchedule() bool {
	return in.StartsAt == nil || in.EndsAt == nil || in.EndsAt.After(*in.StartsAt)
}

func (in *BannerInput) Validate() []string {
	var errs []string
	in.Title = strings.TrimSpace(in.Title)
	if n := utf8.RuneCountInString(in.Title); n < 1 || n > 160 {
		errs = append(errs, "Judul banner harus 1 sampai 160 karakter")
	}
	if !slices.Contains(bannerCategories, in.Category) {
		errs = append(errs, "Kategori harus seasonal, promo, announcement, atau other")
	}
	if in.LinkURL != nil {
		link := strings.TrimSpace(*in.LinkURL)
		in.LinkURL = &link
		if link == "" {
			in.LinkURL = nil
		} else if !ValidLink(link) {
			errs = append(errs, "Link harus diawali https://, http://, atau /")
		}
	}
	if in.DisplayOrder != nil && (*in.DisplayOrder < 0 || *in.DisplayOrder > 9999) {
		errs = append(errs, "Urutan harus 0 sampai 9999")
	}
	return errs
}

// ValidLink menerima http(s) atau path di situs ini. Browser membaca "/\situs" sebagai "//situs", jadi garis miring terbalik ditolak.
func ValidLink(raw string) bool { return ValidMediaURL(raw) && !strings.Contains(raw, `\`) }

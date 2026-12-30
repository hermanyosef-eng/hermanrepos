package models

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Halaman /info yang bisa diedit admin dan bahasa yang didukung frontend. FAQ & Help ada di tabel faq_items.
var (
	PageSlugs = []string{"about-us", "privacy", "contact"}
	Locales   = []string{"en", "id", "ms", "ja", "zh", "zh-TW", "fr", "de", "ar"}
)

type SitePage struct {
	Slug      string    `json:"slug"`
	Locale    string    `json:"locale"`
	Title     string    `json:"title"`
	Content   string    `json:"content"` // Markdown
	UpdatedAt time.Time `json:"updated_at"`
}

// AdminPage menambah data pengedit. UpdatedBy nil berarti masih isi bawaan.
type AdminPage struct {
	SitePage
	UpdatedBy     *string `json:"updated_by"`
	UpdatedByName *string `json:"updated_by_name"`
}

// PublicPage menambah isi yang sudah dirender menjadi HTML aman.
type PublicPage struct {
	SitePage
	HTML string `json:"html"`
}

type PageInput struct {
	Locale  string `json:"locale" binding:"max=5"`
	Title   string `json:"title" binding:"max=1000"`
	Content string `json:"content" binding:"max=900000"`
}

func (in *PageInput) Validate() []string {
	var errs []string
	in.Title, in.Content = strings.TrimSpace(in.Title), strings.TrimSpace(in.Content)
	if !slices.Contains(Locales, in.Locale) {
		errs = append(errs, "Bahasa harus en, id, ja, zh, fr, de, atau ar")
	}
	if n := utf8.RuneCountInString(in.Title); n < 1 || n > 200 {
		errs = append(errs, "Judul harus 1 sampai 200 karakter")
	}
	if n := utf8.RuneCountInString(in.Content); n < 1 || n > 100_000 {
		errs = append(errs, "Isi halaman wajib diisi, maksimal 100.000 karakter")
	}
	return errs
}

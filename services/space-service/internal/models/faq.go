package models

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const DefaultFAQCategory = "General"

// FAQCategories juga tertulis di frontend/src/lib/faqs.ts, yang menerjemahkan labelnya.
var FAQCategories = []string{"Booking", "Payment", "Cancellation & Refund", "Space Owner", "Account & KYC", "Talent", DefaultFAQCategory}

// PublicFAQ adalah bagian pertanyaan yang dikirim ke pengunjung.
type PublicFAQ struct {
	ID           string  `json:"id"`
	Locale       string  `json:"locale"`
	Category     string  `json:"category"`
	Question     string  `json:"question"` // teks biasa
	Answer       string  `json:"answer"`   // Markdown
	HTML         string  `json:"html"`     // answer yang sudah dirender menjadi HTML aman
	ImageURL     *string `json:"image_url"`
	DisplayOrder int     `json:"display_order"`
}

type FAQ struct {
	PublicFAQ
	IsActive  bool      `json:"is_active"`
	UpdatedBy *string   `json:"updated_by"` // nil berarti masih isi bawaan
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type FAQFilter struct {
	Locale, Category string
	Words            []string
}

// FAQInput dipakai POST dan PATCH. Locale hanya dibaca POST: pertanyaan tidak berpindah bahasa.
type FAQInput struct {
	Locale       string  `json:"locale"`
	Category     string  `json:"category"`
	Question     string  `json:"question"`
	Answer       string  `json:"answer"`
	ImageURL     *string `json:"image_url"`
	DisplayOrder *int    `json:"display_order"` // nil berarti paling akhir
	IsActive     bool    `json:"is_active"`
}

// Input dipakai sebagai isi awal PATCH, supaya kolom yang tidak dikirim tetap seperti semula.
func (f FAQ) Input() FAQInput {
	return FAQInput{f.Locale, f.Category, f.Question, f.Answer, f.ImageURL, &f.DisplayOrder, f.IsActive}
}

func (in *FAQInput) Validate() []string {
	var errs []string
	in.Question, in.Answer = strings.TrimSpace(in.Question), strings.TrimSpace(in.Answer)
	if !slices.Contains(Locales, in.Locale) {
		errs = append(errs, "Bahasa harus en, id, ja, zh, fr, de, atau ar")
	}
	if !slices.Contains(FAQCategories, in.Category) {
		errs = append(errs, "Kategori harus "+strings.Join(FAQCategories, ", "))
	}
	if n := utf8.RuneCountInString(in.Question); n < 1 || n > 300 {
		errs = append(errs, "Pertanyaan harus 1 sampai 300 karakter")
	}
	if n := utf8.RuneCountInString(in.Answer); n < 1 || n > 20_000 {
		errs = append(errs, "Jawaban wajib diisi, maksimal 20.000 karakter")
	}
	if in.ImageURL != nil && strings.TrimSpace(*in.ImageURL) == "" {
		in.ImageURL = nil
	}
	if in.DisplayOrder != nil && (*in.DisplayOrder < 0 || *in.DisplayOrder > 9999) {
		errs = append(errs, "Urutan harus 0 sampai 9999")
	}
	return errs
}

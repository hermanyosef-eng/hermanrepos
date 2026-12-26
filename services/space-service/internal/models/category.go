package models

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// OtherCategory adalah slug kategori "Lainnya". Selalu aktif, tidak bisa dihapus, dan selalu di urutan terakhir.
const OtherCategory = "other"

type Category struct {
	ID            string    `json:"id"`
	Slug          string    `json:"slug"`
	Name          string    `json:"name"`
	Icon          string    `json:"icon"` // nama ikon lucide, boleh kosong
	IsHighlighted bool      `json:"is_highlighted"`
	IsActive      bool      `json:"is_active"`
	DisplayOrder  int       `json:"display_order"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// CategoryFilter: nilai nol berarti semua kategori, termasuk yang nonaktif.
type CategoryFilter struct {
	Active, Highlighted bool
}

// CategoryInput dipakai POST dan PATCH. Kolom nil memakai nilai bawaan (POST) atau tetap seperti semula (PATCH).
type CategoryInput struct {
	Slug          string  `json:"slug" binding:"max=200"` // hanya dibaca POST
	Name          *string `json:"name" binding:"omitempty,max=500"`
	Icon          *string `json:"icon" binding:"omitempty,max=200"`
	IsHighlighted *bool   `json:"is_highlighted"`
	IsActive      *bool   `json:"is_active"`
	DisplayOrder  *int    `json:"display_order"` // nil di POST berarti paling akhir, sebelum "Lainnya"
}

var (
	categorySlug = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	iconName     = regexp.MustCompile(`^[a-z0-9-]{0,64}$`)
)

// Apply menimpakan kolom yang dikirim ke k.
func (in CategoryInput) Apply(k *Category) {
	if in.Name != nil {
		k.Name = strings.TrimSpace(*in.Name)
	}
	if in.Icon != nil {
		k.Icon = strings.TrimSpace(*in.Icon)
	}
	if in.IsHighlighted != nil {
		k.IsHighlighted = *in.IsHighlighted
	}
	if in.IsActive != nil {
		k.IsActive = *in.IsActive
	}
	if in.DisplayOrder != nil {
		k.DisplayOrder = *in.DisplayOrder
	}
}

func (k Category) Validate() []string {
	var errs []string
	if n := utf8.RuneCountInString(k.Name); n < 2 || n > 100 {
		errs = append(errs, "Nama kategori harus 2 sampai 100 karakter")
	}
	if len(k.Slug) > 64 || !categorySlug.MatchString(k.Slug) {
		errs = append(errs, "Slug kategori hanya boleh huruf kecil, angka, dan tanda hubung, maksimal 64 karakter")
	}
	if !iconName.MatchString(k.Icon) {
		errs = append(errs, "Ikon kategori tidak dikenal")
	}
	if k.DisplayOrder < 0 || k.DisplayOrder > 9999 {
		errs = append(errs, "Urutan harus 0 sampai 9999")
	}
	return errs
}

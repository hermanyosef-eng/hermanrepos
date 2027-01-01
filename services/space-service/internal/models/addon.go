package models

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	MaxAddons     = 100 // per owner
	maxAddonPrice = 1_000_000_000
)

var (
	addonCategories = []string{"music_gear", "photo_gear", "food_beverage", "games_equipment", "other"}
	addonTypes      = []string{"rent", "buy"}
	addonUnits      = []string{"per_item", "per_hour", "per_booking"}
	addonCurrencies = []string{"IDR", "AUD", "JPY", "MYR", "SGD"}
)

// AddonInput adalah isi form item katalog.
type AddonInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Type        string `json:"addon_type"`
	Unit        string `json:"pricing_unit"`
	Currency    string `json:"currency"`
	BasePrice   int64  `json:"base_price"`
	ImageURL    string `json:"image_url"`
	StockQty    *int   `json:"stock_qty"` // jumlah barang; nil berarti tanpa batas
	// PayAtVenue: hanya ditampilkan seperti daftar menu. Tidak bisa dipesan lewat sistem dan tidak dicatat di booking.
	PayAtVenue bool  `json:"pay_at_venue"`
	IsActive   *bool `json:"is_active"`
}

type Addon struct {
	ID string `json:"id"`
	AddonInput
}

func (in *AddonInput) Validate() []string {
	var errs []string
	check := func(ok bool, msg string) {
		if !ok {
			errs = append(errs, msg)
		}
	}
	in.Name, in.Description, in.ImageURL = strings.TrimSpace(in.Name), strings.TrimSpace(in.Description), strings.TrimSpace(in.ImageURL)
	if in.IsActive == nil {
		active := true
		in.IsActive = &active
	}
	n := utf8.RuneCountInString(in.Name)
	check(n >= 2 && n <= 120, "Nama item harus 2 sampai 120 karakter")
	check(utf8.RuneCountInString(in.Description) <= 500, "Deskripsi item maksimal 500 karakter")
	check(!HasContact(in.Name) && !HasContact(in.Description), contactTextRule)
	check(slices.Contains(addonCategories, in.Category) && slices.Contains(addonTypes, in.Type) && slices.Contains(addonUnits, in.Unit) &&
		slices.Contains(addonCurrencies, in.Currency), "Pilihan item tidak dikenal")
	check(in.BasePrice >= 0 && in.BasePrice <= maxAddonPrice, "Harga item tidak valid")
	check(in.ImageURL == "" || len(in.ImageURL) <= 500 && (strings.HasPrefix(in.ImageURL, "https://") || strings.HasPrefix(in.ImageURL, "http://")), "Alamat gambar tidak valid")
	check(in.StockQty == nil || *in.StockQty >= 0 && *in.StockQty <= 100_000, "Jumlah barang tidak valid")
	return errs
}

// AddonLink menautkan satu item ke space. OverridePrice kosong berarti harga katalog; StockQty kosong berarti tanpa batas.
type AddonLink struct {
	AddonID       string `json:"addon_id"`
	OverridePrice *int64 `json:"override_price"`
	StockQty      *int   `json:"stock_qty"`
}

func ValidateLinks(links []AddonLink) []string {
	seen := map[string]bool{}
	for _, l := range links {
		if seen[l.AddonID] || l.OverridePrice != nil && (*l.OverridePrice < 0 || *l.OverridePrice > maxAddonPrice) ||
			l.StockQty != nil && (*l.StockQty < 0 || *l.StockQty > 100_000) {
			return []string{"Daftar item space tidak valid"}
		}
		seen[l.AddonID] = true
	}
	if len(links) > MaxAddons {
		return []string{"Daftar item space tidak valid"}
	}
	return nil
}

// SpaceAddon adalah item yang tersedia di satu space, dengan harga yang berlaku di sana.
type SpaceAddon struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Category    string    `json:"category"`
	Type        string    `json:"addon_type"`
	Unit        string    `json:"pricing_unit"`
	Currency    string    `json:"currency"`
	Price       int64     `json:"price"`
	ImageURL    string    `json:"image_url"`
	PayAtVenue  bool      `json:"pay_at_venue"`
	StockQty    *int      `json:"stock_qty"`
	StockSetAt  time.Time `json:"stock_set_at"`
}

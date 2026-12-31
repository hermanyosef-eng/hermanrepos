package models

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const MethodPackage = "package"

var ErrPackageHours = VoucherError{Code: "PACKAGE_HOURS", Msg: "Jam paket tidak cukup atau paketnya sudah tidak berlaku"}

const (
	PurchasePending   = "PENDING"
	PurchaseActive    = "ACTIVE"
	PurchaseClosed    = "CLOSED"
	PurchaseCancelled = "CANCELLED"
	PurchaseRefunded  = "REFUNDED"
)

// PackageTerms adalah kapan jam paket boleh dipakai.
type PackageTerms struct {
	Days     []int `json:"days"` // 0 Minggu sampai 6 Sabtu
	FromHour int   `json:"from_hour"`
	ToHour   int   `json:"to_hour"`
}

// Allows: seluruh sesi harus jatuh di hari dan jam paket, menurut waktu setempat.
func (t PackageTerms) Allows(start, end time.Time, loc *time.Location) bool {
	for at := start; at.Before(end); at = at.Add(time.Hour) {
		local := at.In(loc)
		if !slices.Contains(t.Days, int(local.Weekday())) || local.Hour() < t.FromHour || local.Hour() >= t.ToHour {
			return false
		}
	}
	return true
}

type PackageInput struct {
	SpaceID   string `json:"space_id"`
	RoomID    string `json:"room_id"`
	Name      string `json:"name"`
	Hours     int    `json:"hours"`
	Price     int64  `json:"price"`
	ValidDays int    `json:"valid_days"`
	PackageTerms
}

func (in *PackageInput) Validate() []string {
	in.Name = strings.TrimSpace(in.Name)
	if len(in.Days) == 0 {
		in.Days = []int{0, 1, 2, 3, 4, 5, 6}
	}
	if in.FromHour == 0 && in.ToHour == 0 {
		in.ToHour = 24
	}
	n := utf8.RuneCountInString(in.Name)
	ok := n >= 2 && n <= 120 && in.Hours >= 2 && in.Hours <= 500 && in.Price >= int64(in.Hours) && in.Price <= 1_000_000_000 &&
		in.ValidDays >= 1 && in.ValidDays <= 730 && in.FromHour >= 0 && in.ToHour <= 24 && in.FromHour < in.ToHour &&
		len(in.Days) <= 7 && !slices.ContainsFunc(in.Days, func(d int) bool { return d < 0 || d > 6 })
	if ok {
		return nil
	}
	return []string{"Paket jam tidak valid"}
}

type Package struct {
	ID       string `json:"id"`
	OwnerID  string `json:"-"`
	Title    string `json:"space_title"`
	Currency string `json:"currency"`
	IsActive bool   `json:"is_active"`
	PackageInput
}

// Purchase adalah paket yang dibeli customer.
type Purchase struct {
	ID            string     `json:"id"`
	PackageID     string     `json:"package_id"`
	RenterID      string     `json:"-"`
	OwnerID       string     `json:"-"`
	SpaceID       string     `json:"space_id"`
	RoomID        string     `json:"room_id"`
	Title         string     `json:"space_title"`
	Name          string     `json:"name"`
	HoursTotal    int        `json:"hours_total"`
	HoursUsed     int        `json:"hours_used"`
	BlockedHours  int        `json:"-"`
	Price         int64      `json:"price"`
	AdminFee      int64      `json:"admin_fee_amount"`
	TaxRate       Rate       `json:"tax_rate"`
	TaxAmount     int64      `json:"tax_amount"`
	CardFee       int64      `json:"card_fee_amount"`
	Total         int64      `json:"total"`
	Commission    Rate       `json:"-"`
	Currency      string     `json:"currency"`
	ValidDays     int        `json:"valid_days"`
	PackageTerms
	Method     string     `json:"payment_method"`
	PaymentRef string     `json:"-"`
	PaymentURL string     `json:"payment_url,omitempty"`
	Status     string     `json:"status"`
	ExpiresAt  *time.Time `json:"expires_at"`
	Refund     int64      `json:"refund_amount"`
	CreatedAt  time.Time  `json:"created_at"`
}

func (p Purchase) HoursLeft() int { return p.HoursTotal - p.HoursUsed }

// Share adalah bagian amount untuk hours jam dari paket ini, dibulatkan ke bawah.
func (p Purchase) Share(amount int64, hours int) int64 { return amount * int64(hours) / int64(p.HoursTotal) }

// Close membagi sisa jam saat paket kedaluwarsa. Yang tidak bisa dipakai karena owner atau admin (blocked, atau seluruhnya
// kalau ruangannya sudah tidak melayani) di-refund; selebihnya hangus dan menjadi pendapatan owner dipotong komisi.
func (p Purchase) Close(serving bool) (refund, ownerNet int64) {
	left := p.HoursLeft()
	back := min(left, p.BlockedHours)
	if !serving {
		back = left
	}
	refund = p.Share(p.Price+p.TaxAmount, back)
	gross := p.Share(p.Price, left-back)
	return refund, gross - p.Commission.Of(gross)
}

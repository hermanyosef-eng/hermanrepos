package models

import (
	"cmp"
	"slices"
	"time"
)

const (
	AnalyticsMonths = 6
	TopVouchers     = 5

	// Rentang grafik jam ramai. Jam di luar rentang ini hanya tampil kalau ada bookingnya.
	peakFrom, peakTo = 8, 22
)

// MonthKeys berisi n bulan terakhir sebagai "2026-12", berakhir di bulan now.
func MonthKeys(now time.Time, n int) []string {
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	keys := make([]string, n)
	for i := range keys {
		keys[i] = first.AddDate(0, i-n+1, 0).Format("2006-01")
	}
	return keys
}

type MonthRevenue struct {
	Month   string `json:"month"`
	Revenue int64  `json:"revenue"`
}

// OwnerRevenue adalah pendapatan bersih owner dalam satu mata uang.
type OwnerRevenue struct {
	Currency  string         `json:"currency"`
	ThisMonth int64          `json:"this_month"`
	Months    []MonthRevenue `json:"months"`
}

// CurrencyMonth adalah satu baris hasil query pendapatan.
type CurrencyMonth struct {
	Currency, Month string
	Revenue         int64
}

// OwnerRevenues mengisi bulan tanpa transaksi dengan 0. Mata uang berbeda tidak dijumlahkan.
func OwnerRevenues(rows []CurrencyMonth, keys []string, fallback string) []OwnerRevenue {
	byCurrency := map[string]map[string]int64{}
	for _, r := range rows {
		if byCurrency[r.Currency] == nil {
			byCurrency[r.Currency] = map[string]int64{}
		}
		byCurrency[r.Currency][r.Month] += r.Revenue
	}
	if len(byCurrency) == 0 {
		byCurrency[fallback] = nil
	}
	out := []OwnerRevenue{}
	for currency, months := range byCurrency {
		o := OwnerRevenue{Currency: currency, ThisMonth: months[keys[len(keys)-1]]}
		for _, k := range keys {
			o.Months = append(o.Months, MonthRevenue{k, months[k]})
		}
		out = append(out, o)
	}
	sortHome(out, fallback, func(o OwnerRevenue) string { return o.Currency })
	return out
}

// sortHome menaruh mata uang deployment ini di urutan pertama.
func sortHome[T any](list []T, home string, currency func(T) string) {
	slices.SortFunc(list, func(a, b T) int {
		if (currency(a) == home) != (currency(b) == home) {
			if currency(a) == home {
				return -1
			}
			return 1
		}
		return cmp.Compare(currency(a), currency(b))
	})
}

// RoomSchedule adalah room aktif milik owner dari space-service.
type RoomSchedule struct {
	RoomID         string           `json:"room_id"`
	Name           string           `json:"name"`
	SpaceTitle     string           `json:"space_title"`
	Timezone       string           `json:"timezone"`
	CreatedAt      time.Time        `json:"created_at"`
	OperatingHours []OperatingHours `json:"operating_hours"`
}

// OpenHours menghitung jam buka selama bulan dari now. Room yang dibuat di tengah bulan dihitung sejak hari dibuatnya.
func (r RoomSchedule) OpenHours(now time.Time) (float64, error) {
	rules := SpaceRules{Timezone: r.Timezone, OperatingHours: r.OperatingHours}
	loc, err := rules.Location()
	if err != nil {
		return 0, err
	}
	local, made := now.In(loc), r.CreatedAt.In(loc)
	day := time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, loc)
	end := day.AddDate(0, 1, 0)
	if start := time.Date(made.Year(), made.Month(), made.Day(), 0, 0, 0, 0, loc); start.After(day) {
		day = start
	}
	var total time.Duration
	for ; day.Before(end); day = day.AddDate(0, 0, 1) {
		if open, close, ok := rules.window(day); ok {
			total += close.Sub(open)
		}
	}
	return total.Hours(), nil
}

type RoomOccupancy struct {
	RoomID      string  `json:"room_id"`
	Name        string  `json:"name"`
	SpaceTitle  string  `json:"space_title"`
	BookedHours float64 `json:"booked_hours"`
	OpenHours   float64 `json:"open_hours"`
	Percent     Rate    `json:"occupancy_percent"`
}

// Percent mengembalikan bagian dari total, atau 0 kalau totalnya 0. Tidak lebih dari 100%, karena jam buka bisa dipersempit setelah ada booking.
func Percent(part, total float64) Rate {
	if total <= 0 {
		return 0
	}
	return Rate(min(part/total, 1)*10000 + 0.5)
}

type HourCount struct {
	Hour     int   `json:"hour"`
	Bookings int64 `json:"bookings"`
}

// PeakHours mengisi jam kosong dengan 0, supaya grafiknya selalu memuat 08.00 sampai 22.00.
func PeakHours(counts map[int]int64) []HourCount {
	from, to := peakFrom, peakTo
	for h := range counts {
		from, to = min(from, h), max(to, h)
	}
	out := []HourCount{}
	for h := from; h <= to; h++ {
		out = append(out, HourCount{h, counts[h]})
	}
	return out
}

// Performance adalah angka untuk halaman Analytics owner. Okupansi dan jam terbooking dihitung untuk bulan berjalan,
// termasuk booking yang belum berlangsung.
type Performance struct {
	Revenue     []OwnerRevenue  `json:"revenue"`
	Occupancy   Rate            `json:"occupancy_percent"`
	BookedHours float64         `json:"booked_hours"`
	Rooms       []RoomOccupancy `json:"rooms"`
	PeakHours   []HourCount     `json:"peak_hours"`
}

// PlatformTotals mencakup seluruh waktu. GMV adalah uang yang dibayar customer untuk booking yang tidak batal, dan Cancelled hanya
// menghitung booking yang batal setelah dibayar.
type PlatformTotals struct {
	Currency        string `json:"currency"`
	GMV             int64  `json:"gmv"`
	Success         int64  `json:"success"`
	Cancelled       int64  `json:"cancelled"`
	VoucherSubsidy  int64  `json:"voucher_subsidy"` // diskon yang ditanggung platform
	VoucherAttempts int64  `json:"voucher_attempts"`
	VoucherSuccess  int64  `json:"voucher_success"`
}

type PlatformMonth struct {
	Currency  string `json:"-"`
	Month     string `json:"month"`
	GMV       int64  `json:"gmv"`
	Success   int64  `json:"success"`
	Cancelled int64  `json:"cancelled"`
}

// VoucherUse: Attempts adalah checkout yang memakai voucher ini, Success yang dibayar dan tidak batal.
type VoucherUse struct {
	Currency string `json:"-"`
	Code     string `json:"code"`
	FundedBy string `json:"funded_by"`
	Attempts int64  `json:"attempts"`
	Success  int64  `json:"success"`
	Percent  Rate   `json:"conversion_percent"`
}

type PlatformAnalytics struct {
	PlatformTotals
	Conversion Rate            `json:"voucher_conversion_percent"`
	Months     []PlatformMonth `json:"months"`
	Vouchers   []VoucherUse    `json:"vouchers"`
}

// Platform menggabungkan hasil query menjadi satu entri per mata uang.
func Platform(totals []PlatformTotals, months []PlatformMonth, vouchers []VoucherUse, keys []string, fallback string) []PlatformAnalytics {
	if len(totals) == 0 {
		totals = []PlatformTotals{{Currency: fallback}}
	}
	out := []PlatformAnalytics{}
	for _, t := range totals {
		a := PlatformAnalytics{PlatformTotals: t, Conversion: Percent(float64(t.VoucherSuccess), float64(t.VoucherAttempts)), Vouchers: []VoucherUse{}}
		found := map[string]PlatformMonth{}
		for _, m := range months {
			if m.Currency == t.Currency {
				found[m.Month] = m
			}
		}
		for _, k := range keys {
			m := found[k]
			m.Month = k
			a.Months = append(a.Months, m)
		}
		for _, v := range vouchers {
			if v.Currency == t.Currency {
				v.Percent = Percent(float64(v.Success), float64(v.Attempts))
				a.Vouchers = append(a.Vouchers, v)
			}
		}
		out = append(out, a)
	}
	sortHome(out, fallback, func(a PlatformAnalytics) string { return a.Currency })
	return out
}

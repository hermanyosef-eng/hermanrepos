package models

import (
	"cmp"
	"slices"
	"strings"
	"time"
)

// Sumber baris saldo pajak.
const (
	TaxBooking       = "booking"
	TaxCharge        = "addon_or_change"
	TaxRefund        = "booking_refund"
	TaxPackage       = "hour_package"
	TaxPackageRefund = "hour_package_refund"
)

// TaxEntry adalah satu pajak yang dipungut (positif) atau dikembalikan (negatif).
type TaxEntry struct {
	Date      time.Time // tanggal setempat di kota space
	Source    string
	Reference string
	Currency  string
	Amount    int64
}

// TaxPeriod merangkum satu masa pajak (bulan) untuk satu mata uang.
type TaxPeriod struct {
	Period    string `json:"period"`
	Currency  string `json:"currency"`
	Collected int64  `json:"collected"`
	Returned  int64  `json:"returned"`
	Remitted  int64  `json:"remitted"`
}

// TaxBalance adalah titipan pajak yang belum disetor ke pemerintah.
type TaxBalance struct {
	Currency    string `json:"currency"`
	Collected   int64  `json:"collected"`
	Returned    int64  `json:"returned"`
	Remitted    int64  `json:"remitted"`
	Outstanding int64  `json:"outstanding"`
}

type Remittance struct {
	ID        string    `json:"id"`
	Currency  string    `json:"currency"`
	Period    string    `json:"period"`
	Amount    int64     `json:"amount"`
	PaidOn    string    `json:"paid_on"`
	Reference string    `json:"reference"`
	CreatedAt time.Time `json:"created_at"`
}

type Tax struct {
	PPNEnabled  bool         `json:"ppn_enabled"`
	Balances    []TaxBalance `json:"balances"`
	Periods     []TaxPeriod  `json:"periods"`
	Remittances []Remittance `json:"remittances"`
}

// Validate merapikan isian setoran. today adalah tanggal hari ini.
func (r *Remittance) Validate(today time.Time) []string {
	r.Reference, r.Currency = strings.TrimSpace(r.Reference), strings.ToUpper(strings.TrimSpace(r.Currency))
	_, errPeriod := time.Parse("2006-01", r.Period)
	paid, errDate := time.Parse(time.DateOnly, r.PaidOn)
	if errPeriod != nil || errDate != nil || paid.Format(time.DateOnly) > today.Format(time.DateOnly) ||
		r.Amount <= 0 || r.Currency == "" || len(r.Currency) > 3 || len(r.Reference) < 3 || len(r.Reference) > 80 {
		return []string{"Data setoran pajak tidak valid"}
	}
	return nil
}

// Summarize membuat saldo per mata uang dan rekap per masa pajak, terbaru dulu.
func Summarize(entries []TaxEntry, remittances []Remittance) Tax {
	balances, periods := map[string]*TaxBalance{}, map[[2]string]*TaxPeriod{}
	at := func(period, currency string) (*TaxBalance, *TaxPeriod) {
		if balances[currency] == nil {
			balances[currency] = &TaxBalance{Currency: currency}
		}
		key := [2]string{period, currency}
		if periods[key] == nil {
			periods[key] = &TaxPeriod{Period: period, Currency: currency}
		}
		return balances[currency], periods[key]
	}
	for _, e := range entries {
		b, p := at(e.Date.Format("2006-01"), e.Currency)
		if e.Amount > 0 {
			b.Collected, p.Collected = b.Collected+e.Amount, p.Collected+e.Amount
		} else {
			b.Returned, p.Returned = b.Returned-e.Amount, p.Returned-e.Amount
		}
	}
	for _, r := range remittances {
		b, p := at(r.Period, r.Currency)
		b.Remitted, p.Remitted = b.Remitted+r.Amount, p.Remitted+r.Amount
	}
	out := Tax{Balances: []TaxBalance{}, Periods: []TaxPeriod{}, Remittances: remittances}
	for _, b := range balances {
		b.Outstanding = b.Collected - b.Returned - b.Remitted
		out.Balances = append(out.Balances, *b)
	}
	for _, p := range periods {
		out.Periods = append(out.Periods, *p)
	}
	slices.SortFunc(out.Balances, func(a, b TaxBalance) int { return strings.Compare(a.Currency, b.Currency) })
	slices.SortFunc(out.Periods, func(a, b TaxPeriod) int {
		return cmp.Or(strings.Compare(b.Period, a.Period), strings.Compare(a.Currency, b.Currency))
	})
	return out
}

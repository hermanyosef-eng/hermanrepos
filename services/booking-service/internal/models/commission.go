package models

import "time"

// Batas komisi platform, sama dengan CHECK di tabel commission_tiers.
const (
	MinCommission Rate = 1000
	MaxCommission Rate = 2500
	maxTiers           = 10
)

// CommissionTier berlaku untuk pendapatan mulai Min sampai sebelum Max. Max nil berarti tanpa batas atas.
type CommissionTier struct {
	ID        string    `json:"id"`
	Currency  string    `json:"currency"`
	Min       int64     `json:"min_monthly_revenue"`
	Max       *int64    `json:"max_monthly_revenue"`
	Rate      Rate      `json:"commission_rate"`
	UpdatedAt time.Time `json:"updated_at"`
}

// RateFor memilih tier untuk pendapatan 30 hari terakhir. tiers urut dari Min terkecil; kosong berarti komisi tertinggi.
func RateFor(tiers []CommissionTier, revenue int64) Rate {
	rate := MaxCommission
	for _, t := range tiers {
		if revenue >= t.Min {
			rate = t.Rate
		}
	}
	return rate
}

// TierStatus adalah posisi owner di tabel komisi untuk satu mata uang. Next kosong berarti sudah di tier terakhir.
type TierStatus struct {
	Currency string          `json:"currency"`
	Revenue  int64           `json:"revenue_30_days"`
	Rate     Rate            `json:"commission_rate"`
	Min      int64           `json:"min_monthly_revenue"`
	Next     *CommissionTier `json:"next"`
}

func StatusIn(currency string, tiers []CommissionTier, revenue int64) TierStatus {
	s := TierStatus{Currency: currency, Revenue: revenue, Rate: RateFor(tiers, revenue)}
	for i, t := range tiers {
		if revenue >= t.Min {
			s.Min = t.Min
		} else {
			s.Next = &tiers[i]
			break
		}
	}
	return s
}

// TiersInput mengganti seluruh tier satu mata uang. Batas atas tidak dikirim: selalu sama dengan batas bawah tier berikutnya,
// jadi tidak mungkin ada celah atau tumpang tindih.
type TiersInput struct {
	Currency string `json:"currency"`
	Tiers    []struct {
		Min  int64 `json:"min_monthly_revenue"`
		Rate Rate  `json:"commission_rate"`
	} `json:"tiers"`
}

func (in TiersInput) Validate(currencies []string) (errs []string) {
	errs = checkCurrency(errs, in.Currency, currencies)
	if len(in.Tiers) == 0 || len(in.Tiers) > maxTiers || in.Tiers[0].Min != 0 {
		return append(errs, "Tier harus 1 sampai 10 baris dan dimulai dari pendapatan 0")
	}
	ordered, rates := true, true
	for i, t := range in.Tiers {
		rates = rates && t.Rate >= MinCommission && t.Rate <= MaxCommission && (i == 0 || t.Rate <= in.Tiers[i-1].Rate)
		ordered = ordered && (i == 0 || t.Min > in.Tiers[i-1].Min)
	}
	if !ordered {
		errs = append(errs, "Pendapatan minimum tiap tier harus lebih besar dari tier sebelumnya")
	}
	if !rates {
		errs = append(errs, "Komisi harus antara 10 dan 25 persen dan tidak boleh naik di tier berikutnya")
	}
	return errs
}

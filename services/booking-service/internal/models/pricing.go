package models

import (
	"slices"
	"time"
)

// PriceRule dari space-service: persen naik atau turun pada hari dan jam tertentu. Aturan pertama yang cocok menang.
type PriceRule struct {
	Days    []int `json:"days"`
	From    int   `json:"from"`
	To      int   `json:"to"`
	Percent int64 `json:"percent"`
}

type Pricing struct {
	PriceRules        []PriceRule `json:"price_rules"`
	LastMinutePercent int64       `json:"last_minute_percent"`
}

// Rent menjumlahkan harga tiap jam menurut waktu setempat ruangannya.
func (rules SpaceRules) Rent(start, end time.Time, loc *time.Location) (sum int64) {
	for t := start; t.Before(end); t = t.Add(time.Hour) {
		local := t.In(loc)
		price := rules.PricePerHour
		for _, r := range rules.PriceRules {
			if slices.Contains(r.Days, int(local.Weekday())) && local.Hour() >= r.From && local.Hour() < r.To {
				price += price * r.Percent / 100
				break
			}
		}
		sum += price
	}
	return sum
}

// LastMinute adalah diskon untuk sesi yang mulainya besok, paling lambat menurut tanggal setempat. Nol kalau tidak berlaku.
func (rules SpaceRules) LastMinute(start, now time.Time, loc *time.Location) Rate {
	y, m, d := now.In(loc).Date()
	if start.In(loc).Before(time.Date(y, m, d+2, 0, 0, 0, 0, loc)) {
		return Rate(rules.LastMinutePercent * 100)
	}
	return 0
}

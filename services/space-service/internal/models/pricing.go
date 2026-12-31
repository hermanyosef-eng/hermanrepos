package models

import "slices"

const maxPriceRules = 20

// PriceRule menaikkan atau menurunkan harga per jam pada hari dan jam tertentu. Aturan pertama yang cocok menang.
type PriceRule struct {
	Days    []int `json:"days"` // 0 Minggu sampai 6 Sabtu
	From    int   `json:"from"` // jam mulai
	To      int   `json:"to"`   // jam selesai, tidak termasuk
	Percent int   `json:"percent"`
}

type Pricing struct {
	PriceRules        []PriceRule `json:"price_rules"`
	LastMinutePercent int         `json:"last_minute_percent"`
}

func (p *Pricing) Validate() []string {
	if p.PriceRules == nil {
		p.PriceRules = []PriceRule{}
	}
	ok := len(p.PriceRules) <= maxPriceRules && p.LastMinutePercent >= 0 && p.LastMinutePercent <= 90
	for _, r := range p.PriceRules {
		ok = ok && len(r.Days) > 0 && len(r.Days) <= 7 && !slices.ContainsFunc(r.Days, func(d int) bool { return d < 0 || d > 6 }) &&
			r.From >= 0 && r.To <= 24 && r.From < r.To && r.Percent >= -90 && r.Percent <= 200 && r.Percent != 0
	}
	if ok {
		return nil
	}
	return []string{"Aturan harga tidak valid"}
}

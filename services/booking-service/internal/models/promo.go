package models

import (
	"slices"
	"time"
)

// PromoSpace adalah space tempat sebuah voucher publik berlaku, dari space-service.
type PromoSpace struct {
	ID        string `json:"id"`
	OwnerID   string `json:"provider_id"`
	Title     string `json:"title"`
	Slug      string `json:"slug"`
	City      string `json:"city"`
	ImageURL  string `json:"image_url"`
	Currency  string `json:"currency"`
	PriceFrom int64  `json:"price_from"`
	Rooms     []Room `json:"rooms,omitempty"`
}

// Promo adalah voucher seperti yang dilihat customer: tanpa pembuat, kuota terpakai, atau ID internal.
type Promo struct {
	Code        string       `json:"code"`
	Name        string       `json:"name"`
	Percent     Rate         `json:"discount_percent"`
	FreeItem    string       `json:"free_addon_name"`
	MaxDiscount *int64       `json:"max_discount_amount"`
	MinSpend    int64        `json:"min_transaction"`
	Currency    string       `json:"currency"`
	StartsAt    *time.Time   `json:"starts_at"`
	EndsAt      *time.Time   `json:"ends_at"`
	Description string       `json:"description"`
	Terms       string       `json:"terms"`
	ImageURL    string       `json:"image_url"`
	FundedBy    string       `json:"funded_by"`
	Remaining   *int32       `json:"remaining"` // nil berarti tanpa kuota
	Spaces      []PromoSpace `json:"spaces"`
	Windows     []VoucherWindow `json:"windows"`
	MinHours    int          `json:"min_hours"`
	RoomNames   []string     `json:"room_names"` // kosong berarti semua room
}

// PromoOf menyusun promo dari voucher dan space para pemiliknya. owners adalah owner tempat voucher ini berlaku.
func PromoOf(v Voucher, owners []string, spaces map[string][]PromoSpace) Promo {
	p := Promo{
		Code: v.Code, Name: v.Name, Percent: v.Percent, FreeItem: v.FreeAddonName, MaxDiscount: v.MaxDiscount, MinSpend: v.MinSpend, Currency: v.Currency,
		StartsAt: v.StartsAt, EndsAt: v.EndsAt, Description: v.Description, Terms: v.Terms, ImageURL: v.ImageURL,
		FundedBy: v.CreatedByRole, Spaces: []PromoSpace{}, RoomNames: []string{},
		Windows: append([]VoucherWindow{}, v.Windows...), MinHours: v.MinHours,
	}
	if v.UsageLimit != nil {
		left := max(*v.UsageLimit-v.UsedCount, 0)
		p.Remaining = &left
	}
	for _, owner := range owners {
		for _, s := range spaces[owner] {
			if s.Currency == v.Currency && (v.SpaceID == nil || *v.SpaceID == s.ID) {
				for _, r := range s.Rooms {
					if slices.Contains(v.RoomIDs, r.ID) {
						p.RoomNames = append(p.RoomNames, r.Name)
					}
				}
				s.Rooms = nil
				p.Spaces = append(p.Spaces, s)
			}
		}
	}
	return p
}

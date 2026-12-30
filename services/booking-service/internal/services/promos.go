package services

import (
	"context"
	"slices"
	"time"

	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
)

// promos melengkapi voucher dengan space tempat berlakunya. Voucher tanpa satu pun space yang tayang tidak disertakan.
func (s *Bookings) promos(ctx context.Context, list []models.Voucher) ([]models.Promo, error) {
	out := []models.Promo{}
	if len(list) == 0 {
		return out, nil
	}
	var platform []string
	for _, v := range list {
		if v.CreatedByRole == models.VoucherByAdmin {
			platform = append(platform, v.ID)
		}
	}
	owners, err := s.repo.ActivationOwners(ctx, platform)
	if err != nil {
		return nil, err
	}
	var all []string
	for _, v := range list {
		if v.CreatedByRole == models.VoucherByOwner {
			owners[v.ID] = []string{v.CreatedBy}
		}
		all = append(all, owners[v.ID]...)
	}
	spaces := map[string][]models.PromoSpace{}
	if joined := joinIDs(all); joined != "" {
		var cards []models.PromoSpace
		if _, err := s.get(ctx, s.cfg.SpaceServiceURL+"/internal/promo-spaces?owner_ids="+joined, &cards); err != nil {
			return nil, err
		}
		for _, c := range cards {
			spaces[c.OwnerID] = append(spaces[c.OwnerID], c)
		}
	}
	for _, v := range list {
		if p := models.PromoOf(v, owners[v.ID], spaces); len(p.Spaces) > 0 {
			out = append(out, p)
		}
	}
	return out, nil
}

// Promos adalah isi halaman Promo.
func (s *Bookings) Promos(ctx context.Context) ([]models.Promo, error) {
	list, err := s.repo.PublicVouchers(ctx, s.Currencies())
	if err != nil {
		return nil, err
	}
	return s.promos(ctx, list)
}

func (s *Bookings) Promo(ctx context.Context, code string) (models.Promo, error) {
	list, err := s.Promos(ctx)
	if err != nil {
		return models.Promo{}, err
	}
	code = models.CleanCode(code)
	i := slices.IndexFunc(list, func(p models.Promo) bool { return p.Code == code })
	if i < 0 {
		return models.Promo{}, repository.ErrVoucherNotFound
	}
	return list[i], nil
}

// SavedPromos adalah voucher simpanan customer. Dengan spaceID, hanya yang sedang bisa dipakai di space itu.
func (s *Bookings) SavedPromos(ctx context.Context, userID, spaceID string) ([]models.Promo, error) {
	list, err := s.repo.SavedVouchers(ctx, userID)
	if err != nil {
		return nil, err
	}
	out, err := s.promos(ctx, list)
	if err != nil || spaceID == "" {
		return out, err
	}
	now := time.Now()
	return slices.DeleteFunc(out, func(p models.Promo) bool {
		return p.StartsAt != nil && now.Before(*p.StartsAt) || !slices.ContainsFunc(p.Spaces, func(sp models.PromoSpace) bool { return sp.ID == spaceID })
	}), nil
}

func (s *Bookings) SavePromo(ctx context.Context, userID, code string) error {
	return s.repo.SaveForUser(ctx, userID, models.CleanCode(code))
}

func (s *Bookings) UnsavePromo(ctx context.Context, userID, code string) error {
	return s.repo.Unsave(ctx, userID, models.CleanCode(code))
}

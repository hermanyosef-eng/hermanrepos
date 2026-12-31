package services

import (
	"context"
	"slices"
	"strings"

	"lockinspace/booking-service/internal/models"
)

// InvalidInput berisi semua isian formulir yang salah.
type InvalidInput []string

func (InvalidInput) Error() string { return "isian tidak valid" }

// Currencies adalah mata uang yang dilayani deployment ini, dimulai dari mata uangnya sendiri.
func (s *Bookings) Currencies() (out []string) {
	for _, c := range s.cfg.Region.Enabled() {
		out = append(out, c.Currency)
	}
	return out
}

func (s *Bookings) Vouchers(ctx context.Context, role, userID string) ([]models.Voucher, error) {
	return s.repo.Vouchers(ctx, role, userID)
}

func (s *Bookings) Voucher(ctx context.Context, role, userID, id string) (models.Voucher, error) {
	return s.repo.Voucher(ctx, role, userID, id)
}

// SaveVoucher membuat voucher baru kalau id kosong. Voucher admin berlaku lintas space, sedangkan owner hanya boleh
// memilih space miliknya sendiri.
func (s *Bookings) SaveVoucher(ctx context.Context, role, userID, id string, in models.VoucherInput) (models.Voucher, error) {
	errs := in.Normalize(s.Currencies())
	if role == models.VoucherByAdmin {
		in.SpaceID = nil
	} else if in.SpaceID != nil {
		spaces, err := s.spacesByOwner(ctx, userID)
		if err != nil {
			return models.Voucher{}, err
		}
		if !slices.ContainsFunc(spaces, func(sp models.SpaceSummary) bool { return sp.ID == *in.SpaceID }) {
			errs = append(errs, "Space ini tidak ada di akunmu")
		}
	}
	// Item gratis harus ditawarkan space voucher ini dan bisa dipesan lewat sistem.
	in.FreeAddonName = ""
	if len(errs) == 0 && in.FreeAddonID != nil {
		space, err := s.fetchSpaceFor(ctx, *in.SpaceID, true)
		if err != nil {
			return models.Voucher{}, err
		}
		i := slices.IndexFunc(space.Addons, func(a models.SpaceAddon) bool { return a.ID == *in.FreeAddonID && !a.PayAtVenue })
		if i < 0 {
			errs = append(errs, "Item gratis tidak ditawarkan di space ini")
		} else {
			in.FreeAddonName = space.Addons[i].Name
		}
	}
	// Room yang dipilih harus milik space voucher ini.
	if len(errs) == 0 && len(in.RoomIDs) > 0 {
		space, err := s.fetchSpaceFor(ctx, *in.SpaceID, true)
		if err != nil {
			return models.Voucher{}, err
		}
		for _, id := range in.RoomIDs {
			if !slices.ContainsFunc(space.Rooms, func(r models.Room) bool { return strings.EqualFold(r.ID, id) }) {
				errs = append(errs, "Room harus berada di space yang dipilih")
				break
			}
		}
	}
	// Diskon platform yang dipajang ke semua orang dibiayai LockinSpace, jadi harus punya batas.
	if in.IsPublic && role == models.VoucherByAdmin && (in.UsageLimit == nil || in.EndsAt == nil) {
		errs = append(errs, "Voucher platform yang publik wajib punya kuota dan tanggal berakhir")
	}
	// Teks milik owner dibaca semua orang, jadi aturan kontaknya sama dengan deskripsi space.
	if role == models.VoucherByOwner && (models.HasContact(in.Name) || models.HasContact(in.Description) || models.HasContact(in.Terms)) {
		errs = append(errs, "Nomor telepon, email, dan link chat tidak boleh ada di voucher")
	}
	if len(errs) > 0 {
		return models.Voucher{}, InvalidInput(errs)
	}
	return s.repo.SaveVoucher(ctx, role, userID, id, in)
}

func (s *Bookings) DeleteVoucher(ctx context.Context, role, userID, id string) error {
	return s.repo.DeleteVoucher(ctx, role, userID, id)
}

func (s *Bookings) PlatformVouchers(ctx context.Context, ownerID string) ([]models.Voucher, error) {
	return s.repo.PlatformVouchers(ctx, ownerID, s.Currencies())
}

func (s *Bookings) ActivateVoucher(ctx context.Context, ownerID, id string, on bool) error {
	return s.repo.ActivateVoucher(ctx, ownerID, id, on, s.Currencies())
}

// VoucherPreview adalah jawaban POST /vouchers/validate. Harga akhirnya tetap dihitung ulang saat booking dibuat.
type VoucherPreview struct {
	Code           string `json:"code"`
	DiscountAmount int64  `json:"discount_amount"`
	Currency       string `json:"currency"`
	FreeItem       string `json:"free_item,omitempty"`
}

// ValidateVoucher memeriksa kode untuk satu space. subtotal dari client hanya dipakai untuk pratinjau diskon.
func (s *Bookings) ValidateVoucher(ctx context.Context, code, spaceID string, subtotal int64) (VoucherPreview, error) {
	space, err := s.fetchSpace(ctx, spaceID)
	if err != nil {
		return VoucherPreview{}, err
	}
	in := models.PriceInput{OwnerID: space.OwnerID, SpaceID: space.ID, Currency: space.Currency, Subtotal: subtotal, VoucherCode: models.CleanCode(code), Offered: space.Addons}
	if in.VoucherCode == "" {
		return VoucherPreview{}, models.ErrVoucherUnknown
	}
	in.Fees.Admin = 1 // Hanya diskonnya yang dipakai; total nol diperiksa saat menghitung harga sebenarnya.
	p, err := s.repo.Quote(ctx, in)
	out := VoucherPreview{Code: in.VoucherCode, DiscountAmount: p.DiscountAmount, Currency: space.Currency}
	for _, l := range p.Addons { // Tanpa pesanan item, yang ada hanya hadiah voucher.
		out.FreeItem = l.Name
	}
	return out, err
}

// Tiers mengelompokkan tier per mata uang yang dilayani.
func (s *Bookings) Tiers(ctx context.Context) ([]models.CommissionTier, error) {
	out := []models.CommissionTier{}
	for _, currency := range s.Currencies() {
		tiers, err := s.repo.Tiers(ctx, currency)
		if err != nil {
			return nil, err
		}
		out = append(out, tiers...)
	}
	return out, nil
}

func (s *Bookings) SaveTiers(ctx context.Context, in models.TiersInput) ([]models.CommissionTier, error) {
	if errs := in.Validate(s.Currencies()); len(errs) > 0 {
		return nil, InvalidInput(errs)
	}
	if err := s.repo.SaveTiers(ctx, in); err != nil {
		return nil, err
	}
	return s.Tiers(ctx)
}

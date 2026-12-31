package models

import (
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	VoucherByAdmin = "admin"      // disubsidi platform
	VoucherByOwner = "spaceowner" // memotong pendapatan owner
)

// VoucherError adalah alasan voucher ditolak. Code diterjemahkan frontend.
type VoucherError struct{ Code, Msg string }

func (e VoucherError) Error() string { return e.Msg }

var (
	ErrVoucherUnknown = VoucherError{"VOUCHER_INVALID", "Kode voucher tidak berlaku untuk space ini"}
	ErrVoucherExpired = VoucherError{"VOUCHER_EXPIRED", "Voucher ini belum mulai atau sudah berakhir"}
	ErrVoucherUsedUp  = VoucherError{"VOUCHER_USED_UP", "Kuota voucher ini sudah habis"}
	ErrVoucherMinimum = VoucherError{"VOUCHER_MINIMUM", "Harga sewa belum mencapai minimum transaksi voucher ini"}
	ErrVoucherZero    = VoucherError{"VOUCHER_ZERO", "Voucher ini membuat total bayar menjadi nol, jadi tidak bisa dipakai di booking ini"}
)

// VoucherInput adalah isi formulir voucher. Pembuat dan used_count tidak bisa dikirim.
type VoucherInput struct {
	Code        string     `json:"code"`
	Name        string     `json:"name"`
	Percent     Rate       `json:"discount_percent"`
	MaxDiscount *int64     `json:"max_discount_amount"`
	MinSpend    int64      `json:"min_transaction"`
	Currency    string     `json:"currency"`
	UsageLimit  *int32     `json:"usage_limit"`
	SpaceID     *string    `json:"space_id"` // nil berarti semua space owner; selalu nil untuk voucher admin
	StartsAt    *time.Time `json:"starts_at"`
	EndsAt      *time.Time `json:"ends_at"`
	IsActive    *bool      `json:"is_active"`

	// Isian halaman Promo. IsPublic menampilkan kodenya ke siapa saja.
	IsPublic    bool   `json:"is_public"`
	Description string `json:"description"`
	Terms       string `json:"terms"`
	ImageURL    string `json:"image_url"`

	// FreeAddonID: item yang diberikan gratis, ditanggung pemilik space. Namanya diisi server.
	FreeAddonID   *string `json:"free_addon_id"`
	FreeAddonName string  `json:"free_addon_name"`

	VoucherRules
}

type Voucher struct {
	ID string `json:"id"`
	VoucherInput
	CreatedByRole string    `json:"created_by_role"`
	CreatedBy     string    `json:"-"`
	UsedCount     int32     `json:"used_count"`
	CreatedAt     time.Time `json:"created_at"`

	// Activations adalah jumlah owner yang memakai voucher platform ini, dan Activated berarti pemanggilnya salah satunya.
	Activations int64 `json:"activations"`
	Activated   bool  `json:"activated"`
}

var voucherCode = regexp.MustCompile(`^[A-Z0-9_-]{3,32}$`)

// CleanCode menyamakan penulisan kode, karena customer sering mengetiknya dengan huruf kecil atau spasi.
func CleanCode(code string) string { return strings.ToUpper(strings.TrimSpace(code)) }

func checkCurrency(errs []string, currency string, allowed []string) []string {
	if !slices.Contains(allowed, currency) {
		errs = append(errs, "Mata uang ini tidak dilayani di sini")
	}
	return errs
}

// Normalize merapikan isian lalu mengembalikan semua kesalahannya. currencies dimulai dari mata uang deployment ini.
func (in *VoucherInput) Normalize(currencies []string) (errs []string) {
	in.Code, in.Name = CleanCode(in.Code), strings.TrimSpace(in.Name)
	if in.Currency == "" {
		in.Currency = currencies[0]
	}
	if in.IsActive == nil {
		active := true
		in.IsActive = &active
	}
	if in.SpaceID != nil && *in.SpaceID == "" {
		in.SpaceID = nil
	}
	errs = checkCurrency(errs, in.Currency, currencies)
	errs = in.VoucherRules.normalize(errs)
	if in.SpaceID == nil { // room hanya bisa dipilih untuk satu space
		in.RoomIDs = []string{}
	}
	in.Description, in.Terms, in.ImageURL = strings.TrimSpace(in.Description), strings.TrimSpace(in.Terms), strings.TrimSpace(in.ImageURL)
	if utf8.RuneCountInString(in.Description) > 1000 || utf8.RuneCountInString(in.Terms) > 1000 {
		errs = append(errs, "Deskripsi serta syarat dan ketentuan maksimal 1000 karakter")
	}
	if in.ImageURL != "" && (len(in.ImageURL) > 500 || !strings.HasPrefix(in.ImageURL, "https://") && !strings.HasPrefix(in.ImageURL, "http://")) {
		errs = append(errs, "Alamat gambar tidak valid")
	}
	if !voucherCode.MatchString(in.Code) {
		errs = append(errs, "Kode voucher harus 3 sampai 32 karakter: huruf, angka, strip, atau garis bawah")
	}
	if in.Name == "" || utf8.RuneCountInString(in.Name) > 120 {
		errs = append(errs, "Nama voucher wajib diisi, maksimal 120 karakter")
	}
	if in.FreeAddonID != nil && *in.FreeAddonID == "" {
		in.FreeAddonID = nil
	}
	if in.FreeAddonID != nil && in.SpaceID == nil {
		errs = append(errs, "Item gratis hanya untuk voucher satu space")
	}
	if in.Percent < 0 || in.Percent > 10000 || in.Percent == 0 && in.FreeAddonID == nil {
		errs = append(errs, "Diskon harus lebih dari 0 dan paling besar 100 persen")
	}
	if in.MaxDiscount != nil && *in.MaxDiscount <= 0 {
		errs = append(errs, "Batas diskon harus lebih dari 0")
	}
	if in.MinSpend < 0 {
		errs = append(errs, "Minimum transaksi tidak boleh negatif")
	}
	if in.UsageLimit != nil && *in.UsageLimit <= 0 {
		errs = append(errs, "Kuota harus lebih dari 0")
	}
	if in.StartsAt != nil && in.EndsAt != nil && !in.EndsAt.After(*in.StartsAt) {
		errs = append(errs, "Waktu berakhir harus setelah waktu mulai")
	}
	return errs
}

// Check menentukan apakah voucher boleh dipakai untuk booking ini. Activated sudah berisi pilihan pemilik space-nya.
// Voucher nonaktif dan voucher milik orang lain dijawab sama dengan kode yang tidak ada.
func (v Voucher) Check(in PriceInput, now time.Time) error {
	mine := v.CreatedByRole == VoucherByAdmin && v.Activated ||
		v.CreatedByRole == VoucherByOwner && v.CreatedBy == in.OwnerID && (v.SpaceID == nil || *v.SpaceID == in.SpaceID)
	switch {
	case !mine || !*v.IsActive || v.Currency != in.Currency:
		return ErrVoucherUnknown
	case v.StartsAt != nil && now.Before(*v.StartsAt), v.EndsAt != nil && !now.Before(*v.EndsAt):
		return ErrVoucherExpired
	case v.UsageLimit != nil && v.UsedCount >= *v.UsageLimit:
		return ErrVoucherUsedUp
	case in.Subtotal < v.MinSpend:
		return ErrVoucherMinimum
	}
	// Jadwal kosong: hanya kodenya yang ditanyakan (POST /vouchers/validate).
	if in.Schedule.Start.IsZero() {
		return nil
	}
	return v.Allows(in.Schedule)
}

// Discount tidak pernah melebihi batas voucher maupun subtotal.
func (v Voucher) Discount(subtotal int64) int64 {
	d := min(v.Percent.Of(subtotal), subtotal)
	if v.MaxDiscount != nil {
		d = min(d, *v.MaxDiscount)
	}
	return d
}

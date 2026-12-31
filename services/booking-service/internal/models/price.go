package models

import (
	"errors"
	"math"
	"strconv"
	"strings"
)

// Rate adalah persentase dalam seperseratus persen (2500 = 25%), supaya uang tidak pernah dihitung dengan pecahan float.
// Di JSON ditulis sebagai persen: 25 atau 12.5.
type Rate int64

// Fraction mengubah pecahan dari region.go menjadi Rate: 0.11 menjadi 11%.
func Fraction(f float64) Rate { return Rate(math.Round(f * 10000)) }

// Of menghitung bagian dari amount, dibulatkan ke satuan utuh terdekat.
func (r Rate) Of(amount int64) int64 { return (amount*int64(r) + 5000) / 10000 }

func (r Rate) String() string { return strconv.FormatFloat(float64(r)/100, 'f', -1, 64) }

func (r Rate) MarshalJSON() ([]byte, error) { return []byte(r.String()), nil }

func (r *Rate) UnmarshalJSON(raw []byte) error {
	f, err := strconv.ParseFloat(strings.TrimSpace(string(raw)), 64)
	if err != nil || !(math.Abs(f) <= 1000) {
		return errors.New("persentase tidak valid")
	}
	n := math.Round(f * 100)
	if math.Abs(f*100-n) > 1e-6 {
		return errors.New("persentase paling banyak dua angka di belakang koma")
	}
	*r = Rate(n)
	return nil
}

// Price adalah rincian uang satu booking. Komisi dan pendapatan owner tidak dikirim ke customer.
type Price struct {
	SubtotalAmount  int64   `json:"subtotal_amount"`
	DiscountAmount  int64   `json:"discount_amount"`
	AdminFeeAmount  int64   `json:"admin_fee_amount"`
	TaxRate         Rate    `json:"tax_rate"`
	TaxAmount       int64   `json:"tax_amount"`
	TotalPaidAmount int64   `json:"total_paid_amount"`
	CardFeeAmount   int64   `json:"card_fee_amount"` // hanya untuk kartu kredit
	AddonAmount     int64   `json:"addon_amount"`    // item tambahan; tidak dipotong voucher
	Addons          []AddonLine `json:"addons,omitempty"`
	LastMinute      bool        `json:"last_minute,omitempty"`
	VoucherCode     *string `json:"voucher_code"`

	VoucherID        *string `json:"-"`
	VoucherFundedBy  *string `json:"-"`
	CommissionRate   Rate    `json:"-"`
	CommissionAmount int64   `json:"-"`
	OwnerNetAmount   int64   `json:"-"`
}

// Fees adalah biaya yang ditanggung customer di negara space-nya.
type Fees struct {
	Admin int64
	Tax   Rate
}

// PriceInput adalah semua yang menentukan harga selain isi database (voucher, tier komisi, dan pendapatan owner).
type PriceInput struct {
	OwnerID, SpaceID, Currency string
	Subtotal                   int64
	Addons                     []AddonLine
	Offered                    []SpaceAddon // daftar item space, untuk item hadiah voucher
	LastMinute                 Rate         // nol kalau sesinya bukan besok
	Fees                       Fees
	VoucherCode                string // kosong berarti tanpa voucher
	Method                     string // Method*; kosong berarti dipilih di halaman payment gateway
	Schedule                   Schedule
}

// Calculate menghitung semua angka dari subtotal. v nil berarti tanpa voucher; voucher-nya sudah lolos Voucher.Check.
// Voucher hanya memotong sewa. Pajak dan komisi dihitung dari sewa setelah diskon ditambah item tambahan, di luar biaya admin.
func Calculate(subtotal, addons int64, fees Fees, commission Rate, v *Voucher) Price {
	p := Price{SubtotalAmount: subtotal, AddonAmount: addons, AdminFeeAmount: fees.Admin, TaxRate: fees.Tax, CommissionRate: commission}
	ownerGross := subtotal + addons
	if v != nil {
		p.DiscountAmount = v.Discount(subtotal)
		p.VoucherID, p.VoucherCode, p.VoucherFundedBy = &v.ID, &v.Code, &v.CreatedByRole
		if v.CreatedByRole == VoucherByOwner { // Diskon dari admin ditanggung platform, jadi pendapatan owner tetap utuh.
			ownerGross -= p.DiscountAmount
		}
	}
	p.TaxAmount = fees.Tax.Of(subtotal - p.DiscountAmount + addons)
	p.TotalPaidAmount = subtotal - p.DiscountAmount + addons + p.AdminFeeAmount + p.TaxAmount
	p.CommissionAmount = commission.Of(ownerGross)
	p.OwnerNetAmount = ownerGross - p.CommissionAmount
	return p
}

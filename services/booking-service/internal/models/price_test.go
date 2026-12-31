package models

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/booking-service/internal/config"
)

func ptr[T any](v T) *T { return &v }

func voucher(role string, percent Rate) *Voucher {
	return &Voucher{ID: "v1", CreatedByRole: role, CreatedBy: "owner", Activated: role == VoucherByAdmin,
		VoucherInput: VoucherInput{Code: "HEMAT20", Percent: percent, Currency: "IDR", IsActive: ptr(true)}}
}

var rupiah = Fees{Admin: 5000, Tax: 1100}

func TestVoucherAdminTidakMengurangiPendapatanOwner(t *testing.T) {
	plain, p := Calculate(1_000_000, 0, rupiah, 2000, nil), Calculate(1_000_000, 0, rupiah, 2000, voucher(VoucherByAdmin, 2000))
	assert.EqualValues(t, 200_000, p.DiscountAmount)
	assert.EqualValues(t, 800_000+5_000+88_000, p.TotalPaidAmount)
	assert.Less(t, p.TotalPaidAmount, plain.TotalPaidAmount)
	assert.EqualValues(t, 800_000, p.OwnerNetAmount)
	assert.Equal(t, plain.OwnerNetAmount, p.OwnerNetAmount)
	assert.Equal(t, plain.CommissionAmount, p.CommissionAmount)
}

func TestVoucherOwnerMengurangiDasarKomisi(t *testing.T) {
	p := Calculate(1_000_000, 0, rupiah, 2000, voucher(VoucherByOwner, 2000))
	assert.EqualValues(t, 160_000, p.CommissionAmount, "20% dari 800.000")
	assert.EqualValues(t, 640_000, p.OwnerNetAmount)
	assert.EqualValues(t, 893_000, p.TotalPaidAmount, "customer membayar sama seperti dengan voucher admin")
}

func TestBiayaAdminPerNegara(t *testing.T) {
	for code, want := range map[string]struct{ fee, tax, total int64 }{"ID": {5000, 1100, 116_000}, "AU": {2, 1000, 110_002}, "JP": {200, 1000, 110_200}} {
		c, ok := config.CountryByCode(code)
		require.True(t, ok)
		p := Calculate(100_000, 0, Fees{c.CustomerAdminFee, Fraction(c.TaxRate)}, MaxCommission, nil)
		assert.Equal(t, want.fee, p.AdminFeeAmount, code)
		assert.EqualValues(t, want.tax, p.TaxRate, code)
		assert.Equal(t, want.total, p.TotalPaidAmount, code)
	}
}

// Angkanya selalu cocok satu sama lain, juga saat ada pembulatan.
func TestRincianSelaluSeimbang(t *testing.T) {
	for subtotal := int64(1); subtotal < 3000; subtotal += 7 {
		for _, v := range []*Voucher{nil, voucher(VoucherByAdmin, 3333), voucher(VoucherByOwner, 3333), voucher(VoucherByOwner, 10000)} {
			p := Calculate(subtotal, 0, Fees{2, 1000}, 1500, v)
			gross := subtotal
			if v != nil && v.CreatedByRole == VoucherByOwner {
				gross -= p.DiscountAmount
			}
			assert.Equal(t, gross, p.CommissionAmount+p.OwnerNetAmount)
			assert.Equal(t, subtotal-p.DiscountAmount+p.AdminFeeAmount+p.TaxAmount, p.TotalPaidAmount)
			assert.GreaterOrEqual(t, p.OwnerNetAmount, int64(0))
		}
	}
}

func TestDiskonDibatasi(t *testing.T) {
	v := voucher(VoucherByAdmin, 5000)
	v.MaxDiscount = ptr[int64](30_000)
	assert.EqualValues(t, 30_000, v.Discount(100_000))
	assert.EqualValues(t, 20_000, v.Discount(40_000))
	assert.EqualValues(t, 1, voucher(VoucherByAdmin, 10000).Discount(1))
}

var idTiers = []CommissionTier{{Min: 0, Rate: 2500}, {Min: 10_000_000, Rate: 2000}, {Min: 50_000_000, Rate: 1500}, {Min: 100_000_000, Rate: 1000}}

func TestKomisiMengikutiPendapatan(t *testing.T) {
	for revenue, want := range map[int64]Rate{0: 2500, 9_999_999: 2500, 10_000_000: 2000, 49_999_999: 2000, 50_000_000: 1500, 100_000_000: 1000, 9e12: 1000} {
		assert.Equal(t, want, RateFor(idTiers, revenue), revenue)
	}
	assert.Equal(t, MaxCommission, RateFor(nil, 1e9), "tabel kosong")

	s := StatusIn("IDR", idTiers, 20_000_000)
	assert.Equal(t, Rate(2000), s.Rate)
	assert.EqualValues(t, 10_000_000, s.Min)
	assert.EqualValues(t, 50_000_000, s.Next.Min)
	assert.Nil(t, StatusIn("IDR", idTiers, 100_000_000).Next)
}

func TestVoucherDitolak(t *testing.T) {
	now := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	in := PriceInput{OwnerID: "owner", SpaceID: "s1", Currency: "IDR", Subtotal: 100_000}
	for name, tc := range map[string]struct {
		role   string
		change func(*Voucher, *PriceInput)
		want   error
	}{
		"admin berlaku":              {VoucherByAdmin, func(*Voucher, *PriceInput) {}, nil},
		"owner berlaku":              {VoucherByOwner, func(*Voucher, *PriceInput) {}, nil},
		"belum diaktifkan owner":     {VoucherByAdmin, func(v *Voucher, _ *PriceInput) { v.Activated = false }, ErrVoucherUnknown},
		"space milik owner lain":     {VoucherByOwner, func(_ *Voucher, in *PriceInput) { in.OwnerID = "lain" }, ErrVoucherUnknown},
		"khusus space lain":          {VoucherByOwner, func(v *Voucher, _ *PriceInput) { v.SpaceID = ptr("s2") }, ErrVoucherUnknown},
		"khusus space ini":           {VoucherByOwner, func(v *Voucher, _ *PriceInput) { v.SpaceID = ptr("s1") }, nil},
		"nonaktif":                   {VoucherByOwner, func(v *Voucher, _ *PriceInput) { v.IsActive = ptr(false) }, ErrVoucherUnknown},
		"mata uang lain":             {VoucherByAdmin, func(_ *Voucher, in *PriceInput) { in.Currency = "AUD" }, ErrVoucherUnknown},
		"belum mulai":                {VoucherByOwner, func(v *Voucher, _ *PriceInput) { v.StartsAt = ptr(now.Add(time.Second)) }, ErrVoucherExpired},
		"berakhir tepat sekarang":    {VoucherByOwner, func(v *Voucher, _ *PriceInput) { v.EndsAt = &now }, ErrVoucherExpired},
		"kuota habis":                {VoucherByOwner, func(v *Voucher, _ *PriceInput) { v.UsageLimit, v.UsedCount = ptr[int32](3), 3 }, ErrVoucherUsedUp},
		"kuota tersisa":              {VoucherByOwner, func(v *Voucher, _ *PriceInput) { v.UsageLimit, v.UsedCount = ptr[int32](3), 2 }, nil},
		"di bawah minimum transaksi": {VoucherByOwner, func(v *Voucher, _ *PriceInput) { v.MinSpend = 100_001 }, ErrVoucherMinimum},
	} {
		t.Run(name, func(t *testing.T) {
			v, in := voucher(tc.role, 2000), in
			tc.change(v, &in)
			assert.Equal(t, tc.want, v.Check(in, now))
		})
	}
}

func TestIsianVoucher(t *testing.T) {
	ok := VoucherInput{Code: " hemat20 ", Name: "Hemat", Percent: 2000}
	assert.Empty(t, ok.Normalize([]string{"IDR"}))
	assert.Equal(t, []any{"HEMAT20", "IDR", true}, []any{ok.Code, ok.Currency, *ok.IsActive})

	now := time.Now()
	bad := VoucherInput{Code: "a b", Percent: 10001, MaxDiscount: ptr[int64](0), MinSpend: -1, UsageLimit: ptr[int32](0), Currency: "AUD", StartsAt: &now, EndsAt: &now}
	assert.Len(t, bad.Normalize([]string{"IDR"}), 8)
}

func TestIsianTier(t *testing.T) {
	check := func(raw string) []string {
		var in TiersInput
		require.NoError(t, json.Unmarshal([]byte(`{"currency":"IDR","tiers":`+raw+`}`), &in))
		return in.Validate([]string{"IDR"})
	}
	assert.Empty(t, check(`[{"min_monthly_revenue":0,"commission_rate":25},{"min_monthly_revenue":5,"commission_rate":12.5}]`))
	for _, raw := range []string{`[]`, `[{"min_monthly_revenue":1,"commission_rate":25}]`,
		`[{"min_monthly_revenue":0,"commission_rate":26}]`, `[{"min_monthly_revenue":0,"commission_rate":9.99}]`,
		`[{"min_monthly_revenue":0,"commission_rate":20},{"min_monthly_revenue":0,"commission_rate":15}]`,
		`[{"min_monthly_revenue":0,"commission_rate":15},{"min_monthly_revenue":9,"commission_rate":20}]`} {
		assert.Len(t, check(raw), 1, raw)
	}
}

func TestRateJSON(t *testing.T) {
	raw, err := json.Marshal([]Rate{2500, 1250, 1})
	require.NoError(t, err)
	assert.Equal(t, `[25,12.5,0.01]`, string(raw))
	var r Rate
	for _, bad := range []string{`12.345`, `"25"`, `1e9`} {
		assert.Error(t, json.Unmarshal([]byte(`{"r":`+bad+`}`), &struct{ R *Rate }{&r}), bad)
	}
}

// Customer tidak boleh melihat komisi dan pendapatan owner lewat /bookings/me.
func TestBookingJSONTanpaKomisi(t *testing.T) {
	raw, err := json.Marshal(Booking{Price: Calculate(100, 0, rupiah, 2500, voucher(VoucherByOwner, 1000)), OwnerID: "owner"})
	require.NoError(t, err)
	assert.Contains(t, string(raw), `"voucher_code":"HEMAT20"`)
	for _, secret := range []string{"commission", "owner", "funded"} {
		assert.NotContains(t, string(raw), secret)
	}
}

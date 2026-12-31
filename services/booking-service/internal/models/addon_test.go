package models

import (
	"testing"
	"time"
)

var menu = []SpaceAddon{
	{ID: "amp", Name: "Ampli", Type: "rent", Unit: "per_hour", Currency: "IDR", Price: 20_000},
	{ID: "kopi", Name: "Kopi", Type: "buy", Unit: "per_item", Currency: "IDR", Price: 15_000},
	{ID: "resto", Name: "Nasi goreng", Type: "buy", Unit: "per_item", Currency: "IDR", Price: 30_000, PayAtVenue: true},
}

func TestAddonPrice(t *testing.T) {
	lines, err := AddonLines(menu, []AddonChoice{{"amp", 1}, {"kopi", 2}}, "IDR", 3)
	if err != nil || AddonTotal(lines) != 90_000 {
		t.Fatalf("total add-on = %d, %v", AddonTotal(lines), err)
	}
	for _, bad := range [][]AddonChoice{{{"resto", 1}}, {{"tidak-ada", 1}}, {{"kopi", 1}, {"kopi", 1}}, {{"kopi", 0}}} {
		if _, err := AddonLines(menu, bad, "IDR", 3); err == nil {
			t.Errorf("pesanan %v seharusnya ditolak", bad)
		}
	}
	// Voucher hanya memotong sewa; pajak dan komisi dari sewa ditambah add-on.
	v := &Voucher{VoucherInput: VoucherInput{Percent: 2000}, CreatedByRole: VoucherByOwner}
	p := Calculate(400_000, 90_000, Fees{Admin: 5000, Tax: 1100}, 2000, v)
	if p.DiscountAmount != 80_000 || p.TaxAmount != 45_100 || p.TotalPaidAmount != 460_100 || p.CommissionAmount != 82_000 || p.OwnerNetAmount != 328_000 {
		t.Fatalf("harga = %+v", p)
	}
	free, err := FreeLine(lines, menu, "kopi", "IDR")
	if err != nil || AddonTotal(free) != 75_000 {
		t.Fatalf("satu kopi gratis, total = %d, %v", AddonTotal(free), err)
	}
	// Denda pembatalan terlambat juga kena add-on.
	start := time.Now().Add(48 * time.Hour)
	b := Booking{Status: StatusConfirmed, StartTime: start, OriginalStartAt: start, Timezone: "Asia/Jakarta", Policy: Policy{CancelFreeDaysBefore: 7, LateCancelPenaltyPercent: 5000}, Price: p}
	s, err := b.Settle(time.Now())
	if err != nil || s.PenaltyAmount != 205_000 || s.RefundAmount != 250_100 {
		t.Fatalf("pembatalan = %+v, %v", s, err)
	}
}

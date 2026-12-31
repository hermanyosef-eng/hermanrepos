package models

import (
	"testing"
	"time"
)

func TestNewCharge(t *testing.T) {
	b := Booking{ID: "b", Currency: "IDR", Price: Price{TaxRate: 1100}, Status: StatusCheckedIn, EndTime: time.Now().Add(time.Hour)}
	b.CommissionRate = 2000
	lines := []AddonLine{{Amount: 30_000, Quantity: 2}, {Amount: 20_000, Quantity: 1}}
	c := NewCharge(b, ChargeAddon, 0, lines, MethodQRIS)
	if c.AddonAmount != 50_000 || c.TaxAmount != 5_500 || c.Total != 55_500 || c.Commission != 10_000 || c.OwnerNet != 40_000 {
		t.Fatalf("tagihan = %+v", c)
	}
	if card := NewCharge(b, ChargeAddon, 0, lines, MethodCard); card.Total != 55_500+1_110 {
		t.Fatalf("biaya kartu = %+v", card)
	}
	if !b.CanOrder(time.Now()) || b.CanOrder(time.Now().Add(31*time.Minute)) {
		t.Fatal("pesanan ditutup 30 menit sebelum selesai")
	}
}

package models

import (
	"testing"
	"time"
)

func TestPackage(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	weekdays := PackageTerms{Days: []int{1, 2, 3, 4, 5}, FromHour: 9, ToHour: 17}
	monday := time.Date(2027, 1, 4, 15, 0, 0, 0, loc)
	if !weekdays.Allows(monday, monday.Add(2*time.Hour), loc) || weekdays.Allows(monday, monday.Add(3*time.Hour), loc) {
		t.Fatal("sesi harus selesai sebelum jam paket berakhir")
	}
	p := Purchase{HoursTotal: 10, HoursUsed: 4, BlockedHours: 2, Price: 1_000_000, TaxAmount: 110_000, Commission: 1000}
	if refund, net := p.Close(true); refund != 222_000 || net != 360_000 {
		t.Fatalf("tutup = %d %d", refund, net)
	}
	if refund, net := p.Close(false); refund != 666_000 || net != 0 {
		t.Fatalf("ruangan tutup = %d %d", refund, net)
	}
}

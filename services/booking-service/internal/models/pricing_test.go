package models

import (
	"testing"
	"time"
)

func TestRentAndLastMinute(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	room := SpaceRules{PricePerHour: 100_000, Pricing: Pricing{LastMinutePercent: 20, PriceRules: []PriceRule{
		{Days: []int{6, 0}, From: 0, To: 24, Percent: 50}, {Days: []int{1, 2, 3, 4, 5, 6}, From: 17, To: 21, Percent: 20},
	}}}
	// Jumat 1 Januari 2027: 16.00 biasa, 17.00 dan 18.00 jam ramai.
	friday := time.Date(2027, 1, 1, 16, 0, 0, 0, loc)
	if got := room.Rent(friday, friday.Add(3*time.Hour), loc); got != 340_000 {
		t.Fatalf("jumat sore = %d", got)
	}
	// Sabtu: aturan akhir pekan lebih atas, jadi menang atas jam ramai.
	saturday := friday.AddDate(0, 0, 1).Add(time.Hour)
	if got := room.Rent(saturday, saturday.Add(time.Hour), loc); got != 150_000 {
		t.Fatalf("sabtu = %d", got)
	}
	now := time.Date(2026, 12, 31, 10, 0, 0, 0, loc)
	if room.LastMinute(friday, now, loc) != 2000 || room.LastMinute(saturday, now, loc) != 0 {
		t.Fatal("diskon last-minute hanya untuk sesi besok")
	}
}

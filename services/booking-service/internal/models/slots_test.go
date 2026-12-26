package models

import (
	"testing"
	"time"
)

func TestSlots(t *testing.T) {
	wib, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}
	// 2030-01-07 adalah hari Senin.
	at := func(day, h, m int) time.Time { return time.Date(2030, 1, day, h, m, 0, 0, wib) }
	rules := SpaceRules{Timezone: "Asia/Jakarta", OperatingHours: []OperatingHours{
		{1, "08:30", "12:30"}, // Senin; Selasa tutup
		{3, "20:00", "24:00"}, // Rabu menyambung ke Kamis
		{4, "00:00", "02:00"},
	}}

	busy := []Slot{{at(7, 10, 30), at(7, 11, 30)}}
	got := rules.Slots(at(7, 0, 0), 1, busy, at(6, 23, 59))
	want := []string{"", "", ReasonBooked, ""}
	if len(got) != len(want) {
		t.Fatalf("jumlah slot %d, harus %d", len(got), len(want))
	}
	for i, s := range got {
		if s.Reason != want[i] || s.Available != (want[i] == "") {
			t.Errorf("slot %s: %q, harus %q", s.StartTime.Format("15:04"), s.Reason, want[i])
		}
	}
	for _, s := range rules.Slots(at(7, 0, 0), 1, nil, at(7, 0, 1)) {
		if s.Reason != ReasonPast {
			t.Errorf("hari ini tidak bisa dibooking, slot %s mendapat %q", s.StartTime.Format("15:04"), s.Reason)
		}
	}
	if s := rules.Slots(at(7, 0, 0), 2, nil, at(1, 0, 0)); s[3].Reason != ReasonClosed {
		t.Errorf("11:30 + 2 jam melewati jam tutup, dapat %q", s[3].Reason)
	}
	if s := rules.Slots(at(8, 0, 0), 1, nil, at(1, 0, 0)); len(s) != 0 {
		t.Errorf("Selasa tutup, dapat %d slot", len(s))
	}

	for _, tc := range []struct {
		name       string
		start, end time.Time
		ok         bool
	}{
		{"di dalam jam buka", at(7, 8, 30), at(7, 12, 30), true},
		{"zona waktu lain, waktu sama", at(7, 8, 30).UTC(), at(7, 9, 30).UTC(), true},
		{"sebelum buka", at(7, 7, 30), at(7, 9, 30), false},
		{"melewati tutup", at(7, 11, 30), at(7, 13, 30), false},
		{"tidak di slot", at(7, 9, 0), at(7, 10, 0), false},
		{"hari tutup", at(8, 9, 0), at(8, 10, 0), false},
		{"melewati tengah malam", at(9, 22, 0), at(10, 2, 0), true},
		{"tengah malam lalu tutup", at(9, 23, 0), at(10, 3, 0), false},
	} {
		if err := rules.CheckOpen(tc.start, tc.end); (err == nil) != tc.ok {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
}

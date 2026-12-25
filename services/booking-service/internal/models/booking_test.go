package models

import (
	"testing"
	"time"
)

func TestDurationHours(t *testing.T) {
	now := time.Date(2030, 1, 1, 8, 0, 0, 0, time.UTC)
	at := func(h, m int) time.Time { return time.Date(2030, 1, 1, h, m, 0, 0, time.UTC) }
	rules := SpaceRules{MinDurationHours: 2, DurationStepHours: 3}

	for _, tc := range []struct {
		name       string
		start, end time.Time
		want       int
		ok         bool
	}{
		{"minimum", at(10, 0), at(12, 0), 2, true},
		{"minimum + step", at(10, 0), at(15, 0), 5, true},
		{"di luar kelipatan", at(10, 0), at(13, 0), 0, false},
		{"kurang dari minimum", at(10, 0), at(11, 0), 0, false},
		{"bukan jam bulat", at(10, 0), at(12, 30), 0, false},
		{"terbalik", at(12, 0), at(10, 0), 0, false},
		{"sudah lewat", at(7, 0), at(9, 0), 0, false},
	} {
		got, err := DurationHours(tc.start, tc.end, now, rules)
		if got != tc.want || (err == nil) != tc.ok {
			t.Errorf("%s: dapat %d, %v", tc.name, got, err)
		}
	}
	if TotalPrice(5, 150_000) != 750_000 {
		t.Error("total harga salah")
	}
}

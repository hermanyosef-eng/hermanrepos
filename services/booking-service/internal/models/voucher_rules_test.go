package models

import (
	"testing"
	"time"
)

func TestVoucherRulesAllows(t *testing.T) {
	wib := time.FixedZone("WIB", 7*3600)
	// Rabu 09.00-13.00, atau Sabtu 15.30 sampai tengah malam.
	rules := VoucherRules{MinHours: 2, RoomIDs: []string{"r1"}, Windows: []VoucherWindow{
		{Days: []int{3}, From: "09:00", To: "13:00"}, {Days: []int{6}, From: "15:30", To: "00:00"},
	}}
	at := func(day, hour, minute, hours int, room string) error {
		start := time.Date(2027, 1, day, hour, minute, 0, 0, wib) // 6 Januari 2027 hari Rabu
		return rules.Allows(Schedule{RoomID: room, Start: start.UTC(), End: start.UTC().Add(time.Duration(hours) * time.Hour), Location: wib})
	}
	cases := map[string]struct{ got, want error }{
		"Rabu jam 9 sampai 13": {at(6, 9, 0, 4, "R1"), nil},
		"Rabu mulai 08.30":     {at(6, 8, 30, 2, "r1"), ErrVoucherHours},
		"Rabu lewat jam 13":    {at(6, 12, 0, 2, "r1"), ErrVoucherHours},
		"Kamis":                {at(7, 9, 0, 2, "r1"), ErrVoucherDay},
		"Sabtu sore":           {at(9, 15, 30, 2, "r1"), nil},
		"Sabtu sampai 24.00":   {at(9, 22, 0, 2, "r1"), nil},
		"Sabtu pagi":           {at(9, 9, 0, 2, "r1"), ErrVoucherHours},
		"room lain":            {at(6, 9, 0, 2, "r2"), ErrVoucherRoom},
		"durasi kurang":        {at(6, 9, 0, 1, "r1"), ErrVoucherDuration},
		"tanpa syarat, bebas":  {VoucherRules{}.Allows(Schedule{Start: time.Now(), End: time.Now(), Location: wib}), nil},
	}
	for name, c := range cases {
		if c.got != c.want {
			t.Errorf("%s: %v, mau %v", name, c.got, c.want)
		}
	}
}

func TestVoucherRulesNormalize(t *testing.T) {
	r := VoucherRules{Windows: []VoucherWindow{{Days: []int{6, 0, 6, 1, 2, 3, 4, 5}, From: "09:00", To: "13:00"}}}
	if errs := r.normalize(nil); len(errs) != 0 || len(r.Windows[0].Days) != 0 || r.RoomIDs == nil {
		t.Fatalf("tujuh hari menjadi setiap hari: %v %+v", errs, r)
	}
	for name, w := range map[string]VoucherWindow{
		"jam terbalik": {From: "13:00", To: "09:00"}, "jam kosong": {From: "09:00"}, "hari salah": {Days: []int{7}, From: "09:00", To: "10:00"},
	} {
		bad := VoucherRules{Windows: []VoucherWindow{w}}
		if len(bad.normalize(nil)) == 0 {
			t.Errorf("%s harus ditolak", name)
		}
	}
}

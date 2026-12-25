package models

import "testing"

func TestValidateHours(t *testing.T) {
	day := func(d int, open, close string) OperatingHours { return OperatingHours{d, open, close} }
	for _, tc := range []struct {
		name  string
		hours []OperatingHours
		min   int
		ok    bool
	}{
		{"normal", []OperatingHours{day(1, "08:00", "17:00")}, 2, true},
		{"24 jam", []OperatingHours{day(1, "00:00", "24:00")}, 24, true},
		{"kosong", nil, 1, false},
		{"tutup sebelum buka", []OperatingHours{day(1, "17:00", "08:00")}, 1, false},
		{"hari dobel", []OperatingHours{day(1, "08:00", "12:00"), day(1, "13:00", "17:00")}, 1, false},
		{"hari tidak ada", []OperatingHours{day(7, "08:00", "12:00")}, 1, false},
		{"format salah", []OperatingHours{day(1, "8:00", "25:00")}, 1, false},
		{"durasi minimal tidak muat", []OperatingHours{day(1, "08:00", "10:00")}, 3, false},
	} {
		if errs := ValidateHours(tc.hours, tc.min); (len(errs) == 0) != tc.ok {
			t.Errorf("%s: %v", tc.name, errs)
		}
	}
}

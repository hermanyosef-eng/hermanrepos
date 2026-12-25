package models

import (
	"fmt"
	"regexp"
	"slices"
)

const DefaultTimezone = "Asia/Jakarta"

var (
	timezones = []string{DefaultTimezone, "Asia/Makassar", "Asia/Jayapura"} // WIB, WITA, WIT
	clockRe   = regexp.MustCompile(`^(([01][0-9]|2[0-3]):[0-5][0-9]|24:00)$`)
)

// OperatingHours adalah jam buka satu hari. Hari yang tidak terdaftar berarti tutup.
type OperatingHours struct {
	DayOfWeek int    `json:"day_of_week"` // 0 = Minggu ... 6 = Sabtu
	OpenTime  string `json:"open_time" binding:"max=8"`   // HH:MM
	CloseTime string `json:"close_time" binding:"max=8"`  // HH:MM, 24:00 = tengah malam
}

// ValidateHours juga menolak jadwal yang tidak pernah cukup untuk durasi minimal booking.
func ValidateHours(hours []OperatingHours, minDuration int) []string {
	if len(hours) == 0 {
		return []string{"Isi jam operasional minimal untuk 1 hari"}
	}
	var errs []string
	seen := map[int]bool{}
	fits := false
	for _, h := range hours {
		if h.DayOfWeek < 0 || h.DayOfWeek > 6 || seen[h.DayOfWeek] {
			errs = append(errs, "Hari operasional harus 0 (Minggu) sampai 6 (Sabtu) dan tidak boleh dobel")
			continue
		}
		seen[h.DayOfWeek] = true
		// Format HH:MM bisa dibandingkan langsung sebagai teks.
		if !clockRe.MatchString(h.OpenTime) || !clockRe.MatchString(h.CloseTime) || h.CloseTime <= h.OpenTime {
			errs = append(errs, "Jam tutup harus setelah jam buka, format HH:MM, paling akhir 24:00")
			continue
		}
		// Buka sampai 24:00 bisa menyambung ke hari berikutnya.
		if h.CloseTime == "24:00" || minutes(h.CloseTime)-minutes(h.OpenTime) >= minDuration*60 {
			fits = true
		}
	}
	if len(errs) == 0 && !fits {
		errs = append(errs, fmt.Sprintf("Tidak ada hari yang buka cukup lama untuk durasi minimal %d jam", minDuration))
	}
	return errs
}

func ValidTimezone(tz string) bool { return slices.Contains(timezones, tz) }

func minutes(clock string) int {
	var h, m int
	_, _ = fmt.Sscanf(clock, "%d:%d", &h, &m)
	return h*60 + m
}

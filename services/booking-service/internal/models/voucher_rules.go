package models

import (
	"slices"
	"strings"
	"time"
)

var (
	ErrVoucherDay      = VoucherError{"VOUCHER_DAY", "Voucher ini tidak berlaku di hari yang dipilih"}
	ErrVoucherHours    = VoucherError{"VOUCHER_HOURS", "Voucher ini tidak berlaku di jam yang dipilih"}
	ErrVoucherRoom     = VoucherError{"VOUCHER_ROOM", "Voucher ini tidak berlaku untuk room yang dipilih"}
	ErrVoucherDuration = VoucherError{"VOUCHER_DURATION", "Durasi booking belum mencapai minimum voucher ini"}
)

// MaxWindows adalah banyaknya baris jadwal satu voucher.
const MaxWindows = 14

// VoucherWindow adalah satu rentang jam pada hari-hari tertentu, misalnya Rabu 09:00 sampai 13:00.
type VoucherWindow struct {
	Days []int  `json:"days"` // 0 = Minggu; kosong berarti setiap hari
	From string `json:"from"` // HH:MM di kota space
	To   string `json:"to"`   // "00:00" berarti tengah malam di akhir hari
}

// minutes mengubah From dan To menjadi menit sejak awal hari.
func (w VoucherWindow) minutes() (from, to int, ok bool) {
	a, errA := time.Parse("15:04", w.From)
	b, errB := time.Parse("15:04", w.To)
	from, to = a.Hour()*60+a.Minute(), b.Hour()*60+b.Minute()
	if to == 0 {
		to = 24 * 60
	}
	return from, to, errA == nil && errB == nil && from < to
}

// VoucherRules adalah syarat pemakaian di luar uang dan masa berlaku. Nilai kosong berarti tidak dibatasi.
type VoucherRules struct {
	Windows  []VoucherWindow `json:"windows"` // booking harus muat utuh di salah satunya
	MinHours int             `json:"min_hours"`
	RoomIDs  []string        `json:"room_ids"`
}

// Schedule adalah jadwal yang diperiksa. Location adalah zona waktu space.
type Schedule struct {
	RoomID     string
	Start, End time.Time
	Location   *time.Location
}

// normalize merapikan isian; slice kosong dipertahankan bukan nil karena kolomnya NOT NULL.
func (r *VoucherRules) normalize(errs []string) []string {
	windows := append([]VoucherWindow{}, r.Windows...)
	badDay, badHour := false, false
	for i := range windows {
		days := append([]int{}, windows[i].Days...)
		slices.Sort(days)
		days = slices.Compact(days)
		badDay = badDay || len(days) > 0 && (days[0] < 0 || days[len(days)-1] > 6)
		if len(days) == 7 { // setiap hari sama dengan tanpa batas
			days = []int{}
		}
		windows[i].Days = days
		_, _, ok := windows[i].minutes()
		badHour = badHour || !ok
	}
	r.Windows = windows
	if badDay {
		errs = append(errs, "Hari berlaku tidak dikenal")
	}
	if badHour {
		errs = append(errs, "Jam berlaku harus diisi dari dan sampai, dengan jam selesai setelah jam mulai")
	}
	if len(windows) > MaxWindows {
		errs = append(errs, "Jadwal voucher maksimal 14 baris")
	}
	if r.MinHours < 0 || r.MinHours > 72 {
		errs = append(errs, "Minimal durasi voucher harus 0 sampai 72 jam")
	}
	rooms := []string{}
	for _, id := range r.RoomIDs {
		rooms = append(rooms, strings.ToLower(strings.TrimSpace(id)))
	}
	slices.Sort(rooms)
	r.RoomIDs = slices.Compact(rooms)
	return errs
}

// checkWindows: ditolak karena harinya kalau tidak ada jadwal di hari itu, selain itu karena jamnya.
func (r VoucherRules) checkWindows(start time.Time, length time.Duration) error {
	if len(r.Windows) == 0 {
		return nil
	}
	err := ErrVoucherDay
	begin := start.Hour()*60 + start.Minute()
	for _, w := range r.Windows {
		if len(w.Days) > 0 && !slices.Contains(w.Days, int(start.Weekday())) {
			continue
		}
		if from, to, ok := w.minutes(); ok && begin >= from && begin+int(length.Minutes()) <= to {
			return nil
		}
		err = ErrVoucherHours
	}
	return err
}

// Allows memeriksa jadwal terhadap syaratnya.
func (r VoucherRules) Allows(s Schedule) error {
	length := s.End.Sub(s.Start)
	if len(r.RoomIDs) > 0 && !slices.Contains(r.RoomIDs, strings.ToLower(s.RoomID)) {
		return ErrVoucherRoom
	}
	if err := r.checkWindows(s.Start.In(s.Location), length); err != nil {
		return err
	}
	if length < time.Duration(r.MinHours)*time.Hour {
		return ErrVoucherDuration
	}
	return nil
}

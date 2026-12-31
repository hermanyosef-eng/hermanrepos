package models

import (
	"errors"
	"fmt"
	"time"
)

const (
	ReasonPast   = "PAST"          // hari ini atau sudah lewat; booking paling cepat besok
	ReasonClosed = "OUTSIDE_HOURS" // selesai setelah tempat tutup
	ReasonBooked = "BOOKED"        // bentrok dengan booking lain
	ReasonOff    = "UNAVAILABLE"   // ruangan sedang diperbaiki atau ditutup
)

// OperatingHours adalah jam buka satu hari menurut zona waktu space. Hari tanpa entri berarti tutup.
type OperatingHours struct {
	DayOfWeek int    `json:"day_of_week"` // 0 = Minggu, sama dengan time.Weekday
	OpenTime  string `json:"open_time"`
	CloseTime string `json:"close_time"`
}

// SlotOption adalah satu pilihan jam mulai beserta statusnya.
type SlotOption struct {
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	Available bool      `json:"available"`
	Reason    string    `json:"reason,omitempty"`
	Price     int64     `json:"price"` // harga sewa slot ini
}

func (rules SpaceRules) Location() (*time.Location, error) { return time.LoadLocation(rules.Timezone) }

// HoursOn mengembalikan jam operasional untuk hari dari t (t harus sudah dalam zona waktu space).
func (rules SpaceRules) HoursOn(t time.Time) *OperatingHours {
	for i, h := range rules.OperatingHours {
		if h.DayOfWeek == int(t.Weekday()) {
			return &rules.OperatingHours[i]
		}
	}
	return nil
}

func (rules SpaceRules) window(t time.Time) (open, close time.Time, ok bool) {
	h := rules.HoursOn(t)
	if h == nil {
		return open, close, false
	}
	at := func(clock string) time.Time {
		var hh, mm int
		_, _ = fmt.Sscanf(clock, "%d:%d", &hh, &mm)
		return time.Date(t.Year(), t.Month(), t.Day(), hh, mm, 0, 0, t.Location()) // 24:00 menjadi 00:00 besok
	}
	return at(h.OpenTime), at(h.CloseTime), true
}

// covers memeriksa apakah tempat buka terus selama [start, end).
// Buka sampai 24:00 menyambung ke hari berikutnya jika hari itu buka mulai 00:00.
func (rules SpaceRules) covers(start, end time.Time) bool {
	for cur := start; ; {
		open, close, ok := rules.window(cur)
		if !ok || cur.Before(open) || !cur.Before(close) {
			return false
		}
		if !end.After(close) {
			return true
		}
		cur = close
	}
}

// Slots menyusun pilihan jam mulai pada hari dari date: tiap jam, dihitung dari jam buka.
func (rules SpaceRules) Slots(date time.Time, hours int, busy []Slot, now time.Time) []SlotOption {
	slots := []SlotOption{}
	open, close, ok := rules.window(date)
	if !ok {
		return slots
	}
	for start := open; start.Before(close); start = start.Add(time.Hour) {
		s := SlotOption{StartTime: start, EndTime: start.Add(time.Duration(hours) * time.Hour)}
		switch {
		case CheckLead(s.StartTime, now, date.Location()) != nil:
			s.Reason = ReasonPast
		case !rules.covers(s.StartTime, s.EndTime):
			s.Reason = ReasonClosed
		case rules.Blocks(s.StartTime, s.EndTime):
			s.Reason = ReasonOff
		case overlapsAny(s, busy, rules.Buffer()):
			s.Reason = ReasonBooked
		default:
			s.Available = true
		}
		s.Price = rules.Rent(s.StartTime, s.EndTime, date.Location())
		slots = append(slots, s)
	}
	return slots
}

// overlapsAny juga menganggap bentrok bila jarak ke booking lain, sebelum atau sesudahnya, kurang dari buffer.
func overlapsAny(s SlotOption, busy []Slot, buffer time.Duration) bool {
	for _, b := range busy {
		if b.StartTime.Before(s.EndTime.Add(buffer)) && b.EndTime.Add(buffer).After(s.StartTime) {
			return true
		}
	}
	return false
}

// CheckOpen memastikan booking berada di jam operasional dan mulai tepat di salah satu slot.
func (rules SpaceRules) CheckOpen(start, end time.Time) error {
	loc, err := rules.Location()
	if err != nil {
		return err
	}
	start, end = start.In(loc), end.In(loc)
	if !rules.covers(start, end) {
		return errors.New("Jam ini di luar jam operasional")
	}
	if rules.Blocks(start, end) {
		return errors.New("Ruangan tidak menerima booking pada tanggal itu")
	}
	if open, _, _ := rules.window(start); start.Sub(open)%time.Hour != 0 {
		return errors.New("Jam mulai harus sesuai slot yang tersedia")
	}
	return nil
}

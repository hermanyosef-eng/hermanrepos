package models

import "time"

const (
	// WaitlistOffer: lamanya giliran satu orang sebelum slotnya ditawarkan ke antrean berikutnya.
	WaitlistOffer = 2 * time.Hour
	WaitlistLimit = 10
)

type Waitlist struct {
	ID        string     `json:"id"`
	UserID    string     `json:"-"`
	SpaceID   string     `json:"space_id"`
	RoomID    string     `json:"room_id"`
	Title     string     `json:"title"`
	Slug      string     `json:"slug"`
	Timezone  string     `json:"timezone"`
	StartTime time.Time  `json:"start_time"`
	Hours     int        `json:"hours"`
	OfferedAt *time.Time `json:"offered_at"`
}

func (w Waitlist) End() time.Time { return w.StartTime.Add(time.Duration(w.Hours) * time.Hour) }

// Turns memilih siapa yang diberi tahu. list urut dari yang paling lama mengantre; free menjawab apakah jamnya bisa dibooking.
// Satu jam hanya ditawarkan ke satu orang pada satu waktu, dan yang sudah pernah mendapat giliran tidak diulang.
func Turns(list []Waitlist, now time.Time, free func(Waitlist) bool) []Waitlist {
	held := map[string][]Waitlist{}
	for _, w := range list {
		if w.OfferedAt != nil && now.Sub(*w.OfferedAt) < WaitlistOffer {
			held[w.RoomID] = append(held[w.RoomID], w)
		}
	}
	var out []Waitlist
next:
	for _, w := range list {
		if w.OfferedAt != nil || !w.StartTime.After(now) {
			continue
		}
		for _, h := range held[w.RoomID] {
			if w.StartTime.Before(h.End()) && h.StartTime.Before(w.End()) {
				continue next
			}
		}
		if free(w) {
			held[w.RoomID] = append(held[w.RoomID], w)
			out = append(out, w)
		}
	}
	return out
}

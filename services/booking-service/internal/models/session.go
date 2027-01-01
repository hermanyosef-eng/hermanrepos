package models

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const MaxEventSessions = 50

// SessionInput adalah satu sesi dalam event, misalnya 1 Februari jam 09.00 sampai 12.00.
type SessionInput struct {
	Name     string `json:"name"`
	Day      string `json:"day"`   // "2027-02-01"
	Start    string `json:"start"` // "09:00", jam setempat acara
	End      string `json:"end"`
	Capacity int    `json:"capacity"`
}

type EventSession struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Day      string `json:"day"`
	Start    string `json:"start"`
	End      string `json:"end"`
	Capacity int    `json:"capacity"`
	Sold     int    `json:"sold"`
	// Open: sesinya belum selesai.
	Open bool `json:"open"`
}

// buildSessions memeriksa sesi terhadap jadwal event dan jenis tiketnya. start dan end memakai zona waktu acara.
func buildSessions(in []SessionInput, tickets []TicketType, start, end time.Time) ([]EventSession, []string) {
	if len(in) == 0 {
		return nil, nil
	}
	bad := []string{"Data sesi tidak valid"}
	if len(in) > MaxEventSessions || len(tickets) == 0 {
		return nil, bad
	}
	out := make([]EventSession, len(in))
	days := map[string]bool{}
	for i, s := range in {
		name := strings.TrimSpace(s.Name)
		if name == "" {
			name = fmt.Sprintf("Sesi %d", i+1)
		}
		from, errFrom := time.ParseInLocation(localMinute, s.Day+"T"+s.Start, start.Location())
		to, errTo := time.ParseInLocation(localMinute, s.Day+"T"+s.End, start.Location())
		if errFrom != nil || errTo != nil || !to.After(from) || from.Before(start) || to.After(end) ||
			utf8.RuneCountInString(name) > 60 || s.Capacity < 1 || s.Capacity > 100_000 {
			return nil, bad
		}
		out[i] = EventSession{Name: name, Day: s.Day, Start: s.Start, End: s.End, Capacity: s.Capacity}
		days[s.Day] = true
	}
	for _, t := range tickets {
		if t.Day != "" && !days[t.Day] {
			return nil, bad
		}
	}
	return out, nil
}

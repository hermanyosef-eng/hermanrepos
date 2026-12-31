package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGiliranAntrean(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	at := func(id string, hour int, offered time.Duration) Waitlist {
		w := Waitlist{ID: id, RoomID: "r", StartTime: now.AddDate(0, 0, 1).Add(time.Duration(hour) * time.Hour), Hours: 2}
		if offered > 0 {
			when := now.Add(-offered)
			w.OfferedAt = &when
		}
		return w
	}
	free := func(Waitlist) bool { return true }
	ids := func(list []Waitlist) (out []string) {
		for _, w := range list {
			out = append(out, w.ID)
		}
		return out
	}
	assert.Equal(t, []string{"a", "c"}, ids(Turns([]Waitlist{at("a", 0, 0), at("b", 1, 0), at("c", 4, 0)}, now, free)), "jam yang bertumpuk satu per satu")
	assert.Empty(t, Turns([]Waitlist{at("a", 0, time.Hour), at("b", 0, 0)}, now, free), "giliran pertama masih berlaku")
	assert.Equal(t, []string{"b"}, ids(Turns([]Waitlist{at("a", 0, 3*time.Hour), at("b", 0, 0)}, now, free)), "giliran lewat, pindah")
}

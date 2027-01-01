package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestSesiEvent(t *testing.T) {
	start := time.Date(2027, 2, 1, 9, 0, 0, 0, time.UTC)
	end := time.Date(2027, 2, 2, 21, 0, 0, 0, time.UTC)
	tickets := []TicketType{{Name: "Reguler"}}
	good := SessionInput{Day: "2027-02-01", Start: "09:00", End: "12:00", Capacity: 20}

	got, errs := buildSessions([]SessionInput{good}, tickets, start, end)
	assert.Empty(t, errs)
	assert.Equal(t, "Sesi 1", got[0].Name)

	for name, change := range map[string]func(*SessionInput){
		"di luar tanggal":    func(s *SessionInput) { s.Day = "2027-02-03" },
		"sebelum event":      func(s *SessionInput) { s.Start = "08:00" },
		"selesai terbalik":   func(s *SessionInput) { s.End = "09:00" },
		"jam tidak terbaca":  func(s *SessionInput) { s.Start = "pagi" },
		"kuota kosong":       func(s *SessionInput) { s.Capacity = 0 },
	} {
		s := good
		change(&s)
		_, errs := buildSessions([]SessionInput{s}, tickets, start, end)
		assert.NotEmpty(t, errs, name)
	}
	_, errs = buildSessions([]SessionInput{good}, nil, start, end)
	assert.NotEmpty(t, errs, "sesi tanpa tiket")
	_, errs = buildSessions([]SessionInput{good}, []TicketType{{Day: "2027-02-02"}}, start, end)
	assert.NotEmpty(t, errs, "tiket untuk hari yang tidak punya sesi")
}

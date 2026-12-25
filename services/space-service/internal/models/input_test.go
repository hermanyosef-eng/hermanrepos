package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func validInput() SpaceInput {
	return SpaceInput{
		CategoryID: "00000000-0000-4000-8000-000000000001", Title: " Ruang Uji ", Description: "Ruang", AreaSqm: 20,
		MaxCapacity: 5, PricePerHour: 100_000, MinDurationHours: 2, LocationCity: "Bandung", Address: "Jl. Uji 1",
		Media: media(1, 5), OperatingHours: []OperatingHours{{1, "09:00", "21:00"}},
	}
}

func TestSpaceInputValidate(t *testing.T) {
	in := validInput()
	assert.Empty(t, in.Validate())
	assert.Equal(t, "Ruang Uji", in.Title)
	assert.Equal(t, 1, in.DurationStepHours, "kelipatan durasi bawaan")
	assert.Equal(t, 0, in.BufferMinutes, "tanpa jeda bila tidak diisi")
	assert.Equal(t, DefaultTimezone, in.Timezone)

	for name, change := range map[string]func(*SpaceInput){
		"durasi minimal 0":        func(s *SpaceInput) { s.MinDurationHours = 0 },
		"durasi minimal 25 jam":   func(s *SpaceInput) { s.MinDurationHours = 25; s.OperatingHours = []OperatingHours{{1, "00:00", "24:00"}} },
		"kelipatan durasi minus":  func(s *SpaceInput) { s.DurationStepHours = -1 },
		"buffer minus":            func(s *SpaceInput) { s.BufferMinutes = -1 },
		"buffer lebih dari 4 jam": func(s *SpaceInput) { s.BufferMinutes = MaxBufferMinutes + 1 },
		"harga 0":                 func(s *SpaceInput) { s.PricePerHour = 0 },
		"kapasitas 0":             func(s *SpaceInput) { s.MaxCapacity = 0 },
		"luas 0":                  func(s *SpaceInput) { s.AreaSqm = 0 },
		"tanpa kategori":          func(s *SpaceInput) { s.CategoryID = "" },
		"zona waktu asing":        func(s *SpaceInput) { s.Timezone = "Europe/Paris" },
		"tanpa video":             func(s *SpaceInput) { s.Media = media(0, 5) },
	} {
		in := validInput()
		change(&in)
		assert.NotEmpty(t, in.Validate(), name)
	}
}

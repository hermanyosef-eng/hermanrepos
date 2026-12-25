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
		"negara asing":            func(s *SpaceInput) { s.Country = "FR" },
		"zona waktu negara lain":  func(s *SpaceInput) { s.Timezone = "Asia/Tokyo" },
		"alamat ID tidak lengkap": func(s *SpaceInput) { s.ProvinceState = "Jawa Barat" },
		"state AU tidak dikenal": func(s *SpaceInput) { s.Region = Region{Country: "AU", ProvinceState: "Jawa Barat", RegencyDistrict: "Newtown", PostalCode: "2042"} },
		"kode pos JP kurang":      func(s *SpaceInput) { s.Region = Region{Country: "JP", ProvinceState: "東京都", RegencyDistrict: "渋谷区", PostalCode: "150-00"} },
	} {
		in := validInput()
		change(&in)
		assert.NotEmpty(t, in.Validate(), name)
	}
}

func TestAlamatPerNegara(t *testing.T) {
	for _, tc := range []struct {
		in             Region
		city, zone, zip string
	}{
		{Region{ProvinceState: "Jawa Barat", RegencyDistrict: "Kota Bandung", Subdistrict: "Coblong", PostalCode: "40132", POBox: "PO Box 1"}, "Bandung", "Asia/Jakarta", "40132"},
		{Region{Country: "ID", ProvinceState: "Bali", RegencyDistrict: "Kabupaten Badung", Subdistrict: "Kuta", PostalCode: "80361"}, "Kabupaten Badung", "Asia/Makassar", "80361"},
		{Region{Country: "ID", RegencyDistrict: "Jakarta"}, "Jakarta", "Asia/Jakarta", ""}, // space lama
		{Region{Country: "AU", ProvinceState: "NSW", RegencyDistrict: " Newtown ", Subdistrict: "sisa", PostalCode: "2042"}, "Newtown", "Australia/Sydney", "2042"},
		{Region{Country: "AU", ProvinceState: "WA", RegencyDistrict: "Perth", PostalCode: "6000"}, "Perth", "Australia/Perth", "6000"},
		{Region{Country: "JP", ProvinceState: "東京都", RegencyDistrict: "渋谷区", PostalCode: "〒1500001"}, "渋谷区", "Asia/Tokyo", "150-0001"},
	} {
		in := validInput()
		in.LocationCity, in.Region = "", tc.in
		assert.Empty(t, in.Validate(), tc.city)
		assert.Equal(t, tc.city, in.LocationCity)
		assert.Equal(t, tc.zone, in.Timezone)
		assert.Equal(t, tc.zip, in.PostalCode)
		assert.False(t, in.Country != DefaultCountry && in.Subdistrict != "", "kecamatan hanya untuk Indonesia")
	}
}

func TestMataUangMengikutiNegara(t *testing.T) {
	for country, want := range map[string]string{"ID": "IDR", "AU": "AUD", "JP": "JPY"} {
		assert.Equal(t, want, Currency(country))
	}
}

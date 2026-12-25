package models

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

const DefaultCountry = "ID"

type country struct {
	timezones    []string // yang pertama dipakai kalau pengirim tidak memilih
	postalDigits int
	states       []string // kosong berarti ditulis bebas
}

var (
	countries = map[string]country{
		DefaultCountry: {timezones: []string{DefaultTimezone, "Asia/Makassar", "Asia/Jayapura"}, postalDigits: 5}, // WIB, WITA, WIT
		"AU": {
			timezones: []string{"Australia/Sydney", "Australia/Melbourne", "Australia/Brisbane", "Australia/Adelaide",
				"Australia/Darwin", "Australia/Perth", "Australia/Hobart"},
			postalDigits: 4,
			states:       []string{"NSW", "VIC", "QLD", "WA", "SA", "TAS", "ACT", "NT"},
		},
		"JP": {timezones: []string{"Asia/Tokyo"}, postalDigits: 7},
	}
	postalNoise = strings.NewReplacer(" ", "", "-", "", "〒", "")
	digitsRe    = regexp.MustCompile(`^[0-9]+$`)
)

// Region adalah bagian alamat yang isinya berbeda per negara.
type Region struct {
	Country         string `json:"country" binding:"max=8"`            // ID, AU, atau JP
	ProvinceState   string `json:"province_state" binding:"max=120"`   // provinsi, state, atau prefecture
	RegencyDistrict string `json:"regency_district" binding:"max=120"` // kabupaten/kota, suburb, atau city/ward
	Subdistrict     string `json:"subdistrict" binding:"max=120"`      // kecamatan, hanya Indonesia
	PostalCode      string `json:"postal_code" binding:"max=32"`
	POBox           string `json:"po_box" binding:"max=64"` // opsional
}

// Validate merapikan isian lalu memeriksanya. Space Indonesia yang didaftarkan sebelum alamat rinci ada
// boleh hanya punya kota; begitu provinsi, kecamatan, atau kode pos diisi, semuanya wajib.
func (r *Region) Validate() []string {
	for _, s := range []*string{&r.Country, &r.ProvinceState, &r.RegencyDistrict, &r.Subdistrict, &r.PostalCode, &r.POBox} {
		*s = strings.TrimSpace(*s)
	}
	if r.Country == "" {
		r.Country = DefaultCountry
	}
	rules, ok := countries[r.Country]
	if !ok {
		return []string{"Negara harus ID, AU, atau JP"}
	}
	if r.Country != DefaultCountry {
		r.Subdistrict = ""
	} else if r.ProvinceState+r.Subdistrict+r.PostalCode == "" {
		return nil
	}
	var errs []string
	check := func(ok bool, msg string) {
		if !ok {
			errs = append(errs, msg)
		}
	}
	check(r.ProvinceState != "", "Provinsi, state, atau prefecture wajib diisi")
	check(r.RegencyDistrict != "", "Kota wajib diisi")
	check(r.Country != DefaultCountry || r.Subdistrict != "", "Kecamatan wajib diisi")
	check(r.ProvinceState == "" || rules.states == nil || slices.Contains(rules.states, r.ProvinceState), "State harus NSW, VIC, QLD, WA, SA, TAS, ACT, atau NT")
	postal := postalNoise.Replace(r.PostalCode)
	if len(postal) != rules.postalDigits || !digitsRe.MatchString(postal) {
		return append(errs, fmt.Sprintf("Kode pos harus %d digit", rules.postalDigits))
	}
	if r.Country == "JP" {
		postal = postal[:3] + "-" + postal[3:]
	}
	r.PostalCode = postal
	return errs
}

// city adalah nama kota untuk kartu dan filter Explore. "Kota Bandung" dan "Bandung" menjadi satu pilihan.
func (r Region) city() string {
	if name, ok := strings.CutPrefix(r.RegencyDistrict, "Kota "); ok && r.Country == DefaultCountry {
		return strings.TrimSpace(name)
	}
	return r.RegencyDistrict
}

// ValidTimezone memeriksa zona waktu terhadap negara space.
func ValidTimezone(country, tz string) bool { return slices.Contains(countries[country].timezones, tz) }

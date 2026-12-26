package models

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"lockinspace/space-service/internal/config"
)

// Indonesia punya aturan sendiri: kecamatan, tiga zona waktu, dan space lama tanpa alamat rinci.
const indonesia = "ID"

// region adalah wilayah deployment ini. Diisi UseRegion sekali saat start; awalnya semua negara, supaya semua aturan bisa diuji.
var region = config.Region{Country: indonesia, Mode: config.ModeGlobal}

func UseRegion(r config.Region) { region = r }

// CountryOr mengembalikan negara yang diisi, atau negara deployment ini kalau kosong.
func CountryOr(country string) string { return cmp.Or(strings.TrimSpace(country), region.Country) }

// CountryEnabled: space di negara ini boleh didaftarkan di deployment ini.
func CountryEnabled(country string) bool { return region.Allows(country) }

var (
	postalNoise = strings.NewReplacer(" ", "", "-", "", "〒", "")
	digitsRe    = regexp.MustCompile(`^[0-9]+$`)
	witaRe      = regexp.MustCompile(`(?i)\b(bali|nusa tenggara|ntb|ntt|sulawesi|gorontalo|kalimantan (selatan|timur|utara))\b`)
	witRe       = regexp.MustCompile(`(?i)\b(maluku|papua)\b`)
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
	r.Country = CountryOr(r.Country)
	rules, ok := config.CountryByCode(r.Country)
	if !ok || !region.Allows(r.Country) {
		return []string{fmt.Sprintf("Negara harus %s", region.EnabledCodes())}
	}
	if r.Country != indonesia {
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
	check(r.Country != indonesia || r.Subdistrict != "", "Kecamatan wajib diisi")
	check(r.ProvinceState == "" || len(stateZones(rules)) == 0 || stateZones(rules)[r.ProvinceState] != "", "State harus NSW, VIC, QLD, WA, SA, TAS, ACT, atau NT")
	postal := postalNoise.Replace(r.PostalCode)
	digits := rules.Address.PostalDigits
	if len(postal) != digits || !digitsRe.MatchString(postal) {
		return append(errs, fmt.Sprintf("Kode pos harus %d digit", digits))
	}
	if r.Country == "JP" {
		postal = postal[:3] + "-" + postal[3:]
	}
	r.PostalCode = postal
	return errs
}

// city adalah nama kota untuk kartu dan filter Explore. "Kota Bandung" dan "Bandung" menjadi satu pilihan.
func (r Region) city() string {
	if name, ok := strings.CutPrefix(r.RegencyDistrict, "Kota "); ok && r.Country == indonesia {
		return strings.TrimSpace(name)
	}
	return r.RegencyDistrict
}

// timezone adalah zona waktu setempat menurut negara dan provinsi atau state-nya.
func (r Region) timezone() string {
	c, ok := config.CountryByCode(r.Country)
	switch {
	case !ok:
		return ""
	case stateZones(c)[r.ProvinceState] != "":
		return stateZones(c)[r.ProvinceState]
	case r.Country == indonesia && witaRe.MatchString(r.ProvinceState):
		return "Asia/Makassar"
	case r.Country == indonesia && witRe.MatchString(r.ProvinceState):
		return "Asia/Jayapura"
	}
	return c.Timezones[0].Value
}

// stateZones adalah pilihan state beserta zona waktunya; kosong berarti provinsi ditulis bebas.
func stateZones(c config.Country) map[string]string {
	out := map[string]string{}
	for _, f := range c.Address.Fields {
		if f.Name == "province_state" {
			for _, o := range f.Options {
				out[o.Value] = o.Timezone
			}
		}
	}
	return out
}

// Currency adalah mata uang harga di negara ini. Angkanya dipakai apa adanya, tidak pernah dikonversi.
func Currency(country string) string {
	c, _ := config.CountryByCode(country)
	return c.Currency
}

// ValidTimezone memeriksa zona waktu terhadap negara space.
func ValidTimezone(country, tz string) bool {
	c, _ := config.CountryByCode(country)
	return slices.ContainsFunc(c.Timezones, func(z config.Timezone) bool { return z.Value == tz })
}

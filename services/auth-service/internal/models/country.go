package models

import (
	"fmt"
	"regexp"
	"strings"
)

const (
	countryRule       = "Negara akun harus ID, AU, atau JP"
	DocCountryRule    = "Negara dokumen harus sama dengan negara akun"
	CountryLockedRule = "Negara akun tidak bisa diganti lagi. Buat akun baru untuk negara lain"
)

type phoneFormat struct {
	code string // tanpa "+"
	re   *regexp.Regexp
}

// Nomor telepon per negara akun. Sama dengan PHONES di frontend/src/lib/phone.ts.
var phoneFormats = map[string]phoneFormat{
	"ID": {"62", regexp.MustCompile(`^\+62[0-9]{8,13}$`)},
	"AU": {"61", regexp.MustCompile(`^\+61[0-9]{8,10}$`)},
	"JP": {"81", regexp.MustCompile(`^\+81[0-9]{9,11}$`)},
}

func ValidCountry(s string) bool {
	_, ok := phoneFormats[s]
	return ok
}

var phonePunctuation = strings.NewReplacer(" ", "", "-", "", "(", "", ")", "")

// NormalizePhone mengubah nomor menjadi format internasional tanpa spasi: 0812 3456 7890 di Indonesia menjadi +6281234567890.
// Kalau nomornya bukan milik negara itu, problem berisi kalimat masalahnya.
func NormalizePhone(country, phone string) (normalized, problem string) {
	f, ok := phoneFormats[country]
	if !ok {
		return phone, countryRule
	}
	s := phonePunctuation.Replace(phone)
	if local, ok := strings.CutPrefix(s, "0"); ok {
		s = "+" + f.code + local
	} else if strings.HasPrefix(s, f.code) {
		s = "+" + s
	}
	s = strings.Replace(s, "+"+f.code+"0", "+"+f.code, 1) // +62 (0)812 ...
	if !f.re.MatchString(s) {
		return phone, fmt.Sprintf("Nomor telepon harus diawali +%s sesuai negara akun", f.code)
	}
	return s, ""
}

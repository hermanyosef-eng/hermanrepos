package models

import (
	"fmt"
	"slices"
	"strings"

	"lockinspace/auth-service/internal/config"
)

// region adalah wilayah deployment ini. Diisi UseRegion sekali saat start; awalnya semua negara, supaya semua aturan bisa diuji.
var region = config.Region{Country: "ID", Mode: config.ModeGlobal}

func UseRegion(r config.Region) { region = r }

// HomeCountry adalah negara deployment ini, dipakai kalau pengirim tidak menyebut negaranya.
func HomeCountry() string { return region.Country }

// country mengembalikan aturan satu negara, atau false kalau tidak dilayani deployment ini.
func country(code string) (config.Country, bool) {
	c, ok := config.CountryByCode(code)
	return c, ok && region.Allows(code)
}

const (
	DocCountryRule    = "Negara dokumen harus sama dengan negara akun"
	CountryLockedRule = "Negara akun tidak bisa diganti lagi. Buat akun baru untuk negara lain"
)

func countryRule() string { return fmt.Sprintf("Negara akun harus %s", region.EnabledCodes()) }

func ValidCountry(s string) bool { return region.Allows(s) }

var phonePunctuation = strings.NewReplacer(" ", "", "-", "", "(", "", ")", "")

// NormalizePhone mengubah nomor menjadi format internasional tanpa spasi: 0812 3456 7890 di Indonesia menjadi +6281234567890.
// Kalau nomornya bukan milik negara itu, problem berisi kalimat masalahnya.
func NormalizePhone(countryCode, phone string) (normalized, problem string) {
	c, ok := country(countryCode)
	if !ok {
		return phone, countryRule()
	}
	code := strings.TrimPrefix(c.Phone.Prefix, "+")
	s := phonePunctuation.Replace(phone)
	if local, ok := strings.CutPrefix(s, "0"); ok {
		s = "+" + code + local
	} else if strings.HasPrefix(s, code) {
		s = "+" + s
	}
	s = strings.Replace(s, "+"+code+"0", "+"+code, 1) // +62 (0)812 ...
	digits, ok := strings.CutPrefix(s, "+"+code)
	if !ok || len(digits) < c.Phone.Min || len(digits) > c.Phone.Max || !onlyDigits(digits) {
		return phone, fmt.Sprintf("Nomor telepon harus diawali +%s sesuai negara akun", code)
	}
	return s, ""
}

func onlyDigits(s string) bool { return strings.Trim(s, "0123456789") == "" }

// CheckAccountNumber memeriksa panjang nomor rekening di negara itu. Kosong berarti cocok.
func CheckAccountNumber(countryCode, bankCode, number string) string {
	if want, ok := accountDigits[bankCode]; ok && len(number) != want {
		return fmt.Sprintf(accountDigitsRule, want)
	}
	c, ok := country(countryCode)
	b := c.BankAccount
	switch {
	case !ok:
		return countryRule()
	case len(number) >= b.Min && len(number) <= b.Max:
		return ""
	case b.Min == b.Max:
		return fmt.Sprintf(accountDigitsRule, b.Min)
	}
	return fmt.Sprintf("Nomor rekening harus %d sampai %d digit", b.Min, b.Max)
}

const accountDigitsRule = "Nomor rekening bank ini harus %d digit"

// Bank yang panjang nomor rekeningnya tetap.
var accountDigits = map[string]int{"BCA": 10, "BNI": 10, "BRI": 15, "BSI": 10, "MANDIRI": 13}

// documentFor mencari jenis dokumen yang diterima di satu negara.
func documentFor(c config.Country, docType string) (config.Document, bool) {
	i := slices.IndexFunc(c.Documents, func(d config.Document) bool { return d.Type == docType })
	if i < 0 {
		return config.Document{}, false
	}
	return c.Documents[i], true
}

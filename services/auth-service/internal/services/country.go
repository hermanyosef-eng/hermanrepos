package services

import (
	"strings"

	"lockinspace/auth-service/internal/models"
)

// CountryError: negara akun, nomor telepon, dan dokumen identitas tidak cocok. Isinya kalimat untuk user.
type CountryError string

func (e CountryError) Error() string { return string(e) }

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// savedPhone adalah nomor yang tersimpan di akun. Nomor lokal (08...) berasal dari sebelum negara akun ada,
// jadi dianggap nomor negara deployment ini.
func savedPhone(u models.User) string {
	phone := deref(u.Phone)
	if strings.HasPrefix(phone, "0") {
		if normalized, problem := models.NormalizePhone(models.HomeCountry(), phone); problem == "" {
			return normalized
		}
	}
	return phone
}

// phoneFor menormalkan nomor untuk negara akun. same berarti nomornya sama dengan yang tersimpan, walaupun penulisannya beda.
func phoneFor(country, phone string, u models.User) (normalized string, same bool, err error) {
	normalized, problem := models.NormalizePhone(country, phone)
	if problem != "" {
		return "", false, CountryError(problem)
	}
	old, problem := models.NormalizePhone(country, savedPhone(u))
	return normalized, problem == "" && old == normalized, nil
}

// lockProfile menjaga negara akun dan nomor teleponnya tetap cocok saat profil diubah. Negara masih boleh diganti
// sampai identitas dikirim atau mode space owner aktif.
func lockProfile(u models.User, in *models.ProfileInput) error {
	country := deref(u.RegisteredCountry)
	changed := in.RegisteredCountry != nil && *in.RegisteredCountry != country
	if changed {
		if country != "" && (u.IsSpaceowner || u.KYCSubmitted()) {
			return CountryError(models.CountryLockedRule)
		}
		country = *in.RegisteredCountry
	}
	phone := deref(in.Phone)
	if in.Phone == nil && changed {
		phone = savedPhone(u)
	}
	if country == "" || phone == "" || (!changed && phone == deref(u.Phone)) {
		return nil
	}
	normalized, same, err := phoneFor(country, phone, u)
	if err != nil {
		return err
	}
	if in.Phone = &normalized; same {
		in.Phone = nil // Tetap terverifikasi.
	}
	return nil
}

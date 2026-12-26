package models

import (
	"regexp"
	"strings"

	"lockinspace/auth-service/internal/config"
)

const (
	contactPhoneRule    = "Nomor kontak harus diawali 0 atau kode negara, contoh +62 812 3456 7890"
	maxContactEmail     = 150
)

var (
	contactNoise   = strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", ".", "")
	contactPhoneRe = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)
)

// NormalizeContactPhone mengubah nomor kontak publik menjadi format internasional tanpa spasi. Nomor lokal (0...) memakai kode negara
// itu. Beda dengan NormalizePhone, telepon kantor dan nomor negara lain juga diterima. Sama dengan di space-service.
func NormalizeContactPhone(countryCode, phone string) (string, bool) {
	c, _ := config.CountryByCode(countryCode)
	s := contactNoise.Replace(strings.TrimSpace(phone))
	if local, ok := strings.CutPrefix(s, "0"); ok {
		s = c.Phone.Prefix + local
	} else if strings.HasPrefix("+"+s, c.Phone.Prefix) {
		s = "+" + s
	}
	s = strings.Replace(s, c.Phone.Prefix+"0", c.Phone.Prefix, 1) // +62 (0)812 ...
	return s, contactPhoneRe.MatchString(s)
}

// BrandInput mengubah profil brand di /owner/profile. Field yang tidak dikirim (nil) tidak diubah, yang kosong dihapus.
// Telepon dan email pribadi sengaja tidak ada di sini, jadi tidak bisa ikut berubah.
type BrandInput struct {
	OwnerDisplayName  *string `json:"owner_display_name" binding:"omitempty,max=1000"`
	OwnerContactPhone *string `json:"owner_contact_phone" binding:"omitempty,max=100"`
	OwnerContactEmail *string `json:"owner_contact_email" binding:"omitempty,max=1000"`
}

// Normalize merapikan input milik u lalu mengembalikan daftar masalah (kosong berarti valid).
func (in *BrandInput) Normalize(u User) []string {
	errs := (&ProfileInput{OwnerDisplayName: in.OwnerDisplayName, Official: IsAdmin(u.Role)}).Normalize()
	if p := in.OwnerContactPhone; p != nil {
		if *p = strings.TrimSpace(*p); *p != "" {
			country := deref(u.RegisteredCountry)
			if country == "" {
				country = HomeCountry()
			}
			var ok bool
			if *p, ok = NormalizeContactPhone(country, *p); !ok {
				errs = append(errs, contactPhoneRule)
			}
		}
	}
	if e := in.OwnerContactEmail; e != nil {
		if *e = NormalizeLogin(*e); *e != "" && (!validEmail(*e) || len(*e) > maxContactEmail) {
			errs = append(errs, "Format email tidak valid")
		}
	}
	return errs
}

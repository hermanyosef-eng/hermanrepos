package models

import (
	"cmp"
	"regexp"
	"strings"

	"lockinspace/space-service/internal/config"
)

const contactPhoneRule = "Nomor kontak harus diawali 0 atau kode negara, contoh +62 812 3456 7890"

var (
	contactNoise   = strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", ".", "")
	contactPhoneRe = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)
)

// NormalizeContactPhone mengubah nomor kontak publik menjadi format internasional tanpa spasi. Nomor lokal (0...) memakai kode negara
// space-nya. Telepon kantor dan nomor negara lain juga diterima. Sama dengan di auth-service.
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

// PublicContact hanya ada di endpoint publik. Isinya kontak yang sengaja dipublikasikan brand; telepon dan email pribadi
// pemiliknya tidak pernah sampai ke service ini.
type PublicContact struct {
	OwnerContactPhone string `json:"owner_contact_phone"`
	OwnerContactEmail string `json:"owner_contact_email"`
	// PublicPhone adalah nomor yang ditampilkan: nomor lokasi, lalu nomor brand kalau lokasinya tidak punya.
	PublicPhone string `json:"public_phone"`
}

// Publish melengkapi space dengan kontak publiknya. Space yang tidak bisa dibooking, misalnya karena pemiliknya nonaktif,
// tidak menampilkan kontak apa pun. owner nil kalau auth-service tidak menjawab.
func (s *Space) Publish(owner *Owner) {
	s.PublicContact = &PublicContact{}
	if !s.IsAvailable {
		s.ContactPhone = ""
		return
	}
	if owner != nil {
		s.OwnerContactPhone, s.OwnerContactEmail = owner.ContactPhone, owner.ContactEmail
	}
	s.PublicPhone = cmp.Or(s.ContactPhone, s.OwnerContactPhone)
}

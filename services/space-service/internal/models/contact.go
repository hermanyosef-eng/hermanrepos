package models

import (
	"regexp"
	"strings"

	"lockinspace/space-service/internal/config"
)

const contactPhoneRule = "Nomor kontak harus diawali 0 atau kode negara, contoh +62 812 3456 7890"

var (
	contactNoise   = strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", ".", "")
	contactPhoneRe = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)
)

// NormalizeContactPhone mengubah nomor kontak menjadi format internasional tanpa spasi. Nomor lokal (0...) memakai kode negara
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

// Public menghapus nomor lokasi sebelum space dikirim ke publik. Customer baru melihatnya di booking yang sudah dibayar,
// supaya transaksinya tidak pindah ke luar LockinSpace.
func (s *Space) Public() { s.ContactPhone = "" }

const contactTextRule = "Judul, deskripsi, dan nama host tidak boleh berisi nomor telepon, email, atau link chat. Isi nomornya di kolom kontak"

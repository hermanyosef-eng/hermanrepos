package models

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// OfficialName dipakai admin di depan publik, kecuali sebagai host kalau nama brand-nya diisi. Nama asli dan foto admin tidak pernah ditampilkan.
	OfficialName = "LockinSpace Official"
	// DefaultHost dipakai space owner yang belum mengisi nama host.
	DefaultHost = "Host LockinSpace"

	maxCustomerAlias = 80
	maxHostAlias     = 100
)

const (
	customerAliasRule = "Nama alias customer harus 2 sampai 80 karakter"
	hostAliasRule     = "Nama host harus 2 sampai 100 karakter"
	aliasMarkupRule   = "Nama alias tidak boleh berisi tanda < atau >"
	aliasReservedRule = "Nama alias tidak boleh memakai nama LockinSpace"
)

// PublicName adalah nama user sebagai customer di mata user lain. Nama aslinya disingkat kalau aliasnya belum diisi.
func (u User) PublicName() string {
	switch {
	case IsAdmin(u.Role):
		return OfficialName
	case deref(u.CustomerDisplayName) != "":
		return *u.CustomerDisplayName
	case u.FullName == DeletedName:
		return DeletedName
	}
	return shortName(u.FullName)
}

// HostName adalah nama user sebagai pemilik space. spaceHost adalah nama host yang diisi khusus untuk space itu, boleh kosong.
func (u User) HostName(spaceHost string) string {
	switch {
	case spaceHost != "":
		return spaceHost
	case deref(u.OwnerDisplayName) != "":
		return *u.OwnerDisplayName
	case IsAdmin(u.Role):
		return OfficialName
	}
	return DefaultHost
}

// PublicAvatar mengosongkan foto admin, supaya akun pribadinya tidak dikenali lewat fotonya.
func (u User) PublicAvatar() *string {
	if IsAdmin(u.Role) {
		return nil
	}
	return u.AvatarURL
}

// shortName menyingkat "Andi Saputra" menjadi "Andi S.". Nama satu kata, termasuk nama Jepang dan Mandarin tanpa spasi,
// menjadi "A***" karena nama itu sudah lengkap.
func shortName(full string) string {
	words := strings.Fields(full)
	if len(words) == 0 {
		return ""
	}
	if len(words) == 1 {
		return initial(words[0]) + "***"
	}
	return words[0] + " " + initial(words[len(words)-1]) + "."
}

func initial(word string) string {
	r, _ := utf8.DecodeRuneInString(word)
	return string(unicode.ToUpper(r))
}

// CleanAlias merapatkan spasi dan membuang karakter tak terlihat, termasuk yang membalik arah tulisan.
// Salinannya ada di space-service untuk nama host per space.
func CleanAlias(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		if !unicode.IsPrint(r) {
			return -1
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

// checkAlias: official berarti pemiliknya admin, yang boleh memakai nama LockinSpace.
func checkAlias(s string, limit int, lengthRule string, official bool) []string {
	if s == "" {
		return nil
	}
	var errs []string
	if n := utf8.RuneCountInString(s); n < 2 || n > limit {
		errs = append(errs, lengthRule)
	}
	if strings.ContainsAny(s, "<>") {
		errs = append(errs, aliasMarkupRule)
	}
	if !official && reservedAlias(s) {
		errs = append(errs, aliasReservedRule)
	}
	return errs
}

// reservedAlias mencegah user menyamar sebagai akun resmi. Spasi dan tanda baca diabaikan.
func reservedAlias(s string) bool {
	letters := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
	return strings.Contains(letters, "lockinspace")
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

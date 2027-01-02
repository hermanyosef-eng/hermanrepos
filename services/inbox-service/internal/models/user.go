package models

import (
	"net/mail"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// User adalah data akun yang dibutuhkan inbox, dikirim auth-service lewat /internal.
type User struct {
	ID               string  `json:"id"`
	FullName         string  `json:"full_name"`
	Role             string  `json:"role"`
	DisplayName      *string `json:"display_name"`
	OwnerDisplayName *string `json:"owner_display_name"`
	AvatarURL        *string `json:"avatar_url"`
	IsActive         bool    `json:"is_active"`
}
const (
	RoleCustomer   = "customer"
	// RoleSpaceowner hanya dipakai sebagai masukan dan filter: akunnya disimpan sebagai customer dengan IsSpaceowner = true.
	RoleSpaceowner = "spaceowner"
	RoleCoAdmin    = "co_admin"
	RoleSuperadmin = "superadmin"
)

const (
	// OfficialName dipakai admin yang belum mengisi alias atau nama tokonya. Nama asli dan foto admin tidak pernah ditampilkan.
	OfficialName = "LockinSpace Official"
	// DefaultHost dipakai space owner yang belum mengisi nama host.
	DefaultHost = "Host LockinSpace"
	// DeletedName adalah nama akun yang sudah dihapus pemiliknya.
	DeletedName = "Deleted User"
	// Alasan admin belum boleh memakai area admin, sama dengan di auth-service.
	GatePassword = "PASSWORD_CHANGE_REQUIRED"
	GateKYC      = "KYC_REQUIRED"
	// Status verifikasi identitas di event kyc.reviewed.
	KYCVerified = "VERIFIED"
	KYCRejected = "REJECTED"
)

func IsAdmin(role string) bool { return role == RoleSuperadmin || role == RoleCoAdmin }

// CanManage: superadmin boleh mengelola semua akun. co_admin hanya akunnya sendiri dan akun non-admin.
func (u User) CanManage(target User) bool {
	switch {
	case !u.IsActive:
		return false
	case u.Role == RoleSuperadmin:
		return true
	default:
		return u.Role == RoleCoAdmin && (u.ID == target.ID || !IsAdmin(target.Role))
	}
}

// PublicName adalah alias pribadi user, sama untuk customer dan admin. Kalau kosong, nama asli customer disingkat.
func (u User) PublicName() string {
	switch {
	case deref(u.DisplayName) != "":
		return *u.DisplayName
	case IsAdmin(u.Role):
		return OfficialName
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

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func validName(s string) bool {
	n := utf8.RuneCountInString(s)
	return n >= 2 && n <= 100
}

func validEmail(s string) bool {
	a, err := mail.ParseAddress(s)
	return err == nil && a.Address == s
}

var phoneRe = regexp.MustCompile(`^\+?[0-9][0-9 ()-]{6,18}$`)

// Symbols adalah penulisan mata uang yang didukung.
var Symbols = map[string]string{"IDR": "Rp", "AUD": "A$", "JPY": "¥", "MYR": "RM", "SGD": "S$"}

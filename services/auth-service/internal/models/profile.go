package models

import (
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// UserView adalah data user yang aman dikirim ke client; hash password tidak ada di sini.
type UserView struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Username  *string   `json:"username"`
	Email     string    `json:"email"`
	Location  *string   `json:"location"`
	Phone     *string   `json:"phone"`
	Role      string    `json:"role"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`

	IsSpaceowner bool    `json:"is_spaceowner"`
	BusinessName *string `json:"business_name"`
	AvatarURL    *string `json:"avatar_url"`

	RegisteredCountry *string `json:"registered_country"`
}

// UserSummary dikirim ke service lain lewat endpoint internal.
type UserSummary struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	IsActive     bool    `json:"is_active"`
	BusinessName *string `json:"business_name"`
	AvatarURL    *string `json:"avatar_url"`
	KYCVerified  bool    `json:"kyc_verified"` // syarat menerima payout; superadmin tidak perlu KYC
	RegisteredCountry *string `json:"registered_country"` // space-nya harus di negara ini
}

// Profile adalah UserView milik user yang sedang login.
type Profile struct {
	UserView
	IsVerified       bool    `json:"is_verified"`
	PhoneVerified    bool    `json:"phone_verified"`
	ProfileCompleted bool    `json:"profile_completed"`
	HasPassword      bool    `json:"has_password"` // false untuk akun yang dibuat lewat Google atau Apple
	KYCStatus        *string `json:"kyc_status"`
	// Hanya co_admin yang password-nya punya masa berlaku.
	PasswordExpiresAt *time.Time `json:"password_expires_at"`
}

func (u User) View() UserView {
	return UserView{u.ID, u.FullName, u.Username, u.Email, u.Location, u.Phone, u.Role, u.IsActive, u.CreatedAt,
		u.IsSpaceowner, u.BusinessName, u.AvatarURL, u.RegisteredCountry}
}

func (u User) Profile() Profile {
	p := Profile{u.View(), u.IsVerified, u.PhoneVerified, u.ProfileCompleted, u.PasswordHash != "", u.KYCStatus, nil}
	if u.Role == RoleCoAdmin {
		p.PasswordExpiresAt = u.PasswordExpiresAt
	}
	return p
}

// ProfileInput: field yang tidak dikirim (nil) tidak diubah. Phone, Location, dan BusinessName kosong berarti dihapus.
type ProfileInput struct {
	Name     *string `json:"name" binding:"omitempty,max=500"`
	Email    *string `json:"email" binding:"omitempty,max=254"`
	Phone    *string `json:"phone" binding:"omitempty,max=100"`
	Location *string `json:"location" binding:"omitempty,max=1000"`
	// Nama yang tampil di detail space. Kalau kosong, yang tampil nama user.
	BusinessName *string `json:"business_name" binding:"omitempty,max=1000"`
	// Tidak bisa diganti lagi setelah identitas dikirim.
	RegisteredCountry *string `json:"registered_country" binding:"omitempty,max=8"`
}

var phoneRe = regexp.MustCompile(`^\+?[0-9][0-9 ()-]{6,18}$`)

// Normalize merapikan input lalu mengembalikan daftar masalah (kosong berarti valid).
func (in *ProfileInput) Normalize() []string {
	var errs []string
	for _, p := range []*string{in.Name, in.Phone, in.Location, in.BusinessName} {
		if p != nil {
			*p = strings.TrimSpace(*p)
		}
	}
	if in.Name != nil && !validName(*in.Name) {
		errs = append(errs, "Nama harus 2 sampai 100 karakter")
	}
	if in.Email != nil {
		*in.Email = NormalizeLogin(*in.Email)
		if !validEmail(*in.Email) {
			errs = append(errs, "Format email tidak valid")
		}
	}
	if in.Phone != nil && *in.Phone != "" && !phoneRe.MatchString(*in.Phone) {
		errs = append(errs, "Nomor telepon harus 7 sampai 20 karakter, contoh 0812 3456 7890")
	}
	if in.RegisteredCountry != nil && !ValidCountry(*in.RegisteredCountry) {
		errs = append(errs, countryRule())
	}
	if in.Location != nil && utf8.RuneCountInString(*in.Location) > 120 {
		errs = append(errs, "Lokasi maksimal 120 karakter")
	}
	if in.BusinessName != nil && *in.BusinessName != "" && !validBusinessName(*in.BusinessName) {
		errs = append(errs, businessNameRule)
	}
	return errs
}

const (
	businessNameRule = "Nama brand atau studio harus 2 sampai 120 karakter"
	locationRequired = "Lokasi wajib diisi"
	PhoneRequired    = "Nomor telepon wajib diisi"
)

func validBusinessName(s string) bool {
	n := utf8.RuneCountInString(s)
	return n >= 2 && n <= 120
}

// SpaceownerInput mengaktifkan mode space owner. Lokasi dan telepon boleh kosong kalau sudah ada di profil.
type SpaceownerInput struct {
	BusinessName string `json:"business_name" binding:"max=1000"`
	Location     string `json:"location" binding:"max=1000"`
	Phone        string `json:"phone" binding:"max=100"`
	// Diisi service: nomornya sama dengan yang tersimpan, jadi verifikasinya tetap berlaku.
	PhoneUnchanged bool `json:"-"`
}

// Normalize merapikan input lalu mengembalikan daftar masalah (kosong berarti valid).
func (in *SpaceownerInput) Normalize(current User) []string {
	errs := (&ProfileInput{Phone: &in.Phone, Location: &in.Location, BusinessName: &in.BusinessName}).Normalize()
	if in.BusinessName == "" {
		errs = append(errs, businessNameRule)
	}
	if in.Location == "" && current.Location == nil {
		errs = append(errs, locationRequired)
	}
	if in.Phone == "" && current.Phone == nil {
		errs = append(errs, PhoneRequired)
	}
	return errs
}

func validName(s string) bool {
	n := utf8.RuneCountInString(s)
	return n >= 2 && n <= 100
}

func validEmail(s string) bool {
	a, err := mail.ParseAddress(s)
	return err == nil && a.Address == s
}

// ValidPassword membatasi 72 byte karena bcrypt hanya memproses 72 byte pertama.
func ValidPassword(s string) bool { return len(s) >= 8 && len(s) <= 72 }

// AdminUserInput menambah field yang hanya boleh diubah admin. Username kosong berarti dihapus.
type AdminUserInput struct {
	ProfileInput
	Username *string `json:"username" binding:"omitempty,max=254"`
	Role     *string `json:"role" binding:"omitempty,max=20"`
}

func (in *AdminUserInput) Normalize() []string {
	errs := in.ProfileInput.Normalize()
	if in.Username != nil {
		*in.Username = NormalizeLogin(*in.Username)
		if *in.Username != "" && !ValidUsername(*in.Username) {
			errs = append(errs, usernameRule)
		}
	}
	if in.Role != nil && !ValidRole(*in.Role) {
		errs = append(errs, "Role harus customer, spaceowner, co_admin, atau superadmin")
	}
	return errs
}

// AcceptInvitationInput membuat akun co_admin dari undangan. Email-nya diambil dari undangan, bukan dari input.
type AcceptInvitationInput struct {
	Token    string `json:"token" binding:"max=128"`
	FullName string `json:"full_name" binding:"max=500"`
	Username string `json:"username" binding:"max=254"` // opsional
	Password string `json:"password" binding:"max=1024"`
}

func (in *AcceptInvitationInput) Normalize() []string {
	var errs []string
	in.FullName = strings.TrimSpace(in.FullName)
	in.Username = NormalizeLogin(in.Username)
	if !validName(in.FullName) {
		errs = append(errs, "Nama harus 2 sampai 100 karakter")
	}
	if in.Username != "" && !ValidUsername(in.Username) {
		errs = append(errs, usernameRule)
	}
	if !ValidPassword(in.Password) {
		errs = append(errs, "Password harus 8 sampai 72 karakter")
	}
	return errs
}

// NormalizeEmail merapikan email dan memeriksa formatnya.
func NormalizeEmail(s string) (string, bool) {
	s = NormalizeLogin(s)
	return s, validEmail(s)
}

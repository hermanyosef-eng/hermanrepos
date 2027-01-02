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

	IsSpaceowner        bool    `json:"is_spaceowner"`
	DisplayName *string `json:"display_name"`
	OwnerDisplayName    *string `json:"owner_display_name"`
	OwnerContactPhone   *string `json:"owner_contact_phone"`
	OwnerContactEmail   *string `json:"owner_contact_email"`
	AvatarURL           *string `json:"avatar_url"`

	RegisteredCountry *string `json:"registered_country"`
	PartnerCapabilities []string `json:"partner_capabilities"`
}

// UserSummary dikirim ke service lain lewat endpoint internal. Name adalah nama asli: hanya untuk admin, pemilik booking,
// dan dokumen resmi. Untuk publik pakai PublicName, HostName, dan PublicAvatarURL.
type UserSummary struct {
	ID                string  `json:"id"`
	Name              string  `json:"name"`
	PublicName        string  `json:"public_name"`
	HostName          string  `json:"host_name"`
	PublicAvatarURL   *string `json:"public_avatar_url"`
	IsActive          bool    `json:"is_active"`
	KYCVerified       bool    `json:"kyc_verified"`       // syarat menerima payout; superadmin tidak perlu KYC
	RegisteredCountry *string `json:"registered_country"` // space-nya harus di negara ini
	// Kontak brand untuk customer yang sudah membayar; kosong untuk akun nonaktif. Telepon dan email pribadi sengaja tidak dikirim ke service lain.
	ContactPhone string `json:"contact_phone"`
	ContactEmail string `json:"contact_email"`
}

func (u User) Summary() UserSummary {
	s := UserSummary{u.ID, u.FullName, u.PublicName(), u.HostName(""), u.PublicAvatar(), u.IsActive,
		u.Role == RoleSuperadmin || deref(u.KYCStatus) == KYCVerified, u.RegisteredCountry, "", ""}
	if u.IsActive {
		s.ContactPhone, s.ContactEmail = deref(u.OwnerContactPhone), deref(u.OwnerContactEmail)
	}
	return s
}

// Profile adalah UserView milik user yang sedang login.
type Profile struct {
	UserView
	// Hanya untuk pemiliknya, jadi tidak ada di UserView.
	ResidentialAddress *string `json:"residential_address"`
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
		u.IsSpaceowner, u.DisplayName, u.OwnerDisplayName, u.OwnerContactPhone, u.OwnerContactEmail, u.AvatarURL, u.RegisteredCountry, u.PartnerCapabilities()}
}

func (u User) Profile() Profile {
	p := Profile{u.View(), u.ResidentialAddress, u.IsVerified, u.PhoneVerified, u.ProfileCompleted, u.PasswordHash != "", u.KYCStatus, nil}
	if u.Role == RoleCoAdmin {
		p.PasswordExpiresAt = u.PasswordExpiresAt
	}
	return p
}

// ProfileInput: field yang tidak dikirim (nil) tidak diubah. Phone, Location, dan kedua alias yang kosong berarti dihapus.
type ProfileInput struct {
	// Nama asli. Terkunci setelah KYC terverifikasi.
	Name     *string `json:"name" binding:"omitempty,max=500"`
	Email    *string `json:"email" binding:"omitempty,max=254"`
	Phone    *string `json:"phone" binding:"omitempty,max=100"`
	Location *string `json:"location" binding:"omitempty,max=1000"`
	ResidentialAddress *string `json:"residential_address" binding:"omitempty,max=2000"`
	// Alias pribadi di ulasan, chat, dan balasan tiket. Kalau kosong, lihat User.PublicName.
	DisplayName *string `json:"display_name" binding:"omitempty,max=1000"`
	// Nama di halaman space, balasan ulasan, dan chat sebagai pemilik space. Kalau kosong, yang tampil DefaultHost, atau OfficialName untuk admin.
	OwnerDisplayName *string `json:"owner_display_name" binding:"omitempty,max=1000"`
	// Tidak bisa diganti lagi setelah identitas dikirim.
	RegisteredCountry *string `json:"registered_country" binding:"omitempty,max=8"`
	// Diisi handler: pemilik profilnya admin, jadi alias dan nama tokonya boleh memuat LockinSpace.
	Official bool `json:"-"`
}

var phoneRe = regexp.MustCompile(`^\+?[0-9][0-9 ()-]{6,18}$`)

// Normalize merapikan input lalu mengembalikan daftar masalah (kosong berarti valid).
func (in *ProfileInput) Normalize() []string {
	var errs []string
	for _, p := range []*string{in.Name, in.Phone, in.Location, in.ResidentialAddress} {
		if p != nil {
			*p = strings.TrimSpace(*p)
		}
	}
	for _, p := range []*string{in.DisplayName, in.OwnerDisplayName} {
		if p != nil {
			*p = CleanAlias(*p)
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
	if utf8.RuneCountInString(deref(in.ResidentialAddress)) > maxAddress {
		errs = append(errs, "Alamat maksimal 500 karakter")
	}
	errs = append(errs, checkAlias(deref(in.DisplayName), maxAlias, aliasRule, in.Official)...)
	return append(errs, checkAlias(deref(in.OwnerDisplayName), maxHostAlias, hostAliasRule, in.Official)...)
}

const (
	locationRequired = "Lokasi wajib diisi"
	PhoneRequired    = "Nomor telepon wajib diisi"
)

// SpaceownerInput mengaktifkan mode space owner. Lokasi dan telepon boleh kosong kalau sudah ada di profil.
type SpaceownerInput struct {
	OwnerDisplayName string `json:"owner_display_name" binding:"max=1000"`
	Location         string `json:"location" binding:"max=1000"`
	Phone            string `json:"phone" binding:"max=100"`
	// Diisi service: nomornya sama dengan yang tersimpan, jadi verifikasinya tetap berlaku.
	PhoneUnchanged bool `json:"-"`
}

// Normalize merapikan input lalu mengembalikan daftar masalah (kosong berarti valid).
func (in *SpaceownerInput) Normalize(current User) []string {
	errs := (&ProfileInput{Phone: &in.Phone, Location: &in.Location, OwnerDisplayName: &in.OwnerDisplayName}).Normalize()
	if in.OwnerDisplayName == "" {
		errs = append(errs, hostAliasRule)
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

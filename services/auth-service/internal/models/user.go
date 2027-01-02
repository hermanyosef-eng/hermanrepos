// Package models berisi entitas dan validasi domain auth.
package models

import (
	"regexp"
	"strings"
	"time"
)

const (
	RoleCustomer   = "customer"
	// RoleSpaceowner hanya dipakai sebagai masukan dan filter: akunnya disimpan sebagai customer dengan IsSpaceowner = true.
	RoleSpaceowner = "spaceowner"
	RoleCoAdmin    = "co_admin"
	RoleSuperadmin = "superadmin"
)

func IsAdmin(role string) bool { return role == RoleSuperadmin || role == RoleCoAdmin }

func ValidRole(role string) bool { return role == RoleCustomer || role == RoleSpaceowner || IsAdmin(role) }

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

// Tanpa "@", jadi username tidak pernah tertukar dengan email saat login. Sama dengan CHECK di schema.sql.
var usernameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_.]{2,29}$`)

const usernameRule = "Username harus 3 sampai 30 karakter: huruf, angka, titik, atau garis bawah"

func ValidUsername(s string) bool { return usernameRe.MatchString(s) }

type User struct {
	ID           string    `json:"id"`
	FullName     string    `json:"full_name"`
	Username     *string   `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Phone        *string   `json:"-"`
	Location     *string   `json:"-"`
	// Alamat tempat tinggal sekarang; boleh beda dari alamat di KTP.
	ResidentialAddress *string `json:"-"`
	Role         string    `json:"role"`
	IsVerified   bool      `json:"is_verified"` // email sudah dikonfirmasi
	PhoneVerified bool     `json:"phone_verified"`
	// false hanya untuk akun Google/Apple yang belum mengisi username, telepon, dan lokasi.
	ProfileCompleted bool  `json:"profile_completed"`
	// IsSpaceowner: boleh menyewakan space. Customer yang mengaktifkannya tetap ber-role customer.
	IsSpaceowner bool      `json:"is_spaceowner"`
	// Nama yang dilihat user lain. FullName hanya untuk pemiliknya, admin, dan dokumen resmi.
	DisplayName *string `json:"display_name"`
	OwnerDisplayName    *string `json:"owner_display_name"`
	// Kontak brand untuk customer yang sudah membayar. Phone dan Email di atas pribadi.
	OwnerContactPhone *string `json:"-"`
	OwnerContactEmail *string `json:"-"`
	AvatarURL    *string   `json:"avatar_url"`
	// ID, AU, atau JP. nil sampai user memilihnya atau mengirim identitas; setelah itu telepon, dokumen, dan space-nya terkunci ke negara ini.
	RegisteredCountry *string `json:"registered_country"`
	CreatedAt    time.Time `json:"created_at"`
	// nil berarti password belum pernah diganti.
	PasswordChangedAt *time.Time `json:"-"`
	ActiveSession     string     `json:"-"` // sesi admin yang berlaku; login baru menggantinya
	SessionSeenAt     *time.Time `json:"-"` // aktivitas terakhir sesi admin
	IsActive          bool       `json:"-"`
	// Kebijakan password, hanya dipakai untuk co_admin.
	MustChangePassword bool       `json:"-"`
	PasswordExpiresAt  *time.Time `json:"-"`
	KYCStatus          *string    `json:"-"` // status pengajuan terakhir
	// Baris partner_capabilities; nil berarti belum punya baris. Baca lewat PartnerCapabilities.
	GrantedCapabilities []string `json:"-"`
	// Diisi saat sesi dibuat, supaya browser tahu menu mitra mana yang ditampilkan.
	Capabilities []string `json:"partner_capabilities,omitempty"`
	KYCCountry         *string    `json:"-"` // negara dokumen di pengajuan terakhir
}

type RegisterInput struct {
	FullName string `json:"full_name" binding:"max=500"` // nama asli
	Username string `json:"username" binding:"max=254"` // opsional
	Email    string `json:"email" binding:"max=254"`
	Password string `json:"password" binding:"max=1024"`
	Role     string `json:"role" binding:"max=20"`
	// Hanya untuk PROVIDER. Kosong berarti negara deployment ini.
	RegisteredCountry string `json:"registered_country" binding:"max=8"`
	// Nama toko atau brand studio. Wajib untuk PROVIDER, diabaikan untuk RENTER.
	OwnerDisplayName string `json:"owner_display_name" binding:"max=1000"`
	// Diisi Normalize dari Role.
	IsSpaceowner bool `json:"-"`
}

// Normalize merapikan input lalu mengembalikan daftar masalah (kosong berarti valid).
func (in *RegisterInput) Normalize() []string {
	var errs []string
	in.FullName = strings.TrimSpace(in.FullName)
	in.Email = NormalizeLogin(in.Email)
	in.Username = NormalizeLogin(in.Username)
	if !validName(in.FullName) {
		errs = append(errs, "Nama harus 2 sampai 100 karakter")
	}
	if !validEmail(in.Email) {
		errs = append(errs, "Format email tidak valid")
	}
	if in.Username != "" && !ValidUsername(in.Username) {
		errs = append(errs, usernameRule)
	}
	if !ValidPassword(in.Password) {
		errs = append(errs, "Password harus 8 sampai 72 karakter")
	}
	// Admin sengaja tidak bisa mendaftar di sini: superadmin dari seed, co_admin dari undangan.
	switch in.Role {
	case "RENTER", RoleCustomer:
		in.Role, in.IsSpaceowner = RoleCustomer, false
		in.RegisteredCountry, in.OwnerDisplayName = "", "" // Dipilih saat onboarding.
	case "PROVIDER", RoleSpaceowner:
		// Satu akun untuk dua peran: tetap customer supaya bisa booking, dengan nama asli yang sama.
		in.Role, in.IsSpaceowner = RoleCustomer, true
		if in.OwnerDisplayName = CleanAlias(in.OwnerDisplayName); in.OwnerDisplayName == "" {
			errs = append(errs, hostAliasRule)
		}
		errs = append(errs, checkAlias(in.OwnerDisplayName, maxHostAlias, hostAliasRule, false)...)
		if in.RegisteredCountry == "" {
			in.RegisteredCountry = HomeCountry()
		}
		if !ValidCountry(in.RegisteredCountry) {
			errs = append(errs, countryRule())
		}
	default:
		errs = append(errs, "Role harus RENTER atau PROVIDER")
	}
	return errs
}

// SeedAccount adalah akun bawaan untuk development.
type SeedAccount struct {
	ID       string // kosong berarti dibuatkan
	FullName string
	Username string
	Email    string
	Role     string
	// Terisi berarti akunnya juga space owner.
	OwnerDisplayName    string
	DisplayName string
	// Nama asli di seed versi lama. Akun yang masih memakainya ikut diperbarui.
	OldFullName string
}

// NormalizeLogin merapikan email atau username; keduanya disimpan dalam huruf kecil.
func NormalizeLogin(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// SimulationAccount adalah satu akun di docs/seed/simulation.json. KYC hanya terisi untuk space owner.
type SimulationAccount struct {
	Username         string `json:"username"`
	Email            string `json:"email"`
	Role             string `json:"role"`
	FullName         string `json:"full_name"`
	DisplayName      string `json:"display_name"`
	OwnerDisplayName string `json:"owner_display_name"`
	Phone            string `json:"phone"`
	IDNumber         string `json:"id_number"`
	BankCode         string `json:"bank_code"`
	AccountNumber    string `json:"account_number"`

	KYC      *KYC   `json:"-"`
	Reviewer string `json:"-"` // email admin yang tercatat memeriksa KYC
}

// AuthCode adalah kode sekali pakai untuk masuk, reset password, atau mengenali browser baru.
type AuthCode struct {
	ID, UserID, Purpose, Channel, CodeHash string
	ExpiresAt, CreatedAt                   time.Time
	Attempts                               int
}

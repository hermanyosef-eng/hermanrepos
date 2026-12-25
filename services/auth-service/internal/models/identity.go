package models

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	ChannelEmail    = "email"
	ChannelWhatsApp = "whatsapp"

	KYCPending  = "PENDING"
	KYCVerified = "VERIFIED"
	KYCRejected = "REJECTED"

	// Alasan area admin tertutup untuk co_admin. Dikirim sebagai kode error supaya frontend membuka halaman yang tepat.
	GatePassword = "PASSWORD_CHANGE_REQUIRED"
	GateKYC      = "KYC_REQUIRED"
)

// PasswordChangeRequired hanya berlaku untuk co_admin: password dari undangan, atau yang umurnya sudah lewat 30 hari.
func (u User) PasswordChangeRequired(now time.Time) bool {
	return u.Role == RoleCoAdmin && (u.MustChangePassword || (u.PasswordExpiresAt != nil && !u.PasswordExpiresAt.After(now)))
}

// KYCSubmitted: pengajuan yang ditolak dianggap belum ada, karena harus dikirim ulang.
func (u User) KYCSubmitted() bool {
	return u.KYCStatus != nil && (*u.KYCStatus == KYCPending || *u.KYCStatus == KYCVerified)
}

// AdminGate mengembalikan kode alasan akun ini belum boleh memakai area admin, atau kosong. Superadmin tidak pernah tertahan.
func (u User) AdminGate(now time.Time) string {
	switch {
	case u.Role != RoleCoAdmin:
		return ""
	case u.PasswordChangeRequired(now):
		return GatePassword
	case !u.KYCSubmitted():
		return GateKYC
	}
	return ""
}

// ProfileCompletion melengkapi akun yang dibuat lewat Google atau Apple.
type ProfileCompletion struct {
	Username string `json:"username"`
	Phone    string `json:"phone"`
	Location string `json:"location"`
}

func (in *ProfileCompletion) Normalize() []string {
	errs := (&ProfileInput{Phone: &in.Phone, Location: &in.Location}).Normalize()
	in.Username = NormalizeLogin(in.Username)
	if !ValidUsername(in.Username) {
		errs = append(errs, usernameRule)
	}
	if in.Phone == "" {
		errs = append(errs, phoneRequired)
	}
	if in.Location == "" {
		errs = append(errs, locationRequired)
	}
	return errs
}

// OTP adalah satu kode yang dikirim. Kode aslinya tidak pernah disimpan.
type OTP struct {
	ID, UserID, Channel, Target, CodeHash string
	ExpiresAt                             time.Time
	VerifiedAt                            *time.Time
}

var nikRe = regexp.MustCompile(`^[0-9]{16}$`)

// ValidNIK: NIK selalu 16 digit.
func ValidNIK(s string) bool { return nikRe.MatchString(s) }

// KYCInput memuat nama file hasil POST /kyc/files. Photo360 berisi foto dari depan, kiri, dan kanan.
type KYCInput struct {
	NIK       string   `json:"nik"`
	KTPImage  string   `json:"ktp_image"`
	SelfieKTP string   `json:"selfie_ktp"`
	Photo360  []string `json:"photo_360"`
}

func (in *KYCInput) Normalize() []string {
	var errs []string
	in.NIK = strings.TrimSpace(in.NIK)
	if !ValidNIK(in.NIK) {
		errs = append(errs, "NIK harus 16 digit angka")
	}
	if in.KTPImage == "" {
		errs = append(errs, "Foto KTP wajib diupload")
	}
	if in.SelfieKTP == "" {
		errs = append(errs, "Selfie bersama KTP wajib diupload")
	}
	complete := len(in.Photo360) == 3
	for _, name := range in.Photo360 {
		complete = complete && name != ""
	}
	if !complete {
		errs = append(errs, "Foto 360° wajib lengkap: depan, kiri, dan kanan")
	}
	return errs
}

// Files mengembalikan semua nama file yang dirujuk.
func (in KYCInput) Files() []string { return append([]string{in.KTPImage, in.SelfieKTP}, in.Photo360...) }

// KYC adalah satu pengajuan. Kolom foto berisi path API yang butuh token, bukan alamat publik.
type KYC struct {
	ID              string     `json:"id"`
	UserID          string     `json:"user_id"`
	NIK             string     `json:"nik"`
	KTPImageURL     string     `json:"ktp_image_url"`
	SelfieKTPURL    string     `json:"selfie_ktp_url"`
	Photo360URL     []string   `json:"photo_360_url"`
	Status          string     `json:"status"`
	RejectionReason *string    `json:"rejection_reason"`
	ReviewedBy      *string    `json:"reviewed_by"`
	SubmittedAt     time.Time  `json:"submitted_at"`
	ReviewedAt      *time.Time `json:"reviewed_at"`
}

// Masked menyembunyikan NIK kecuali empat digit terakhir. Dipakai untuk pemiliknya; hanya admin yang butuh NIK lengkap.
func (k KYC) Masked() KYC {
	k.NIK = maskNumber(k.NIK)
	return k
}

// KYCReview adalah pengajuan beserta pengirimnya, untuk antrean admin.
type KYCReview struct {
	KYC
	UserName  string `json:"user_name"`
	UserEmail string `json:"user_email"`
	UserRole  string `json:"user_role"`
}

// KYCDecision adalah keputusan admin. Alasan hanya disimpan untuk penolakan.
type KYCDecision struct {
	Status string `json:"status"`
	Reason string `json:"reason"`
}

func (d *KYCDecision) Normalize() []string {
	d.Reason = strings.TrimSpace(d.Reason)
	switch d.Status {
	case KYCVerified:
		d.Reason = ""
	case KYCRejected:
		if n := utf8.RuneCountInString(d.Reason); n < 5 || n > 500 {
			return []string{"Alasan harus 5 sampai 500 karakter"}
		}
	default:
		return []string{"Status harus VERIFIED atau REJECTED"}
	}
	return nil
}

type Bank struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// BankAccount: AccountNumber lengkap hanya ada di database dan saat dikirim ke PaymentProvider.
type BankAccount struct {
	ID            string    `json:"id"`
	BankCode      string    `json:"bank_code"`
	BankName      string    `json:"bank_name"`
	AccountNumber string    `json:"account_number"`
	HolderName    string    `json:"account_holder_name"`
	IsVerified    bool      `json:"is_verified"`
	IsPrimary     bool      `json:"is_primary"`
	ProviderRef   string    `json:"-"`
	CreatedAt     time.Time `json:"created_at"`
}

func (b BankAccount) Masked() BankAccount {
	b.AccountNumber = maskNumber(b.AccountNumber)
	return b
}

func maskNumber(s string) string {
	if len(s) <= 4 {
		return s
	}
	return strings.Repeat("•", len(s)-4) + s[len(s)-4:]
}

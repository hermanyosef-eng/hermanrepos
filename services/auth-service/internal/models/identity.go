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
	Username string `json:"username" binding:"max=254"`
	Phone    string `json:"phone" binding:"max=100"`
	Location string `json:"location" binding:"max=1000"`
}

func (in *ProfileCompletion) Normalize() []string {
	errs := (&ProfileInput{Phone: &in.Phone, Location: &in.Location}).Normalize()
	in.Username = NormalizeLogin(in.Username)
	if !ValidUsername(in.Username) {
		errs = append(errs, usernameRule)
	}
	if in.Phone == "" {
		errs = append(errs, PhoneRequired)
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

const (
	DocKTP           = "KTP"
	DocPassport      = "PASSPORT"
	DocDriverLicense = "DRIVER_LICENSE"
	DocPhotoID       = "PHOTO_ID"
	DocMyNumber      = "MY_NUMBER"
	DocResidenceCard = "RESIDENCE_CARD"
)

// idFormat adalah bentuk nomor satu jenis dokumen, dan kalimat yang menjelaskannya.
type idFormat struct {
	re   *regexp.Regexp
	rule string
}

var (
	nikFormat       = idFormat{regexp.MustCompile(`^[0-9]{16}$`), "NIK harus 16 digit angka"}
	passportFormat  = idFormat{regexp.MustCompile(`^[A-Z0-9]{6,9}$`), "Nomor paspor harus 6 sampai 9 huruf atau angka"}
	auFormat        = idFormat{regexp.MustCompile(`^[A-Z0-9]{6,12}$`), "Nomor dokumen harus 6 sampai 12 huruf atau angka"}
	jpFormat        = idFormat{regexp.MustCompile(`^[0-9]{12}$`), "Nomor dokumen harus 12 digit angka"}
	residenceFormat = idFormat{regexp.MustCompile(`^[A-Z0-9]{12}$`), "Nomor kartu residen harus 12 huruf atau angka"}

	// Dokumen yang diterima per negara. Sama dengan DOCUMENTS di frontend/src/lib/identityDocs.ts.
	idFormats = map[string]map[string]idFormat{
		"ID": {DocKTP: nikFormat, DocPassport: passportFormat},
		"AU": {DocDriverLicense: auFormat, DocPhotoID: auFormat, DocPassport: passportFormat},
		"JP": {DocMyNumber: jpFormat, DocDriverLicense: jpFormat, DocResidenceCard: residenceFormat, DocPassport: passportFormat},
	}
)

// checkIDNumber mengembalikan kalimat masalahnya, atau kosong kalau nomornya cocok dengan negara dan jenis dokumen.
func checkIDNumber(country, docType, number string) string {
	docs, ok := idFormats[country]
	if !ok {
		return "Negara dokumen harus ID, AU, atau JP"
	}
	format, ok := docs[docType]
	if !ok {
		return "Jenis dokumen ini tidak diterima untuk negara yang dipilih"
	}
	if !format.re.MatchString(number) {
		return format.rule
	}
	return ""
}

// KYCInput memuat nama file hasil POST /kyc/files. Photo360 berisi foto dari depan, kiri, dan kanan.
type KYCInput struct {
	Country      string   `json:"country" binding:"max=8"`
	DocumentType string   `json:"document_type" binding:"max=32"`
	// Hanya dibutuhkan kalau akunnya belum punya nomor telepon.
	Phone        string   `json:"phone" binding:"max=100"`
	IDNumber     string   `json:"id_number" binding:"max=64"`
	IDDocument   string   `json:"id_document" binding:"max=200"`
	SelfieWithID string   `json:"selfie_with_id" binding:"max=200"`
	Photo360     []string `json:"photo_360" binding:"max=10,dive,max=200"`
}

func (in *KYCInput) Normalize() []string {
	var errs []string
	in.Phone = strings.TrimSpace(in.Phone)
	in.IDNumber = strings.ToUpper(strings.TrimSpace(in.IDNumber))
	if problem := checkIDNumber(in.Country, in.DocumentType, in.IDNumber); problem != "" {
		errs = append(errs, problem)
	}
	if in.IDDocument == "" {
		errs = append(errs, "Foto dokumen identitas wajib diupload")
	}
	if in.SelfieWithID == "" {
		errs = append(errs, "Selfie bersama dokumen identitas wajib diupload")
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
func (in KYCInput) Files() []string { return append([]string{in.IDDocument, in.SelfieWithID}, in.Photo360...) }

// KYC adalah satu pengajuan. Kolom foto berisi path API yang butuh token, bukan alamat publik.
type KYC struct {
	ID              string     `json:"id"`
	UserID          string     `json:"user_id"`
	Country         string     `json:"country"`
	DocumentType    string     `json:"document_type"`
	IDNumber        string     `json:"id_number"`
	IDDocumentURL   string     `json:"id_document_url"`
	SelfieWithIDURL string     `json:"selfie_with_id_url"`
	Photo360URL     []string   `json:"photo_360_url"`
	Status          string     `json:"status"`
	RejectionReason *string    `json:"rejection_reason"`
	ReviewedBy      *string    `json:"reviewed_by"`
	SubmittedAt     time.Time  `json:"submitted_at"`
	ReviewedAt      *time.Time `json:"reviewed_at"`
}

// Masked menyembunyikan nomor dokumen kecuali empat karakter terakhir. Dipakai untuk pemiliknya; hanya admin yang butuh nomor lengkap.
func (k KYC) Masked() KYC {
	k.IDNumber = maskNumber(k.IDNumber)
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
	Status string `json:"status" binding:"max=20"`
	Reason string `json:"reason" binding:"max=5000"`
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

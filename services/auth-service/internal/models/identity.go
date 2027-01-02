package models

import (
	"fmt"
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

// checkIDNumber mengembalikan kalimat masalahnya, atau kosong kalau nomornya cocok dengan negara dan jenis dokumen.
func checkIDNumber(countryCode, docType, number string) string {
	c, ok := country(countryCode)
	if !ok {
		return fmt.Sprintf("Negara dokumen harus %s", region.EnabledCodes())
	}
	d, ok := documentFor(c, docType)
	if !ok {
		return "Jenis dokumen ini tidak diterima untuk negara yang dipilih"
	}
	allowed := "0123456789"
	if !d.Digits {
		allowed += "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	}
	if len(number) < d.Min || len(number) > d.Max || strings.Trim(number, allowed) != "" {
		return d.Rule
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
	// Sesuai dokumen; boleh terisi otomatis dari OCR lalu dikoreksi. Nama yang diisi menggantikan nama asli akun.
	FullName     string   `json:"full_name" binding:"max=500"`
	Address      string     `json:"address" binding:"max=1000"`
	Details      KTPDetails `json:"details"`
	IDDocument   string   `json:"id_document" binding:"max=200"`
	SelfieWithID string   `json:"selfie_with_id" binding:"max=200"`
	Photo360     []string `json:"photo_360" binding:"max=10,dive,max=200"`
}

func (in *KYCInput) Normalize() []string {
	var errs []string
	in.Phone = strings.TrimSpace(in.Phone)
	in.IDNumber = strings.ToUpper(strings.TrimSpace(in.IDNumber))
	in.FullName = strings.TrimSpace(in.FullName)
	in.Address = strings.TrimSpace(in.Address)
	if in.FullName != "" && !validName(in.FullName) {
		errs = append(errs, "Nama harus 2 sampai 100 karakter")
	}
	if utf8.RuneCountInString(in.Address) > maxAddress {
		errs = append(errs, "Alamat maksimal 500 karakter")
	}
	errs = append(errs, in.Details.normalize()...)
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
	FullName        string     `json:"full_name"`
	Address         string     `json:"address"`
	Details         KTPDetails `json:"details"`
	IDDocumentURL   string     `json:"id_document_url"`
	SelfieWithIDURL string     `json:"selfie_with_id_url"`
	Photo360URL     []string   `json:"photo_360_url"`
	Status          string     `json:"status"`
	RejectionReason *string    `json:"rejection_reason"`
	ReviewedBy      *string    `json:"reviewed_by"`
	SubmittedAt     time.Time  `json:"submitted_at"`
	ReviewedAt      *time.Time `json:"reviewed_at"`
	// FileDeletedAt: foto dan nomor lengkap sudah dihapus sesudah disetujui.
	FileDeletedAt *time.Time `json:"file_deleted_at"`

	IDNumberHash      string `json:"-"`
	IDNumberEncrypted string `json:"-"`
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
	// Identitas akun nonaktif terkunci, termasuk nomornya.
	UserActive bool `json:"user_active"`
}

// KYCDecision adalah keputusan admin. Alasan hanya disimpan untuk penolakan.
type KYCDecision struct {
	Status string `json:"status" binding:"max=20"`
	Reason string `json:"reason" binding:"max=5000"`

	IP         string `json:"-"` // dicatat di ktp_access_logs
	PurgeFiles bool   `json:"-"` // hapus foto dan nomor lengkap sesudah disetujui
}

// Tindakan yang dicatat di ktp_access_logs.
const (
	KTPView    = "VIEW_KTP"
	KTPApprove = "APPROVE"
	KTPReject  = "REJECT"
	KTPDelete  = "DELETE_FILE"
)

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
	Code    string `json:"code"`
	Name    string `json:"name"`
	Country string `json:"country"`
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
	r := []rune(s) // nomor yang sudah disamarkan tidak boleh memanjang kalau disamarkan lagi
	if len(r) <= 4 {
		return s
	}
	return strings.Repeat("•", len(r)-4) + string(r[len(r)-4:])
}

// ArchiveRequest membuka arsip identitas untuk penyidikan polisi.
type ArchiveRequest struct {
	Part       string `json:"part" binding:"max=16"`
	CaseNumber string `json:"case_number" binding:"max=100"`
	Reason     string `json:"reason" binding:"max=500"`
	IP         string `json:"-"`
}

const ArchiveRule = "Isi nomor laporan polisi dan alasan minimal 10 karakter"

const maxAddress = 500

// KTPDetails adalah isi KTP di luar NIK, nama, dan alamat jalan. Semuanya opsional. Agama dan golongan darah sengaja tidak disimpan.
type KTPDetails struct {
	BirthPlace    string `json:"birth_place,omitempty" binding:"max=200"`
	BirthDate     string `json:"birth_date,omitempty" binding:"max=10"` // YYYY-MM-DD
	Gender        string `json:"gender,omitempty" binding:"max=1"`      // M atau F
	RTRW          string `json:"rt_rw,omitempty" binding:"max=200"`
	Village       string `json:"village,omitempty" binding:"max=200"`
	District      string `json:"district,omitempty" binding:"max=200"`
	City          string `json:"city,omitempty" binding:"max=200"`
	Province      string `json:"province,omitempty" binding:"max=200"`
	MaritalStatus string `json:"marital_status,omitempty" binding:"max=200"`
	Occupation    string `json:"occupation,omitempty" binding:"max=200"`
}

const maxDetail = 100

func (d *KTPDetails) texts() []*string {
	return []*string{&d.BirthPlace, &d.BirthDate, &d.Gender, &d.RTRW, &d.Village, &d.District, &d.City, &d.Province, &d.MaritalStatus, &d.Occupation}
}

func (d *KTPDetails) normalize() (errs []string) {
	for _, v := range d.texts() {
		if *v = strings.TrimSpace(*v); utf8.RuneCountInString(*v) > maxDetail {
			return []string{"Isian data KTP maksimal 100 karakter"}
		}
	}
	if d.BirthDate != "" {
		if born, err := time.Parse(time.DateOnly, d.BirthDate); err != nil || born.After(time.Now()) || born.Year() < 1900 {
			errs = append(errs, "Tanggal lahir tidak valid")
		}
	}
	if d.Gender != "" && d.Gender != "M" && d.Gender != "F" {
		errs = append(errs, "Jenis kelamin tidak valid")
	}
	return errs
}

// KTPData adalah hasil bacaan OCR untuk mengisi formulir.
type KTPData struct {
	IDNumber string `json:"id_number"`
	Name     string `json:"name"`
	Address  string     `json:"address"`
	Details  KTPDetails `json:"details"`
}

// Clean membuang isian yang tidak akan lolos pemeriksaan formulir.
func (d KTPData) Clean() KTPData {
	d.IDNumber, d.Name, d.Address = strings.TrimSpace(d.IDNumber), strings.TrimSpace(d.Name), strings.TrimSpace(d.Address)
	if checkIDNumber("ID", DocKTP, d.IDNumber) != "" {
		d.IDNumber = ""
	}
	if !validName(d.Name) {
		d.Name = ""
	}
	if r := []rune(d.Address); len(r) > maxAddress {
		d.Address = string(r[:maxAddress])
	}
	for _, v := range d.Details.texts() {
		if r := []rune(strings.TrimSpace(*v)); len(r) > maxDetail {
			*v = ""
		} else {
			*v = string(r)
		}
	}
	return d
}

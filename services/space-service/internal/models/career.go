package models

import (
	"html"
	"net/mail"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	CareerActive   = "active"
	CareerExpired  = "expired"
	CareerInactive = "inactive"

	maxCareerText = 10_000
)

var EmploymentTypes = []string{"FULL_TIME", "PART_TIME", "CONTRACT", "INTERNSHIP"}

// PublicCareer adalah bagian lowongan yang dikirim ke pengunjung. Semua teksnya teks biasa, bukan HTML.
type PublicCareer struct {
	ID             string     `json:"id"`
	Title          string     `json:"title"`
	Department     *string    `json:"department"`
	Location       *string    `json:"location"`
	EmploymentType string     `json:"employment_type"`
	Description    *string    `json:"description"`
	Requirements   string     `json:"requirements"` // satu poin per baris
	ApplyURL       *string    `json:"apply_url"`    // https://, http://, atau mailto:
	ExpiresAt      *time.Time `json:"expires_at"`   // nil berarti tanpa batas waktu
}

type Career struct {
	PublicCareer
	IsActive  bool      `json:"is_active"`
	Status    string    `json:"status"` // diisi SetStatus, tidak disimpan
	CreatedBy *string   `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// SetStatus mendahulukan inactive: lowongan yang dimatikan admin tidak tayang lagi hanya karena tanggalnya diperpanjang.
func (j *Career) SetStatus(now time.Time) {
	switch {
	case !j.IsActive:
		j.Status = CareerInactive
	case j.ExpiresAt != nil && !j.ExpiresAt.After(now):
		j.Status = CareerExpired
	default:
		j.Status = CareerActive
	}
}

type CareerFilter struct {
	Department string
	Words      []string
}

type CareerInput struct {
	Title          string     `json:"title"`
	Department     *string    `json:"department"`
	Location       *string    `json:"location"`
	EmploymentType string     `json:"employment_type"`
	Description    *string    `json:"description"`
	Requirements   string     `json:"requirements"`
	ApplyURL       *string    `json:"apply_url"`
	ExpiresAt      *time.Time `json:"expires_at"`
	IsActive       bool       `json:"is_active"`
}

// Input dipakai sebagai isi awal PATCH, supaya kolom yang tidak dikirim tetap seperti semula.
func (j Career) Input() CareerInput {
	return CareerInput{j.Title, j.Department, j.Location, j.EmploymentType, j.Description, j.Requirements, j.ApplyURL, j.ExpiresAt, j.IsActive}
}

func (in *CareerInput) Validate() []string {
	var errs []string
	in.Title = CleanAlias(plainText(in.Title))
	in.Department = optional(in.Department, func(s string) string { return CleanAlias(plainText(s)) })
	in.Location = optional(in.Location, func(s string) string { return CleanAlias(plainText(s)) })
	in.Description, in.Requirements = optional(in.Description, plainText), plainText(in.Requirements)
	in.ApplyURL = optional(in.ApplyURL, applyLink)

	check := func(ok bool, rule string) {
		if !ok {
			errs = append(errs, rule)
		}
	}
	length := utf8.RuneCountInString
	check(length(in.Title) >= 2 && length(in.Title) <= 150, "Judul lowongan harus 2 sampai 150 karakter")
	check(in.Department == nil || length(*in.Department) <= 80, "Departemen maksimal 80 karakter")
	check(in.Location == nil || length(*in.Location) <= 100, "Lokasi lowongan maksimal 100 karakter")
	check(slices.Contains(EmploymentTypes, in.EmploymentType), "Tipe pekerjaan harus FULL_TIME, PART_TIME, CONTRACT, atau INTERNSHIP")
	check(in.Description == nil || length(*in.Description) <= maxCareerText, "Deskripsi lowongan maksimal 10.000 karakter")
	check(in.Requirements != "" && length(in.Requirements) <= maxCareerText, "Requirements wajib diisi, maksimal 10.000 karakter")
	check(in.ApplyURL == nil || validApplyLink(*in.ApplyURL), "Link lamar harus diawali https:// atau http://, atau berupa alamat email")
	return errs
}

// optional membersihkan isi kolom opsional. Yang kosong menjadi nil.
func optional(s *string, clean func(string) string) *string {
	if s == nil {
		return nil
	}
	if v := clean(*s); v != "" {
		return &v
	}
	return nil
}

// plainText membuang tag HTML dan karakter tak terlihat; baris baru tetap ada. Diulang sampai tidak berubah, supaya tag
// yang ditulis sebagai &lt;script&gt; ikut terbuang, sedangkan "AT&T" dan "< 3 tahun" tetap utuh.
func plainText(s string) string {
	for {
		next := html.UnescapeString(textPolicy.Sanitize(s))
		if next == s {
			break
		}
		s = next
	}
	s = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' || unicode.IsPrint(r) || unicode.IsSpace(r) && r != '\r' {
			return r
		}
		return -1
	}, s)
	return strings.TrimSpace(s)
}

// applyLink menerima alamat email tanpa mailto:.
func applyLink(s string) string {
	s = strings.TrimSpace(s)
	if !strings.Contains(s, ":") && !strings.HasPrefix(s, "/") && strings.Contains(s, "@") {
		return "mailto:" + s
	}
	return s
}

func validApplyLink(link string) bool {
	if address, ok := strings.CutPrefix(link, "mailto:"); ok {
		address, _, _ = strings.Cut(address, "?")
		parsed, err := mail.ParseAddress(address)
		return err == nil && parsed.Address == address && len(link) <= 2048 && !strings.ContainsAny(link, " \r\n\t\"<>")
	}
	return !strings.HasPrefix(link, "/") && ValidLink(link)
}

package models

import (
	"regexp"
	"strings"
	"time"
)

const (
	// MaxPINAttempts dan PINWindow membatasi tebakan PIN per space, dari alamat IP mana pun: paling banyak 960 dari 1.000.000 per hari.
	MaxPINAttempts = 10
	PINWindow      = 15 * time.Minute
)

// CheckinSettings adalah pengaturan check-in yang dilihat pemilik space. PIN-nya sendiri tidak bisa dibaca lagi.
type CheckinSettings struct {
	SpaceTitle        string     `json:"space_title"`
	CheckinCode       string     `json:"checkin_code"`
	StaffCode         string     `json:"-"`
	StaffPINSet       bool       `json:"staff_pin_set"`
	StaffPINUpdatedAt *time.Time `json:"staff_pin_updated_at"`
	CustomerURL       string     `json:"customer_url"` // isi QR di poster
	StaffURL          string     `json:"staff_url"`
}

// CheckinSpace dikirim ke booking-service, yang menyimpan jadwalnya.
type CheckinSpace struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Timezone string `json:"timezone"`
	// StaffPINVersion berubah setiap kali PIN diganti; 0 berarti portal staf nonaktif.
	StaffPINVersion int64             `json:"staff_pin_version"`
	Rooms           map[string]string `json:"rooms"` // ID ke nama
}

// StaffPINInput mengatur PIN baru, atau mematikan portal staf kalau Disable.
type StaffPINInput struct {
	PIN     string `json:"pin"`
	Disable bool   `json:"disable"`
}

var pinRe = regexp.MustCompile(`^[0-9]{6}$`)

func (in StaffPINInput) Validate() []string {
	var errs []string
	switch {
	case in.Disable:
	case !pinRe.MatchString(in.PIN):
		errs = append(errs, "PIN harus 6 digit angka")
	case strings.Count(in.PIN, in.PIN[:1]) == 6 || strings.Contains("01234567890", in.PIN) || strings.Contains("09876543210", in.PIN):
		errs = append(errs, "PIN ini mudah ditebak. Jangan pakai angka yang sama semua atau berurutan")
	}
	return errs
}

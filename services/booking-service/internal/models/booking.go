// Package models berisi entitas booking serta aturan durasi dan harga.
package models

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	StatusPending   = "PENDING_PAYMENT"
	StatusConfirmed = "CONFIRMED"
	StatusCheckedIn = "CHECKED_IN"
	StatusCancelled = "CANCELLED"
	StatusCompleted = "COMPLETED"
)

// MaxDurationHours membatasi satu booking supaya kalender tidak bisa diborong sekaligus.
const MaxDurationHours = 72

// MaxUnpaid membatasi slot yang bisa ditahan satu customer tanpa membayar.
const MaxUnpaid = 3

type Booking struct {
	ID            string    `json:"id"`
	SpaceID       string    `json:"space_id"`
	RoomID        string    `json:"room_id"`
	SpaceTitle    string    `json:"space_title"` // ditambah nama room kalau space-nya punya lebih dari satu
	RenterID      string    `json:"renter_id"`
	StartTime     time.Time `json:"start_time"`
	EndTime       time.Time `json:"end_time"`
	DurationHours int       `json:"duration_hours"`
	TotalPrice    int64     `json:"total_price"` // sama dengan total_paid_amount
	Currency      string    `json:"currency"`
	Timezone      string    `json:"timezone"` // zona waktu space, untuk tampilan
	Status        string    `json:"status"`
	PaymentRefID  *string   `json:"payment_ref_id"`
	CreatedAt     time.Time `json:"created_at"`

	// OwnerID kosong hanya di booking lama yang pemiliknya belum terisi (lihat services.FillOwners).
	OwnerID       string     `json:"-"`
	InvoiceNumber *string    `json:"invoice_number"` // diisi saat lunas
	PaidAt        *time.Time `json:"paid_at"`
	Price
	Policy
	PaymentMethod string `json:"payment_method"`
	// PackageRent dan PackageTax adalah bagian yang dibayar dengan jam paket.
	PackageRent int64 `json:"package_rent_amount"`
	PackageTax  int64 `json:"package_tax_amount"`

	IdempotencyKey string `json:"-"` // hanya diisi saat membuat booking
	// Charge terisi di jawaban reschedule yang harus membayar selisih dulu; jadwalnya belum pindah.
	Charge *Charge `json:"charge,omitempty"`

	// OriginalStartAt adalah jadwal saat booking dibuat dan tidak berubah saat reschedule. Lihat Settle.
	OriginalStartAt          time.Time  `json:"original_start_at"`
	RescheduleCount          int        `json:"reschedule_count"`
	RescheduleRequestedStart *time.Time `json:"reschedule_requested_start"`
	RescheduleRequestedEnd   *time.Time `json:"reschedule_requested_end"`
	CancelPenaltyAmount      int64      `json:"cancel_penalty_amount"`
	RefundAmount             int64      `json:"refund_amount"`

	CheckedInAt *time.Time `json:"checked_in_at"`
}

// Slot adalah rentang waktu yang sudah terisi.
type Slot struct {
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
}

// SpaceRules adalah aturan booking milik sebuah space, diambil dari space-service.
type SpaceRules struct {
	ID                string `json:"id"`
	OwnerID           string `json:"provider_id"`
	Title             string `json:"title"`
	Slug              string `json:"slug"`
	PricePerHour      int64  `json:"price_per_hour"`
	Currency          string `json:"currency"`
	MinDurationHours  int    `json:"min_duration_hours"`
	DurationStepHours int    `json:"duration_step_hours"`
	BufferMinutes     int    `json:"buffer_minutes"`
	Closure
	Pricing
	Addons []SpaceAddon `json:"addons"`

	Timezone       string           `json:"timezone"`
	OperatingHours []OperatingHours `json:"operating_hours"`
	Policy

	// false jika pemilik space nonaktif. Tidak diisi di /internal/available-spaces.
	IsAvailable bool `json:"is_available"`
	// IsServing: booking yang sudah ada tetap dilayani, walau space-nya sedang dijeda pemiliknya.
	IsServing bool `json:"is_serving"`

	// Rooms berisi room yang aktif. Tidak diisi di /internal/available-spaces.
	Rooms []Room `json:"rooms,omitempty"`
}

// Room adalah aturan booking satu room. Jam operasional, zona waktu, dan mata uangnya mengikuti space.
type Room struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	PricePerHour      int64  `json:"price_per_hour"`
	MinDurationHours  int    `json:"min_duration_hours"`
	DurationStepHours int    `json:"duration_step_hours"`
	BufferMinutes     int    `json:"buffer_minutes"`
	Closure
	Pricing
}

var (
	ErrRoomNotFound = errors.New("room tidak ditemukan")
	ErrRoomRequired = errors.New("room belum dipilih")
)

// ForRoom mengembalikan aturan untuk satu room, dengan ID berisi ID room. roomID kosong hanya boleh kalau space-nya
// punya satu room, supaya customer tidak membayar room yang tidak dipilihnya.
func (rules SpaceRules) ForRoom(roomID string) (SpaceRules, error) {
	if roomID == "" && len(rules.Rooms) > 1 {
		return rules, ErrRoomRequired
	}
	for _, room := range rules.Rooms {
		if roomID != "" && !strings.EqualFold(room.ID, roomID) {
			continue
		}
		if len(rules.Rooms) > 1 {
			rules.Title += ", " + room.Name
		}
		rules.ID, rules.PricePerHour, rules.BufferMinutes, rules.Closure = room.ID, room.PricePerHour, room.BufferMinutes, room.Closure
		rules.Pricing = room.Pricing
		rules.MinDurationHours, rules.DurationStepHours, rules.Rooms = room.MinDurationHours, room.DurationStepHours, nil
		return rules, nil
	}
	return rules, ErrRoomNotFound
}

// Buffer adalah jeda wajib di antara dua booking.
func (rules SpaceRules) Buffer() time.Duration { return time.Duration(rules.BufferMinutes) * time.Minute }

// DurationHours menghitung durasi dalam jam bulat dan memeriksa aturan space.
// Durasi sah: minimum, minimum + 1 step, minimum + 2 step, dan seterusnya.
func DurationHours(start, end, now time.Time, rules SpaceRules) (int, error) {
	if !start.After(now) {
		return 0, errors.New("Waktu mulai harus di masa depan")
	}
	d := end.Sub(start)
	if d <= 0 {
		return 0, errors.New("Waktu selesai harus setelah waktu mulai")
	}
	if d%time.Hour != 0 {
		return 0, errors.New("Durasi harus dalam jam bulat")
	}
	hours := int(d / time.Hour)
	if err := rules.CheckDuration(hours); err != nil {
		return 0, err
	}
	return hours, nil
}

// CheckDuration memeriksa durasi terhadap minimum, kelipatan, dan batas atas.
func (rules SpaceRules) CheckDuration(hours int) error {
	if hours > MaxDurationHours {
		return fmt.Errorf("Durasi maksimal %d jam per booking", MaxDurationHours)
	}
	if hours < rules.MinDurationHours {
		return fmt.Errorf("Durasi minimal di space ini %d jam", rules.MinDurationHours)
	}
	if step := rules.DurationStepHours; step > 1 && (hours-rules.MinDurationHours)%step != 0 {
		return fmt.Errorf("Durasi di space ini bertambah per %d jam, mulai dari %d jam", step, rules.MinDurationHours)
	}
	return nil
}

// Subtotal selalu dihitung di backend; harga dari client tidak pernah dipakai.
func Subtotal(hours int, pricePerHour int64) int64 { return int64(hours) * pricePerHour }

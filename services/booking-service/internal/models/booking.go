// Package models berisi entitas booking serta aturan durasi dan harga.
package models

import (
	"errors"
	"fmt"
	"time"
)

const (
	StatusPending   = "PENDING_PAYMENT"
	StatusConfirmed = "CONFIRMED"
	StatusCancelled = "CANCELLED"
	StatusCompleted = "COMPLETED"
)

// MaxDurationHours membatasi satu booking supaya kalender tidak bisa diborong sekaligus.
const MaxDurationHours = 72

type Booking struct {
	ID            string    `json:"id"`
	SpaceID       string    `json:"space_id"`
	SpaceTitle    string    `json:"space_title"`
	RenterID      string    `json:"renter_id"`
	StartTime     time.Time `json:"start_time"`
	EndTime       time.Time `json:"end_time"`
	DurationHours int       `json:"duration_hours"`
	TotalPrice    int64     `json:"total_price"`
	Currency      string    `json:"currency"`
	Timezone      string    `json:"timezone"` // zona waktu space, untuk tampilan
	Status        string    `json:"status"`
	PaymentRefID  *string   `json:"payment_ref_id"`
	CreatedAt     time.Time `json:"created_at"`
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
	PricePerHour      int64  `json:"price_per_hour"`
	Currency          string `json:"currency"`
	MinDurationHours  int    `json:"min_duration_hours"`
	DurationStepHours int    `json:"duration_step_hours"`
	BufferMinutes     int    `json:"buffer_minutes"`

	Timezone       string           `json:"timezone"`
	OperatingHours []OperatingHours `json:"operating_hours"`

	// false jika pemilik space nonaktif. Tidak diisi di /internal/available-spaces.
	IsAvailable bool `json:"is_available"`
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

// TotalPrice selalu dihitung di backend; harga dari client tidak pernah dipakai.
func TotalPrice(hours int, pricePerHour int64) int64 { return int64(hours) * pricePerHour }

package models

import (
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// MaxRooms adalah jumlah room terbanyak di satu space, termasuk yang nonaktif.
	MaxRooms = 50
)

// Room adalah ruangan yang dibooking. Alamat, jam operasional, zona waktu, dan mata uangnya mengikuti space.
type Room struct {
	ID                string    `json:"id"`
	SpaceID           string    `json:"space_id"`
	Name              string    `json:"name"`
	Category          string    `json:"category"` // slug kategori
	CategoryName      string    `json:"category_name"`
	CategoryIcon      string    `json:"category_icon"`
	Description       string    `json:"description"`
	AreaSqm           *float64  `json:"area_sqm"`
	Capacity          int       `json:"capacity"`
	PricePerHour      int64     `json:"price_per_hour"` // dalam mata uang space
	MinDurationHours  int       `json:"min_duration_hours"`
	DurationStepHours int       `json:"duration_step_hours"`
	BufferMinutes     int       `json:"buffer_minutes"`
	IsActive          bool      `json:"is_active"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
	Closure
	Pricing
}

type RoomInput struct {
	Name              string   `json:"name" binding:"max=500"`
	Category          string   `json:"category" binding:"max=64"`
	Description       string   `json:"description" binding:"max=10000"`
	AreaSqm           *float64 `json:"area_sqm"` // opsional
	Capacity          int      `json:"capacity"`
	PricePerHour      int64    `json:"price_per_hour"`
	MinDurationHours  int      `json:"min_duration_hours"`  // kosong berarti 1
	DurationStepHours int      `json:"duration_step_hours"` // kosong berarti 1
	BufferMinutes     int      `json:"buffer_minutes"`
	IsActive          *bool    `json:"is_active"` // kosong berarti aktif
	Closure
}

// Input adalah isi room sekarang dalam bentuk formulir, dasar untuk perubahan sebagian.
func (r Room) Input() RoomInput {
	return RoomInput{r.Name, r.Category, r.Description, r.AreaSqm, r.Capacity, r.PricePerHour, r.MinDurationHours,
		r.DurationStepHours, r.BufferMinutes, &r.IsActive, r.Closure}
}

// Validate merapikan isian lalu memeriksanya. hours adalah jam operasional space-nya.
func (in *RoomInput) Validate(hours []OperatingHours) []string {
	var errs []string
	check := func(ok bool, msg string) {
		if !ok {
			errs = append(errs, msg)
		}
	}
	in.Name, in.Description, in.Category = strings.TrimSpace(in.Name), strings.TrimSpace(in.Description), strings.TrimSpace(in.Category)
	if in.MinDurationHours == 0 {
		in.MinDurationHours = 1
	}
	if in.DurationStepHours == 0 {
		in.DurationStepHours = 1
	}
	if in.IsActive == nil {
		active := true
		in.IsActive = &active
	}
	errs = append(errs, in.Closure.validate()...)
	n := utf8.RuneCountInString(in.Name)
	check(n >= 2 && n <= 120, "Nama room harus 2 sampai 120 karakter")
	check(in.Category != "", "Kategori wajib dipilih")
	check(!HasContact(in.Name) && !HasContact(in.Description), contactTextRule)
	check(in.AreaSqm == nil || validArea(*in.AreaSqm), areaRule)
	errs = append(errs, bookingRules(in.Capacity, in.PricePerHour, in.MinDurationHours, in.DurationStepHours, in.BufferMinutes)...)
	return append(errs, ValidateHours(hours, in.MinDurationHours)...)
}

// RoomCalendar adalah data room untuk feed iCal.
type RoomCalendar struct {
	Title    string `json:"title"` // nama space, ditambah nama room kalau room-nya lebih dari satu
	Location string `json:"location"`
}

const areaRule = "Luas ruangan (m²) harus lebih dari 0"

func validArea(sqm float64) bool { return sqm > 0 && sqm < 1_000_000 }

// bookingRules berlaku sama untuk space dan room.
func bookingRules(capacity int, price int64, minHours, stepHours, buffer int) []string {
	var errs []string
	check := func(ok bool, msg string) {
		if !ok {
			errs = append(errs, msg)
		}
	}
	check(capacity > 0 && capacity <= 100_000, "Kapasitas harus 1 sampai 100.000 orang")
	check(price > 0 && price <= 1_000_000_000, "Harga per jam harus lebih dari 0 dan maksimal 1 miliar")
	check(minHours >= 1 && minHours <= 24, "Durasi minimal harus 1 sampai 24 jam")
	check(stepHours >= 1 && stepHours <= 24, "Kelipatan durasi harus 1 sampai 24 jam")
	check(buffer >= 0 && buffer <= MaxBufferMinutes, "Jeda antar booking harus 0 sampai 240 menit")
	return errs
}

// summarize mengisi harga, kapasitas, dan durasi space dari room-nya, untuk kartu dan filter di Explore.
func (in *SpaceInput) summarize() {
	for i, r := range in.Rooms {
		if i == 0 || r.PricePerHour < in.PricePerHour {
			in.PricePerHour = r.PricePerHour
		}
		if i == 0 || r.Capacity > in.MaxCapacity {
			in.MaxCapacity = r.Capacity
		}
		if i == 0 || r.MinDurationHours < in.MinDurationHours {
			in.MinDurationHours, in.DurationStepHours, in.BufferMinutes = r.MinDurationHours, r.DurationStepHours, r.BufferMinutes
		}
	}
}

// Matches memeriksa room terhadap durasi dan kapasitas yang dicari. hours 0 berarti durasi minimal room.
func (r Room) Matches(minCapacity, hours int) bool {
	return r.Capacity >= minCapacity &&
		(hours == 0 || hours >= r.MinDurationHours && (hours-r.MinDurationHours)%r.DurationStepHours == 0)
}

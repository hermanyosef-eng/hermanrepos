package models

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	EventPending   = "PENDING"
	EventPublished = "PUBLISHED"
	EventRejected  = "REJECTED"

	EventPageSize    = 12
	maxEventDuration = 14 * 24 * time.Hour
	localMinute      = "2006-01-02T15:04"
)

// EventInput adalah isian penyelenggara. Start dan End adalah jam setempat acara.
type EventInput struct {
	// CommunityID opsional: komunitas yang sudah disetujui. Koordinat opsional untuk titik kumpul.
	CommunityID string   `json:"community_id"`
	Latitude    *float64 `json:"latitude"`
	Longitude   *float64 `json:"longitude"`
	Title       string `json:"title"`
	Description string `json:"description"`
	City        string `json:"city"`
	Venue       string `json:"venue"`
	// SpaceID dan RoomID opsional: ruangan milik penyelenggara yang ikut terkunci.
	SpaceID  string `json:"space_id"`
	RoomID   string `json:"room_id"`
	Timezone string `json:"timezone"`
	Start    string `json:"start"`
	End      string `json:"end"`
	Video    string `json:"youtube"`
	Image    string `json:"image"`
	// Periode penjualan tiket, jam setempat, keduanya opsional.
	SalesStart string `json:"sales_start"`
	SalesEnd   string `json:"sales_end"`
	// Tickets boleh kosong: event tanpa tiket hanya pengumuman.
	Tickets []TicketInput `json:"tickets"`
	// Sessions opsional: kuota peserta per sesi.
	Sessions []SessionInput `json:"sessions"`
}

const (
	EventCancelled    = "CANCELLED"

	MaxEventDocuments = 10
	MaxEventDocument  = 5 << 20
)

type EventDocument struct {
	File string `json:"file"`
	Name string `json:"name"`
}

type Event struct {
	ID            string    `json:"id"`
	Slug          string    `json:"slug"`
	OrganizerID   string    `json:"-"`
	OrganizerRole string    `json:"organizer_role"`
	Title         string    `json:"title"`
	Description   string    `json:"description"`
	City          string    `json:"city"`
	Venue         string    `json:"venue"`
	SpaceID       string    `json:"space_id"`
	RoomID        string    `json:"room_id"`
	SpaceName     string    `json:"space_name"`
	SpaceSlug     string    `json:"space_slug"`
	Timezone      string    `json:"timezone"`
	StartTime     time.Time `json:"-"`
	EndTime       time.Time `json:"-"`
	Youtube       string    `json:"youtube"`
	Image         string    `json:"image"`
	Status        string    `json:"status"`
	Pinned        bool      `json:"pinned"`
	RejectNote    string    `json:"reject_note"`
	// Start dan End: jam setempat acara, diisi Localize.
	Start string `json:"start"`
	End   string `json:"end"`

	Currency string `json:"currency"`

	SalesStartTime *time.Time `json:"-"`
	SalesEndTime   *time.Time `json:"-"`
	SalesStart     string     `json:"sales_start"`
	SalesEnd       string     `json:"sales_end"`

	// CommissionPct disalin dari pengaturan saat event dibuat, supaya perubahan tarif tidak mengubah kesepakatan lama.
	CommissionPct int             `json:"commission_pct"`
	CommunityID   string          `json:"community_id"`
	Latitude      *float64        `json:"latitude"`
	Longitude     *float64        `json:"longitude"`
	Tickets       []TicketType    `json:"tickets" db:"-"`
	Sessions      []EventSession  `json:"sessions" db:"-"`
	Documents     []EventDocument `json:"documents,omitempty" db:"-"`
}

func (e *Event) Localize() {
	loc, err := time.LoadLocation(e.Timezone)
	if err != nil {
		loc = time.UTC
	}
	e.Start, e.End = e.StartTime.In(loc).Format(localMinute), e.EndTime.In(loc).Format(localMinute)
	local := func(t *time.Time) string {
		if t == nil {
			return ""
		}
		return t.In(loc).Format(localMinute)
	}
	e.SalesStart, e.SalesEnd = local(e.SalesStartTime), local(e.SalesEndTime)
}

var youtubeID = regexp.MustCompile(`^(?:https://(?:www\.|m\.)?(?:youtube\.com/(?:watch\?v=|embed/|shorts/|live/)|youtu\.be/))?([\w-]{11})(?:[?&#].*)?$`)

// Build memeriksa isian dan menyusun event-nya. timezone sudah ditentukan pemanggil (dari space atau isian).
func (in EventInput) Build(timezone string, now time.Time) (Event, []string) {
	e := Event{
		Title: strings.TrimSpace(in.Title), Description: strings.TrimSpace(in.Description), City: strings.TrimSpace(in.City),
		Venue: strings.TrimSpace(in.Venue), Timezone: timezone,
	}
	length := utf8.RuneCountInString
	var errs []string
	if n := length(e.Title); n < 5 || n > 120 {
		errs = append(errs, "Judul event 5 sampai 120 karakter")
	}
	if n := length(e.Description); n < 20 || n > 5000 {
		errs = append(errs, "Deskripsi event 20 sampai 5000 karakter")
	}
	if length(e.City) < 2 || length(e.City) > 80 || length(e.Venue) < 5 || length(e.Venue) > 200 {
		errs = append(errs, "Kota dan alamat event wajib diisi")
	}
	loc, errZone := time.LoadLocation(timezone)
	if errZone != nil || timezone == "" {
		return e, append(errs, "Jadwal event tidak valid")
	}
	start, errStart := time.ParseInLocation(localMinute, in.Start, loc)
	end, errEnd := time.ParseInLocation(localMinute, in.End, loc)
	if errStart != nil || errEnd != nil || !start.After(now) || !end.After(start) || end.Sub(start) > maxEventDuration || start.After(now.AddDate(1, 0, 0)) {
		errs = append(errs, "Jadwal event tidak valid")
	}
	e.StartTime, e.EndTime = start, end
	if v := strings.TrimSpace(in.Video); v != "" {
		if m := youtubeID.FindStringSubmatch(v); m != nil {
			e.Youtube = m[1]
		} else {
			errs = append(errs, "Link video harus dari YouTube")
		}
	}
	sales := func(value string) *time.Time {
		if value == "" {
			return nil
		}
		t, err := time.ParseInLocation(localMinute, value, loc)
		if err != nil || t.After(end) {
			errs = append(errs, "Periode penjualan tiket tidak valid")
			return nil
		}
		return &t
	}
	e.SalesStartTime, e.SalesEndTime = sales(in.SalesStart), sales(in.SalesEnd)
	if e.SalesStartTime != nil && e.SalesEndTime != nil && !e.SalesEndTime.After(*e.SalesStartTime) {
		errs = append(errs, "Periode penjualan tiket tidak valid")
	}
	for _, t := range in.Tickets {
		name := strings.TrimSpace(t.Name)
		if name == "" || length(name) > 60 || t.Price < 0 || t.Price > 1_000_000_000 || t.Quota < 1 || t.Quota > 100_000 || !dayWithin(t.Day, start, end) {
			errs = append(errs, "Data tiket tidak valid")
			break
		}
		e.Tickets = append(e.Tickets, TicketType{Name: name, Price: t.Price, Quota: t.Quota, Day: t.Day})
	}
	if len(in.Tickets) > MaxTicketTypes {
		errs = append(errs, "Data tiket tidak valid")
	}
	if errStart == nil && errEnd == nil {
		sessions, bad := buildSessions(in.Sessions, e.Tickets, start, end)
		e.Sessions, errs = sessions, append(errs, bad...)
	}
	return e, errs
}

// dayWithin: tanggal tiket harus salah satu hari acara.
func dayWithin(day string, start, end time.Time) bool {
	if day == "" {
		return true
	}
	_, err := time.Parse(time.DateOnly, day)
	return err == nil && day >= start.Format(time.DateOnly) && day <= end.Format(time.DateOnly)
}

var notSlug = regexp.MustCompile(`[^a-z0-9]+`)

// EventSlug membuat alamat dari judul; suffix acak membuatnya unik. Judul tanpa huruf latin cukup memakai "event".
func EventSlug(title, suffix string) string {
	base := strings.Trim(notSlug.ReplaceAllString(strings.ToLower(title), "-"), "-")
	if len(base) > 60 {
		base = strings.Trim(base[:60], "-")
	}
	if base == "" {
		base = "event"
	}
	return base + "-" + suffix
}

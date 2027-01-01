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
}

func (e *Event) Localize() {
	loc, err := time.LoadLocation(e.Timezone)
	if err != nil {
		loc = time.UTC
	}
	e.Start, e.End = e.StartTime.In(loc).Format(localMinute), e.EndTime.In(loc).Format(localMinute)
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
	return e, errs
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

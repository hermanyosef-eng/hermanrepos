package models

import (
	"strings"
	"time"
	"unicode/utf8"
)

const (
	MaxReviewPhotos = 3
	ReviewPageSize  = 10

	// BookingCompleted adalah status booking-service untuk sesi yang sudah selesai. Hanya booking ini yang boleh diulas.
	BookingCompleted = "COMPLETED"
)

// BookingRef adalah data booking dari booking-service yang dibutuhkan untuk memeriksa hak mengulas.
type BookingRef struct {
	ID       string `json:"id"`
	SpaceID  string `json:"space_id"`
	RoomID   string `json:"room_id"`
	RenterID string `json:"renter_id"`
	Status   string `json:"status"`
}

// Review adalah ulasan seperti yang dilihat publik. ID user dan booking tidak ikut dikirim.
type Review struct {
	ID             string     `json:"id"`
	UserID         string     `json:"-"`
	ReviewerName   string     `json:"reviewer_name"` // nama alias; kosong kalau auth-service tidak menjawab
	RoomName       string     `json:"room_name"`     // kosong kalau space-nya hanya punya satu room
	Rating         int        `json:"rating"`
	Comment        string     `json:"comment"`
	PhotoURLs      []string   `json:"photo_urls"`
	OwnerReply     *string    `json:"owner_reply"`
	OwnerRepliedAt *time.Time `json:"owner_replied_at"`
	CreatedAt      time.Time  `json:"created_at"`

	// Dipakai halaman ulasan milik owner, yang memuat semua space-nya.
	SpaceTitle string `json:"space_title"`
	SpaceSlug  string `json:"space_slug"`
}

// ReviewPage adalah satu halaman ulasan, dari yang terbaru.
type ReviewPage struct {
	Reviews []Review `json:"reviews"`
	Total   int      `json:"total"`
	HasMore bool     `json:"has_more"`
}

type ReviewInput struct {
	BookingID string   `json:"booking_id"`
	Rating    int      `json:"rating"`
	Comment   string   `json:"comment"`
	PhotoURLs []string `json:"photo_urls"`
}

func (in *ReviewInput) Validate() []string {
	var errs []string
	in.Comment = strings.TrimSpace(in.Comment)
	if !IsUUID(in.BookingID) {
		errs = append(errs, "booking_id wajib diisi dengan ID booking")
	}
	if in.Rating < 1 || in.Rating > 5 {
		errs = append(errs, "Rating harus 1 sampai 5")
	}
	if n := utf8.RuneCountInString(in.Comment); n < 1 || n > 2000 {
		errs = append(errs, "Ulasan harus 1 sampai 2.000 karakter")
	}
	if len(in.PhotoURLs) > MaxReviewPhotos {
		errs = append(errs, "Foto ulasan maksimal 3")
	}
	if in.PhotoURLs == nil {
		in.PhotoURLs = []string{}
	}
	return errs
}

// CleanReply merapikan balasan owner.
func CleanReply(s string) (string, []string) {
	s = strings.TrimSpace(s)
	if n := utf8.RuneCountInString(s); n < 1 || n > 1000 {
		return s, []string{"Balasan harus 1 sampai 1.000 karakter"}
	}
	return s, nil
}

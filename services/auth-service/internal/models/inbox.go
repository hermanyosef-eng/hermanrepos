package models

import (
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// MaxMessageLength adalah panjang maksimal satu pesan chat atau tiket, dalam karakter.
const MaxMessageLength = 2000

// Notification adalah satu baris di lonceng navbar.
type Notification struct {
	ID        string    `json:"id"`
	UserID    string    `json:"-"`
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	LinkURL   string    `json:"link_url"` // path di frontend
	IsRead    bool      `json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
}

type NotificationList struct {
	UnreadCount   int            `json:"unread_count"`
	Notifications []Notification `json:"notifications"`
}

// Conversation adalah thread antara satu customer dan pemilik satu space.
type Conversation struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`     // space atau talent
	SpaceID    string `json:"space_id"` // kosong untuk chat talent
	SpaceTitle string `json:"space_title"`
	SpaceSlug  string `json:"space_slug"`
	CustomerID string `json:"customer_id"`
	OwnerID    string `json:"owner_id"`
	// Nama host yang diisi khusus untuk space ini. Dikirim ke client sudah dalam bentuk OtherName.
	HostDisplayName string `json:"-"`
}

// Other mengembalikan lawan bicara userID, atau false jika userID bukan peserta percakapan ini.
func (c Conversation) Other(userID string) (string, bool) {
	switch userID {
	case c.CustomerID:
		return c.OwnerID, true
	case c.OwnerID:
		return c.CustomerID, true
	}
	return "", false
}

// ConversationView adalah percakapan dari sudut pandang user yang login.
type ConversationView struct {
	Conversation
	OtherName     string     `json:"other_name"`
	OtherAvatarURL *string `json:"other_avatar_url"`
	OtherActive   bool       `json:"other_active"`
	LastMessage   string     `json:"last_message"`
	LastMessageAt *time.Time `json:"last_message_at"`
	UnreadCount   int        `json:"unread_count"`
}

type ChatMessage struct {
	ID        string    `json:"id"`
	SenderID  string    `json:"sender_id"`
	Body      string    `json:"body"`
	IsRead    bool      `json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
}

type MessagePage struct {
	Messages []ChatMessage `json:"messages"` // terlama lebih dulu
	HasMore  bool          `json:"has_more"` // masih ada pesan yang lebih lama
}

const (
	TicketOpen       = "OPEN"
	TicketInProgress = "IN_PROGRESS"
	TicketResolved   = "RESOLVED"
	TicketClosed     = "CLOSED"
)

var (
	TicketStatuses   = []string{TicketOpen, TicketInProgress, TicketResolved, TicketClosed}
	TicketCategories = []string{"booking", "payment", "refund", "account", "talent", "other"}
)

// RoleGuest menandai pengirim tiket tanpa akun. Bukan role akun, jadi tidak ada di users.role.
const RoleGuest = "guest"

// Ticket: UserID nil dan IsGuest true berarti dikirim tanpa login, dan ketiga field Guest terisi.
type Ticket struct {
	ID         string    `json:"id"`
	UserID     *string   `json:"user_id"`
	UserName   string    `json:"user_name"`
	UserRole   string    `json:"user_role"`
	Subject    string    `json:"subject"`
	Category   string    `json:"category"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	IsGuest    bool      `json:"is_guest"`
	GuestName  *string   `json:"guest_name"`
	GuestEmail *string   `json:"guest_email"`
	GuestPhone *string   `json:"guest_phone"`
}

// VisibleTo: tiket hanya bisa dibuka pembuatnya dan admin. Tiket tamu tidak punya pemilik, jadi hanya untuk admin.
func (t Ticket) VisibleTo(userID, role string) bool {
	return IsAdmin(role) || t.UserID != nil && userID != "" && *t.UserID == userID
}

// StatusAfterReply: balasan admin menandai tiket baru sebagai sedang ditangani, dan balasan user membuka lagi
// tiket yang sudah dianggap selesai. Selain itu status tidak berubah.
func StatusAfterReply(status string, byAdmin bool) string {
	switch {
	case byAdmin && status == TicketOpen:
		return TicketInProgress
	case !byAdmin && status == TicketResolved:
		return TicketOpen
	}
	return status
}

type TicketMessage struct {
	ID         string    `json:"id"`
	SenderID   *string   `json:"sender_id"` // nil untuk tamu
	SenderName string    `json:"sender_name"`
	SenderRole string    `json:"sender_role"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"created_at"`
	SenderAlias *string `json:"-"` // menggantikan nama asli admin untuk pembuat tiket
}

type TicketDetail struct {
	Ticket
	Messages []TicketMessage `json:"messages"`
}

type TicketInput struct {
	Subject    string `json:"subject" binding:"max=1000"`
	Category   string `json:"category" binding:"max=20"`
	Body       string `json:"body" binding:"max=20000"`
	GuestName  string `json:"guest_name" binding:"max=500"`
	GuestEmail string `json:"guest_email" binding:"max=254"`
	GuestPhone string `json:"guest_phone" binding:"max=100"`
}

// NormalizeGuest memeriksa kontak tamu. Untuk user yang login, field ini dikosongkan pemanggil.
func (in *TicketInput) NormalizeGuest() []string {
	var errs []string
	in.GuestName = strings.Join(strings.Fields(in.GuestName), " ")
	in.GuestEmail = strings.ToLower(strings.TrimSpace(in.GuestEmail))
	in.GuestPhone = strings.TrimSpace(in.GuestPhone)
	if !validName(in.GuestName) || strings.ContainsFunc(in.GuestName, unicode.IsControl) {
		errs = append(errs, "Nama harus 2 sampai 100 karakter")
	}
	if !validEmail(in.GuestEmail) || len(in.GuestEmail) > 160 {
		errs = append(errs, "Format email tidak valid")
	}
	if !phoneRe.MatchString(in.GuestPhone) {
		errs = append(errs, "Nomor telepon harus 7 sampai 20 karakter, contoh 0812 3456 7890")
	}
	return errs
}

func (in *TicketInput) Normalize() []string {
	var errs []string
	in.Subject = strings.TrimSpace(in.Subject)
	if n := utf8.RuneCountInString(in.Subject); n < 5 || n > 120 {
		errs = append(errs, "Subjek harus 5 sampai 120 karakter")
	}
	if !slices.Contains(TicketCategories, in.Category) {
		errs = append(errs, "Kategori harus booking, payment, refund, account, atau other")
	}
	var ok bool
	if in.Body, ok = CleanMessage(in.Body); !ok {
		errs = append(errs, "Pesan harus 1 sampai 2000 karakter")
	}
	return errs
}

// CleanMessage merapikan isi pesan dan memeriksa panjangnya.
func CleanMessage(s string) (string, bool) {
	s = strings.TrimSpace(s)
	return s, s != "" && utf8.RuneCountInString(s) <= MaxMessageLength && !strings.ContainsRune(s, 0)
}

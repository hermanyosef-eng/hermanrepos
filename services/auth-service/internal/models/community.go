package models

import (
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	CommunityDraft    = "DRAFT"
	CommunityPending  = "PENDING_APPROVAL"
	CommunityApproved = "APPROVED"
	CommunityRejected = "REJECTED"

	CommunityFounder = "FOUNDER"
	CommunityLeader  = "LEADER"

	MemberPending  = "PENDING"
	MemberApproved = "APPROVED"
	MemberRejected = "REJECTED"

	MaxJoinMessage = 500

	WebhookNone    = "NONE"
	WebhookDiscord = "DISCORD"
	WebhookSlack   = "SLACK"

	// MinCommunityMembers: sebuah komunitas harus lebih dari satu orang sebelum diajukan.
	MinCommunityMembers = 2
)

var (
	CommunityCategories = []string{"photography", "music", "craft", "dance", "podcast", "other"}
	// communityHosts: link grup harus benar-benar menuju platform yang ditulis. "other" boleh situs https apa pun.
	communityHosts = map[string][]string{
		"whatsapp": {"chat.whatsapp.com", "wa.me", "whatsapp.com"},
		"discord":  {"discord.gg", "discord.com"},
		"slack":    {"slack.com", "join.slack.com"},
		"telegram": {"t.me", "telegram.me"},
		"other":    nil,
	}
)

type CommunityInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	City        string `json:"city"`
	Category    string `json:"category"`
	InviteURL   string `json:"invite_url"`
	Platform    string `json:"platform"`
}

// Normalize merapikan isian dan mengembalikan semua yang perlu diperbaiki.
func (in *CommunityInput) Normalize() []string {
	in.Name, in.City = strings.Join(strings.Fields(in.Name), " "), strings.Join(strings.Fields(in.City), " ")
	in.Description, in.InviteURL = strings.TrimSpace(in.Description), strings.TrimSpace(in.InviteURL)
	if in.Platform == "" {
		in.Platform = "other"
	}
	var errs []string
	length := utf8.RuneCountInString
	// Nama ikut tertulis di email undangan, jadi tidak boleh berisi link atau karakter kontrol.
	if n := length(in.Name); n < 3 || n > 80 || strings.ContainsFunc(in.Name, unicode.IsControl) || strings.Contains(in.Name, "://") || strings.Contains(strings.ToLower(in.Name), "www.") {
		errs = append(errs, "Nama komunitas 3 sampai 80 karakter, tanpa link")
	}
	if n := length(in.Description); n < 20 || n > 2000 {
		errs = append(errs, "Deskripsi komunitas 20 sampai 2000 karakter")
	}
	if n := length(in.City); n < 2 || n > 80 {
		errs = append(errs, "Kota komunitas wajib diisi")
	}
	if !slices.Contains(CommunityCategories, in.Category) {
		errs = append(errs, "Kategori komunitas tidak dikenal")
	}
	hosts, known := communityHosts[in.Platform]
	if !known {
		errs = append(errs, "Platform grup tidak dikenal")
	} else if in.InviteURL != "" {
		u, err := url.Parse(in.InviteURL)
		if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || length(in.InviteURL) > 300 ||
			hosts != nil && !slices.Contains(hosts, strings.TrimPrefix(strings.ToLower(u.Host), "www.")) {
			errs = append(errs, "Link grup harus https dan sesuai platformnya")
		}
	}
	return errs
}

// Community dipakai halaman publik. Field pengelolaan ada di MyCommunity.
type Community struct {
	ID          string `json:"id"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description"`
	City        string `json:"city"`
	Category    string `json:"category"`
	CoverURL    string `json:"cover_image_url"`
	InviteURL   string `json:"invite_url"`
	Platform    string `json:"platform"`
	MemberCount int    `json:"member_count"`
	// Faces adalah foto beberapa anggota untuk deretan avatar. Hanya foto dan huruf awal, tanpa nama.
	Faces []MemberFace `json:"faces"`
}

type MemberFace struct {
	Initials  string  `json:"initials"`
	AvatarURL *string `json:"avatar_url"`
}

// Leads: pendiri dan leader mengelola komunitas.
func Leads(role string) bool { return role == CommunityFounder || role == CommunityLeader }

type MyCommunity struct {
	Community
	Status          string `json:"status"`
	RejectionReason string `json:"rejection_reason"`
	// Role adalah peran penanya: FOUNDER, LEADER, atau MEMBER.
	Role string `json:"role"`
	// InviteCode dan Members hanya diisi untuk leader.
	InviteCode string            `json:"invite_code,omitempty"`
	Members    []CommunityMember `json:"members,omitempty" db:"-"`
}

type CommunityMember struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Name      string    `json:"name"`
	AvatarURL *string   `json:"avatar_url"`
	Role      string    `json:"role"`
	JoinedAt  time.Time `json:"joined_at"`
}

// JoinRequest adalah permintaan bergabung yang menunggu keputusan leader.
type JoinRequest struct {
	UserID      string    `json:"user_id"`
	Name        string    `json:"name"`
	AvatarURL   *string   `json:"avatar_url"`
	Message     string    `json:"join_message"`
	RequestedAt time.Time `json:"requested_at"`
}

// Membership adalah hubungan penanya dengan satu komunitas. Status kosong berarti belum pernah meminta bergabung.
type Membership struct {
	CommunityID string `json:"community_id"`
	Status      string `json:"status"`
	Role        string `json:"role"`
	InviteURL   string `json:"invite_url,omitempty"` // hanya terisi untuk anggota yang disetujui
	Platform    string `json:"platform,omitempty"`
}

// Integrations hanya dikirim ke leader. WebhookURL sudah disamarkan.
type Integrations struct {
	WebhookPlatform string `json:"webhook_platform"`
	WebhookURL      string `json:"external_webhook_url"`
	Platform        string `json:"platform"`
	ChannelURL      string `json:"channel_url"`
}

// Webhook adalah alamat lengkap yang hanya diberikan ke inbox-service.
type Webhook struct {
	Platform string `json:"platform"`
	URL      string `json:"url"`
}

// ValidWebhook hanya menerima alamat webhook resmi Discord dan Slack, supaya server tidak bisa disuruh
// mengirim request ke alamat lain, termasuk jaringan internal.
func ValidWebhook(platform, raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || len(raw) > 300 || u.Scheme != "https" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || strings.Contains(u.Path, "..") {
		return false
	}
	switch platform {
	case WebhookDiscord:
		return (u.Host == "discord.com" || u.Host == "discordapp.com") && strings.HasPrefix(u.Path, "/api/webhooks/")
	case WebhookSlack:
		return u.Host == "hooks.slack.com" && strings.HasPrefix(u.Path, "/services/")
	}
	return false
}

// MaskWebhook menyisakan cukup untuk dikenali, tanpa membocorkan tokennya.
func MaskWebhook(raw string) string {
	u, err := url.Parse(raw)
	if raw == "" || err != nil {
		return ""
	}
	return "https://" + u.Host + "/…" + raw[max(0, len(raw)-4):]
}

type AdminCommunity struct {
	Community
	Status          string    `json:"status"`
	RejectionReason string    `json:"rejection_reason"`
	LeaderName      string    `json:"leader_name"`
	LeaderEmail     string    `json:"leader_email"`
	CreatedAt       time.Time `json:"created_at"`
}

type CommunityFilter struct {
	City, Category, Query string
	Page                  int
}

type CommunityPage struct {
	Communities []Community `json:"communities"`
	// Cities adalah semua kota yang punya komunitas tayang, untuk pilihan filter.
	Cities     []string `json:"cities"`
	TotalPages int      `json:"total_pages"`
}

type CommunityRef struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	Approved bool   `json:"approved"`
	Member   bool   `json:"member"`
	// Leader: anggota yang disetujui dengan peran FOUNDER atau LEADER.
	Leader bool `json:"leader"`
}

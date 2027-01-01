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

	CommunityLeader = "LEADER"

	// MinCommunityMembers: sebuah komunitas harus lebih dari satu orang sebelum diajukan.
	MinCommunityMembers = 2
)

var (
	CommunityCategories = []string{"photography", "music", "craft", "dance", "podcast", "other"}
	// communityHosts: link grup harus benar-benar menuju platform yang ditulis. "other" boleh situs https apa pun.
	communityHosts = map[string][]string{
		"whatsapp": {"chat.whatsapp.com", "wa.me", "whatsapp.com"},
		"discord":  {"discord.gg", "discord.com"},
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
}

type MyCommunity struct {
	Community
	Status          string `json:"status"`
	RejectionReason string `json:"rejection_reason"`
	// Role adalah peran penanya: LEADER atau MEMBER.
	Role string `json:"role"`
	// InviteCode dan Members hanya diisi untuk leader.
	InviteCode string            `json:"invite_code,omitempty"`
	Members    []CommunityMember `json:"members,omitempty" db:"-"`
}

type CommunityMember struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Role     string    `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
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
}

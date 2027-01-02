package models

import "time"

const (
	ThreadGroup        = "GROUP_CHAT"
	ThreadJoinRequest  = "JOIN_REQUEST"
	ThreadAnnouncement = "ANNOUNCEMENT"

	MaxGroupMessage = 2000
)

// CommunityRef adalah jawaban auth-service tentang satu komunitas dari sudut pandang satu user.
type CommunityRef struct {
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	Approved bool   `json:"approved"`
	Member   bool   `json:"member"`
	Leader   bool   `json:"leader"`
}

type Webhook struct {
	Platform string `json:"platform"`
	URL      string `json:"url"`
}

type Thread struct {
	ID          string `json:"id"`
	CommunityID string `json:"community_id"`
	Title       string `json:"title"`
	Type        string `json:"type"`
	// CanPost dihitung untuk penanya, tidak disimpan.
	CanPost   bool      `json:"can_post" db:"-"`
	CreatedAt time.Time `json:"created_at"`
}

type ThreadMessage struct {
	ID        string    `json:"id"`
	SenderID  string    `json:"sender_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	// Nama dan foto diambil dari auth-service saat dibaca.
	SenderName string  `json:"sender_name" db:"-"`
	AvatarURL  *string `json:"avatar_url" db:"-"`
}

// Sees: permintaan bergabung berisi pesan pribadi, jadi hanya untuk leader.
func (c CommunityRef) Sees(threadType string) bool {
	return c.Member && (threadType != ThreadJoinRequest || c.Leader)
}

// Posts: pengumuman hanya ditulis leader, dan daftar permintaan hanya bisa dibaca.
func (c CommunityRef) Posts(threadType string) bool {
	return c.Sees(threadType) && (threadType == ThreadGroup || threadType == ThreadAnnouncement && c.Leader)
}

package models

import "time"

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

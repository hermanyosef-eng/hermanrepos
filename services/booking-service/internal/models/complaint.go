package models

import (
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// ReleaseDays: dana sewa cair sekian hari setelah check-in (atau setelah sesi selesai tanpa check-in). Sama dengan releaseAt di repository.
	ReleaseDays = 3
	// ComplaintTalks: tanpa kesepakatan selama ini, komplain diteruskan ke admin.
	ComplaintTalks = 3 * 24 * time.Hour

	ComplaintOpen      = "OPEN"
	ComplaintAgreed    = "AGREED" // kedua pihak sepakat, menunggu persetujuan admin
	ComplaintEscalated = "ESCALATED"
	ComplaintResolved  = "RESOLVED"
	ComplaintRejected  = "REJECTED"
	ComplaintWithdrawn = "WITHDRAWN"

	MaxEvidencePhotos = 5
	MaxEvidencePhoto  = 5 << 20
	MaxEvidenceVideo  = 50 << 20

	ByCustomer = "customer"
	ByOwner    = "owner"
)

// ComplaintEntry adalah satu langkah dalam komplain.
type ComplaintEntry struct {
	By     string    `json:"by"` // customer, owner, admin, atau system
	Action string    `json:"action"`
	Amount int64     `json:"amount,omitempty"`
	Note   string    `json:"note,omitempty"`
	At     time.Time `json:"at"`
}

type Complaint struct {
	ID             string           `json:"id"`
	BookingID      string           `json:"booking_id"`
	SpaceTitle     string           `json:"space_title"`
	StartTime      time.Time        `json:"start_time"`
	Currency       string           `json:"currency"`
	MaxAmount      int64            `json:"max_amount"` // bagian spaceowner dari booking itu
	Reason         string           `json:"reason"`
	Evidence       []string         `json:"evidence"`
	Status         string           `json:"status"`
	ProposedAmount int64            `json:"proposed_amount"`
	ProposedBy     string           `json:"proposed_by"`
	History        []ComplaintEntry `json:"history"`
	Amount         int64            `json:"amount"`
	AdminNote      string           `json:"admin_note"`
	CreatedAt      time.Time        `json:"created_at"`

	RenterID string `json:"-"`
	OwnerID  string `json:"-"`
	Role     string `json:"role,omitempty"` // peran pembaca: customer atau owner
}

// RoleOf mengembalikan peran user di komplain ini, atau kosong.
func (c Complaint) RoleOf(userID string) string {
	switch {
	case strings.EqualFold(userID, c.RenterID):
		return ByCustomer
	case strings.EqualFold(userID, c.OwnerID):
		return ByOwner
	}
	return ""
}

type ComplaintReply struct {
	Action string `json:"action" binding:"required,max=10"` // ACCEPT, COUNTER, ESCALATE, atau WITHDRAW
	Amount int64  `json:"amount"`
	Note   string `json:"note" binding:"max=4000"`
}

// Apply menghitung keadaan setelah jawaban satu pihak. ok false berarti langkah itu tidak boleh dilakukan sekarang.
func (c Complaint) Apply(by string, in ComplaintReply) (next Complaint, ok bool) {
	next = c
	switch {
	case in.Action == "WITHDRAW":
		ok = by == ByCustomer && (c.Status == ComplaintOpen || c.Status == ComplaintAgreed || c.Status == ComplaintEscalated)
		next.Status = ComplaintWithdrawn
	case c.Status != ComplaintOpen:
	case in.Action == "ESCALATE":
		ok, next.Status = true, ComplaintEscalated
	case in.Action == "ACCEPT": // Hanya tawaran pihak lawan yang bisa diterima.
		ok, next.Status = by != c.ProposedBy, ComplaintAgreed
	case in.Action == "COUNTER":
		ok = in.Amount > 0 && in.Amount <= c.MaxAmount
		next.ProposedAmount, next.ProposedBy = in.Amount, by
	}
	return next, ok
}

// ValidNote memeriksa teks bebas komplain.
func ValidNote(s string, min int) bool {
	n := utf8.RuneCountInString(s)
	return n >= min && n <= 1000
}

type ComplaintDecision struct {
	Amount int64  `json:"amount"`
	Note   string `json:"admin_note" binding:"max=4000"`
}

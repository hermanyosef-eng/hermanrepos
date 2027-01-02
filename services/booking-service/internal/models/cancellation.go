package models

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	RoleCustomer   = "customer"
	RoleSpaceowner = "spaceowner"
	RoleSuperadmin = "superadmin"

	CancelPendingOwner    = "PENDING_OWNER"
	CancelPendingCustomer = "PENDING_CUSTOMER"
	CancelPendingAdmin    = "PENDING_ADMIN"
	CancelApproved        = "APPROVED"
	CancelRejected        = "REJECTED"
)

var (
	// Admins memutuskan pembatalan yang salah satu pihaknya nonaktif.
	Admins = []string{RoleSuperadmin, "co_admin"}
	// Owners selalu boleh memiliki space.
	Owners = append([]string{RoleSpaceowner}, Admins...)
)

func IsAdmin(role string) bool { return slices.Contains(Admins, role) }

type Cancellation struct {
	ID               string    `json:"id"`
	BookingID        string    `json:"booking_id"`
	RequestedBy      string    `json:"requested_by"`
	RequesterRole    string    `json:"requester_role"`
	Reason           string    `json:"reason"`
	Status           string    `json:"status"`
	OwnerApproved    *bool     `json:"owner_approved"`
	CustomerApproved *bool     `json:"customer_approved"`
	AdminResolvedBy  *string   `json:"admin_resolved_by"`
	ResponseNote     *string   `json:"response_note"` // alasan penolakan
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// CancellationDetail melengkapi permintaan dengan booking dan nama kedua pihak.
type CancellationDetail struct {
	Cancellation
	Booking      Booking `json:"booking"`
	CustomerName string  `json:"customer_name"`
	OwnerName    string  `json:"owner_name"`
}

// Refund adalah pembayaran yang kembali ke saldo customer setelah pembatalan disetujui.
type Refund struct {
	CancellationID string `json:"-"`
	UserID         string `json:"user_id"`
	BookingID      string `json:"booking_id"`
	Amount         int64  `json:"amount"`
	Currency       string `json:"currency"`
	SpaceTitle     string `json:"description"`
	Method         string `json:"-"` // metode bayar booking-nya; kartu kredit dikembalikan ke kartu
	// RefundID membedakan refund lain untuk booking yang sama (komplain). Kosong berarti refund pembatalannya.
	RefundID string `json:"refund_id,omitempty" db:"-"`
}

// NewCancellation menentukan siapa yang harus menjawab. Pihak lawan yang nonaktif digantikan admin.
func NewCancellation(b Booking, requesterID, requesterRole, reason string, counterpartActive bool) Cancellation {
	yes := true
	c := Cancellation{BookingID: b.ID, RequestedBy: requesterID, RequesterRole: requesterRole, Reason: reason}
	if requesterRole == RoleCustomer {
		c.CustomerApproved, c.Status = &yes, CancelPendingOwner
	} else {
		c.OwnerApproved, c.Status = &yes, CancelPendingCustomer
	}
	if !counterpartActive {
		c.Status = CancelPendingAdmin
	}
	return c
}

// Responder menentukan sebagai apa actor boleh menjawab permintaan ini: customer, spaceowner, atau admin.
// Kosong berarti bukan gilirannya.
func (c Cancellation) Responder(actorID, actorRole, renterID, ownerID string) string {
	switch {
	case c.Status == CancelPendingOwner && actorID == ownerID:
		return RoleSpaceowner
	case c.Status == CancelPendingCustomer && actorID == renterID:
		return RoleCustomer
	case c.Status == CancelPendingAdmin && IsAdmin(actorRole):
		return "admin"
	}
	return ""
}

func (c Cancellation) IsFinal() bool { return c.Status == CancelApproved || c.Status == CancelRejected }

// CleanReason merapikan alasan pembatalan; ok false berarti terlalu pendek atau panjang.
func CleanReason(s string) (reason string, ok bool) {
	s = strings.TrimSpace(s)
	n := utf8.RuneCountInString(s)
	return s, n >= 5 && n <= 500
}

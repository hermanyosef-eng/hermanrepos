package models

import "strings"

// DeletedName menggantikan nama akun yang dihapus pemiliknya.
const (
	DeletedName   = "Deleted User"
	deletedDomain = "@invalid.local"
)

func DeletedEmail(id string) string { return "deleted_" + id + deletedDomain }

// IsDeleted: alamat akun yang sudah dihapus tidak pernah dikirimi email.
func (u User) IsDeleted() bool { return u.Email == DeletedEmail(u.ID) }

// Obligations adalah tanggungan di booking-service yang menahan penghapusan akun.
type Obligations struct {
	ActiveBookings int64 `json:"active_bookings"` // sebagai penyewa maupun pemilik space
	OpenPayouts    int64 `json:"open_payouts"`    // PENDING atau PROCESSING
}

// DeletionInput: CurrentPassword tidak dipakai untuk akun Google/Apple yang tidak punya password.
type DeletionInput struct {
	CurrentPassword string `json:"current_password" binding:"max=1024"`
	Confirm         string `json:"confirm" binding:"max=20"`
}

func (in DeletionInput) Confirmed() bool {
	word := strings.TrimSpace(in.Confirm)
	return word == "DELETE" || word == "HAPUS"
}

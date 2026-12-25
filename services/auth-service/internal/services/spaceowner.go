package services

import (
	"context"
	"strings"

	"lockinspace/auth-service/internal/models"
)

// InvalidError berisi semua isian yang perlu diperbaiki.
type InvalidError []string

func (e InvalidError) Error() string { return strings.Join(e, "; ") }

// BecomeSpaceowner mengaktifkan mode space owner tanpa mengganti role, lalu mengembalikan sesi dengan claim barunya.
// Aman diulang: user yang sudah aktif hanya memperbarui datanya, misalnya karena jawaban sebelumnya tidak sampai.
func (a *Auth) BecomeSpaceowner(ctx context.Context, id string, in models.SpaceownerInput) (Session, error) {
	u, err := a.users.ByID(ctx, id)
	if err != nil {
		return Session{}, err
	}
	if !u.IsActive {
		return Session{}, ErrInactive
	}
	if errs := in.Normalize(u); len(errs) > 0 {
		return Session{}, InvalidError(errs)
	}
	if u, err = a.users.BecomeSpaceowner(ctx, id, in); err != nil {
		return Session{}, err
	}
	return a.session(u)
}

package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"lockinspace/auth-service/internal/models"
)

// CreateInvitation menggantikan undangan lama untuk email yang sama yang belum diterima.
func (r *Users) CreateInvitation(ctx context.Context, email, invitedBy, tokenHash string, expires time.Time) (inv models.Invitation, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			`UPDATE admin_invitations SET expires_at = now() WHERE email = $1 AND accepted_at IS NULL AND expires_at > now()`, email); err != nil {
			return err
		}
		return tx.QueryRow(ctx,
			`INSERT INTO admin_invitations (email, invited_by, token, expires_at) VALUES ($1, $2, $3, $4)
			 RETURNING id::text, email, invited_by::text, expires_at`, email, invitedBy, tokenHash, expires).
			Scan(&inv.ID, &inv.Email, &inv.InvitedBy, &inv.ExpiresAt)
	})
	return inv, err
}

// AcceptInvitation membuat akun co_admin dan menandai undangan terpakai dalam satu transaksi.
// Undangan dari admin yang sudah nonaktif atau bukan admin lagi ikut tidak berlaku.
func (r *Users) AcceptInvitation(ctx context.Context, tokenHash, name, username, hash string) (u models.User, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var id, email string
		err := tx.QueryRow(ctx,
			`SELECT i.id::text, i.email FROM admin_invitations i JOIN users u ON u.id = i.invited_by
			 WHERE i.token = $1 AND i.accepted_at IS NULL AND i.expires_at > now()
			   AND u.is_active AND u.role IN ('superadmin', 'co_admin')
			 FOR UPDATE OF i`, tokenHash).Scan(&id, &email)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		// Link undangan hanya dikirim ke email ini, jadi email-nya sudah terbukti milik penerima.
		u, err = scan(tx.QueryRow(ctx,
			`INSERT INTO users (full_name, username, email, password_hash, role, is_verified, email_verified_at, is_spaceowner, profile_completed,
			   must_change_password, password_expires_at)
			 VALUES ($1, NULLIF($2, ''), $3, $4, 'co_admin', true, now(), true, true, true, now() + interval '30 days') RETURNING `+columns, name, username, email, hash))
		if err != nil {
			return uniqueErr(err)
		}
		_, err = tx.Exec(ctx, `UPDATE admin_invitations SET accepted_at = now() WHERE id = $1`, id)
		return err
	})
	return u, err
}

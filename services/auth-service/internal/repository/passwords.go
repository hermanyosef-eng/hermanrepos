package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"lockinspace/auth-service/internal/models"
)

// CreatePasswordReset menggantikan link lama milik akun yang sama.
func (r *Users) CreatePasswordReset(ctx context.Context, userID, email, tokenHash string, expires time.Time) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO password_resets (user_id, email, token_hash, expires_at) VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id) DO UPDATE SET email = $2, token_hash = $3, expires_at = $4, created_at = now()`, userID, email, tokenHash, expires)
	return err
}

// ResetPassword menghapus link-nya dan mengganti password dalam satu transaksi, jadi link hanya bisa dipakai sekali.
// Link juga gugur kalau sejak dibuat akunnya dinonaktifkan, email-nya diganti, atau password-nya sudah diubah.
func (r *Users) ResetPassword(ctx context.Context, tokenHash, hash string) (u models.User, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var id string
		err := tx.QueryRow(ctx, `DELETE FROM password_resets p USING users u
			WHERE p.token_hash = $1 AND p.expires_at > now() AND u.id = p.user_id AND u.email = p.email
			  AND u.is_active AND u.deleted_at IS NULL AND (u.password_changed_at IS NULL OR u.password_changed_at <= p.created_at)
			RETURNING u.id::text`, tokenHash).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		u, err = scan(tx.QueryRow(ctx, setPassword+` RETURNING `+columns, id, hash))
		return err
	})
	return u, err
}

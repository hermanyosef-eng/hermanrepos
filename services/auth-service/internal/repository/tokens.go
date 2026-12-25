package repository

import (
	"context"
	"time"
)

// RevokeToken mencatat hash token yang tidak berlaku lagi, sambil membuang catatan yang tokennya sudah kedaluwarsa.
func (r *Users) RevokeToken(ctx context.Context, hash string, expires time.Time) error {
	if _, err := r.pool.Exec(ctx, `DELETE FROM revoked_tokens WHERE expires_at < now()`); err != nil {
		return err
	}
	_, err := r.pool.Exec(ctx, `INSERT INTO revoked_tokens (token_hash, expires_at) VALUES ($1, $2) ON CONFLICT DO NOTHING`, hash, expires)
	return err
}

func (r *Users) TokenRevoked(ctx context.Context, hash string) (revoked bool, err error) {
	err = r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM revoked_tokens WHERE token_hash = $1)`, hash).Scan(&revoked)
	return revoked, err
}

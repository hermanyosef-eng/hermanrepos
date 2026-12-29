package repository

import (
	"context"

	"lockinspace/auth-service/internal/models"
)

const codeColumns = `id::text, user_id::text, purpose, channel, code_hash, expires_at, attempts, created_at`

func (r *Users) code(ctx context.Context, query string, args ...any) (c models.AuthCode, err error) {
	err = r.pool.QueryRow(ctx, query, args...).Scan(&c.ID, &c.UserID, &c.Purpose, &c.Channel, &c.CodeHash, &c.ExpiresAt, &c.Attempts, &c.CreatedAt)
	return c, notFound(err)
}

// CreateCode menyimpan kode baru dan membuang kode lama untuk keperluan yang sama, jadi hanya satu yang berlaku.
func (r *Users) CreateCode(ctx context.Context, c models.AuthCode) (string, error) {
	created, err := r.code(ctx, `WITH old AS (DELETE FROM auth_codes WHERE user_id = $1 AND purpose = $2 OR expires_at < now())
		INSERT INTO auth_codes (user_id, purpose, channel, code_hash, expires_at) VALUES ($1, $2, $3, $4, $5) RETURNING `+codeColumns,
		c.UserID, c.Purpose, c.Channel, c.CodeHash, c.ExpiresAt)
	return created.ID, err
}

func (r *Users) LatestCode(ctx context.Context, userID, purpose string) (models.AuthCode, error) {
	return r.code(ctx, `SELECT `+codeColumns+` FROM auth_codes WHERE user_id = $1 AND purpose = $2 AND used_at IS NULL AND expires_at > now()
		ORDER BY created_at DESC LIMIT 1`, userID, purpose)
}

// AttemptCode menaikkan hitungan tebakan untuk kode yang masih berlaku.
func (r *Users) AttemptCode(ctx context.Context, id string) (models.AuthCode, error) {
	return r.code(ctx, `UPDATE auth_codes SET attempts = attempts + 1 WHERE id = $1 AND used_at IS NULL AND expires_at > now() RETURNING `+codeColumns, id)
}

func (r *Users) ConsumeCode(ctx context.Context, id string) (bool, error) {
	tag, err := r.pool.Exec(ctx, `UPDATE auth_codes SET used_at = now() WHERE id = $1 AND used_at IS NULL`, id)
	return err == nil && tag.RowsAffected() == 1, err
}

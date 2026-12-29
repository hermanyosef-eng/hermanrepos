package repository

import "context"

// PINHash kosong berarti PIN belum dibuat.
func (r *Users) PINHash(ctx context.Context, userID string) (hash string, err error) {
	err = r.pool.QueryRow(ctx, `SELECT coalesce(pin_hash, '') FROM users WHERE id = $1 AND deleted_at IS NULL`, userID).Scan(&hash)
	return hash, notFound(err)
}

func (r *Users) SetPIN(ctx context.Context, userID, hash string) error {
	_, err := r.pool.Exec(ctx, `UPDATE users SET pin_hash = $2 WHERE id = $1`, userID, hash)
	return err
}

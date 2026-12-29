package repository

import (
	"context"

	"lockinspace/auth-service/internal/models"
)

// HasSuperadmin memberi tahu apakah sudah ada superadmin, nonaktif sekalipun.
func (r *Users) HasSuperadmin(ctx context.Context) (found bool, err error) {
	err = r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE role = 'superadmin' AND deleted_at IS NULL)`).Scan(&found)
	return found, err
}

// RecoverSuperadmin mengganti password superadmin, mengaktifkan akunnya, dan menggugurkan semua sesi. Yang dipilih adalah
// superadmin dengan email itu; kalau emailnya sudah diganti lewat aplikasi, superadmin tertua.
func (r *Users) RecoverSuperadmin(ctx context.Context, email, hash string) (models.User, error) {
	u, err := scan(r.pool.QueryRow(ctx, `UPDATE users SET password_hash = $2, password_changed_at = now(), must_change_password = false,
		is_active = true, active_session = NULL
		WHERE id = (SELECT id FROM users WHERE role = 'superadmin' AND deleted_at IS NULL ORDER BY email = $1 DESC, created_at LIMIT 1)
		RETURNING `+columns, email, hash))
	return u, err
}

// TouchSession mencatat bahwa admin masih memakai sesinya.
func (r *Users) TouchSession(ctx context.Context, userID, sessionID string) error {
	_, err := r.pool.Exec(ctx, `UPDATE users SET session_seen_at = now() WHERE id = $1 AND active_session = $2`, userID, sessionID)
	return err
}

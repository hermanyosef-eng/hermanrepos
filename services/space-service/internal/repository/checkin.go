package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"lockinspace/space-service/internal/models"
)

var (
	ErrPINOff    = errors.New("portal staf tidak aktif")
	ErrPINLocked = errors.New("PIN terlalu sering dicoba")
)

const (
	checkinSettings = `title, checkin_code, staff_code, staff_pin_hash IS NOT NULL, CASE WHEN staff_pin_hash IS NOT NULL THEN staff_pin_updated_at END`
	checkinSpace    = `s.id::text, s.title, s.timezone, CASE WHEN s.staff_pin_hash IS NULL THEN 0 ELSE (extract(epoch FROM s.staff_pin_updated_at) * 1000000)::bigint END,
	COALESCE((SELECT jsonb_object_agg(r.id, r.name) FROM rooms r WHERE r.space_id = s.id), '{}')`
)

func scanSettings(row pgx.Row) (out models.CheckinSettings, err error) {
	err = row.Scan(&out.SpaceTitle, &out.CheckinCode, &out.StaffCode, &out.StaffPINSet, &out.StaffPINUpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return out, err
}

func (r *Repo) CheckinSettings(ctx context.Context, id, ownerID string) (models.CheckinSettings, error) {
	return scanSettings(r.pool.QueryRow(ctx, `SELECT `+checkinSettings+` FROM spaces WHERE id = $1 AND provider_id = $2`, id, ownerID))
}

// SetStaffPIN menyimpan hash PIN baru; hash kosong mematikan portal staf. staff_pin_updated_at ikut berubah, jadi sesi staf yang lama
// langsung ditolak.
func (r *Repo) SetStaffPIN(ctx context.Context, id, ownerID, hash string) (models.CheckinSettings, error) {
	return scanSettings(r.pool.QueryRow(ctx, `UPDATE spaces SET staff_pin_hash = NULLIF($3, ''), staff_pin_updated_at = clock_timestamp(),
		staff_pin_attempts = 0, staff_pin_window_at = NULL WHERE id = $1 AND provider_id = $2 RETURNING `+checkinSettings, id, ownerID, hash))
}

// CheckinSpace mencari space dari kode di QR customer.
func (r *Repo) CheckinSpace(ctx context.Context, code string) (models.CheckinSpace, error) {
	return r.checkinBy(ctx, `s.checkin_code = $1`, code)
}

// StaffSpace mencari space dari kode di link portal staf.
func (r *Repo) StaffSpace(ctx context.Context, code string) (models.CheckinSpace, error) {
	return r.checkinBy(ctx, `s.staff_code = $1`, code)
}

func (r *Repo) checkinBy(ctx context.Context, where, code string) (out models.CheckinSpace, err error) {
	err = r.pool.QueryRow(ctx, `SELECT `+checkinSpace+` FROM spaces s WHERE `+where, code).
		Scan(&out.ID, &out.Title, &out.Timezone, &out.StaffPINVersion, &out.Rooms)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return out, err
}

// AttemptStaffPIN mencatat satu percobaan lalu mengembalikan hash PIN-nya. Dicatat sebelum PIN diperiksa, supaya tebakan yang dikirim
// bersamaan tidak lolos dari batasnya.
func (r *Repo) AttemptStaffPIN(ctx context.Context, code string) (hash string, out models.CheckinSpace, err error) {
	err = r.pool.QueryRow(ctx, `UPDATE spaces s SET
			staff_pin_attempts = CASE WHEN s.staff_pin_window_at > now() - $3::interval THEN s.staff_pin_attempts + 1 ELSE 1 END,
			staff_pin_window_at = CASE WHEN s.staff_pin_window_at > now() - $3::interval THEN s.staff_pin_window_at ELSE now() END
		WHERE s.staff_code = $1 AND s.staff_pin_hash IS NOT NULL
			AND (s.staff_pin_window_at IS NULL OR s.staff_pin_window_at <= now() - $3::interval OR s.staff_pin_attempts < $2)
		RETURNING s.staff_pin_hash, `+checkinSpace, code, models.MaxPINAttempts, models.PINWindow).
		Scan(&hash, &out.ID, &out.Title, &out.Timezone, &out.StaffPINVersion, &out.Rooms)
	if !errors.Is(err, pgx.ErrNoRows) {
		return hash, out, err
	}
	if out, err = r.StaffSpace(ctx, code); err == nil {
		err = ErrPINLocked
		if out.StaffPINVersion == 0 {
			err = ErrPINOff
		}
	}
	return "", out, err
}

// ClearPINAttempts dipanggil setelah PIN yang benar.
func (r *Repo) ClearPINAttempts(ctx context.Context, spaceID string) error {
	_, err := r.pool.Exec(ctx, `UPDATE spaces SET staff_pin_attempts = 0, staff_pin_window_at = NULL WHERE id = $1`, spaceID)
	return err
}

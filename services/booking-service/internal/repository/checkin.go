package repository

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"

	"github.com/jackc/pgx/v5"

	"lockinspace/booking-service/internal/models"
)

// newCheckinToken membuat 32 karakter hex acak. Cukup pendek untuk diketik kalau kameranya bermasalah.
func newCheckinToken() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b) // crypto/rand menghentikan program kalau sumber acaknya gagal, jadi tidak pernah mengembalikan error.
	return hex.EncodeToString(b)
}

// CheckinToken mengembalikan token booking yang masih aktif. Booking yang lunas sebelum ada fitur check-in mendapat tokennya di sini.
func (r *Bookings) CheckinToken(ctx context.Context, id string) (token string, err error) {
	err = r.locked(ctx, id, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `UPDATE bookings SET checkin_token = COALESCE(checkin_token, $2)
			WHERE id = $1 AND `+isActive+` RETURNING checkin_token`, id, newCheckinToken()).Scan(&token)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrState
	}
	return token, err
}

func (r *Bookings) ByCheckinToken(ctx context.Context, token string) (models.Booking, error) {
	return scan(r.pool.QueryRow(ctx, `SELECT `+columns+` FROM bookings b WHERE checkin_token = $1`, token))
}

// CheckIn mencatat kedatangan. first hanya true untuk scan pertama; setelah itu booking dikembalikan apa adanya, dengan jam kedatangan
// yang sudah tercatat.
func (r *Bookings) CheckIn(ctx context.Context, id, actorID string) (b models.Booking, first bool, err error) {
	err = r.locked(ctx, id, func(tx pgx.Tx) error {
		b, err = scan(tx.QueryRow(ctx, `UPDATE bookings b SET status = 'CHECKED_IN', checked_in_at = now(), checked_in_by = $2
			WHERE id = $1 AND status = 'CONFIRMED' AND checked_in_at IS NULL RETURNING `+columns, id, actorID))
		return err
	})
	if !errors.Is(err, ErrNotFound) {
		return b, err == nil, err
	}
	b, err = r.ByID(ctx, id)
	return b, false, err
}

// CompleteFinished menandai selesai semua booking yang sesinya sudah lewat, termasuk yang tidak pernah di-scan. Yang pembatalannya masih
// menunggu jawaban dilewati, karena uangnya belum pasti milik siapa.
func (r *Bookings) CompleteFinished(ctx context.Context) (int64, error) {
	tag, err := r.pool.Exec(ctx, `UPDATE bookings b SET status = 'COMPLETED' WHERE b.`+isActive+` AND b.end_time <= now()
		AND NOT EXISTS (SELECT 1 FROM booking_cancellations c WHERE c.booking_id = b.id AND `+isPending+`)`)
	return tag.RowsAffected(), err
}

package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"lockinspace/booking-service/internal/models"
)

// Archive menandai booking yang sesinya, dan payout yang sudah diputuskan yang diajukan, sebelum before.
func (r *Bookings) Archive(ctx context.Context, before time.Time) (int64, error) {
	bookings, err := r.pool.Exec(ctx, `UPDATE bookings SET archived_at = now()
		WHERE archived_at IS NULL AND end_time < $1 AND status NOT IN ('CONFIRMED', 'CHECKED_IN')`, before)
	if err != nil {
		return 0, err
	}
	payouts, err := r.pool.Exec(ctx, `UPDATE payout_requests SET archived_at = now()
		WHERE archived_at IS NULL AND created_at < $1 AND status IN ('PAID', 'REJECTED')`, before)
	return bookings.RowsAffected() + payouts.RowsAffected(), err
}

// ArchivedBookings mengembalikan satu halaman arsip, yang terbaru lebih dulu. Butuh Pager di context.
func (r *Bookings) ArchivedBookings(ctx context.Context) ([]models.Booking, error) {
	p := models.PagerFrom(ctx)
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM bookings WHERE archived_at IS NOT NULL`).Scan(&p.Total); err != nil {
		return nil, err
	}
	rows, err := r.pool.Query(ctx, `SELECT `+columns+` FROM bookings b WHERE archived_at IS NOT NULL ORDER BY end_time DESC, id LIMIT $1 OFFSET $2`,
		models.PageSize, p.Offset())
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.Booking, error) { return scan(row) })
}

// ArchivedPayouts seperti ArchivedBookings, untuk payout.
func (r *Bookings) ArchivedPayouts(ctx context.Context) ([]models.Payout, error) {
	p := models.PagerFrom(ctx)
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM payout_requests WHERE archived_at IS NOT NULL`).Scan(&p.Total); err != nil {
		return nil, err
	}
	rows, err := r.pool.Query(ctx, `SELECT `+payoutColumns+` FROM payout_requests WHERE archived_at IS NOT NULL
		ORDER BY created_at DESC, id LIMIT $1 OFFSET $2`, models.PageSize, p.Offset())
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, payout)
}

// PayoutsBetween mengembalikan semua payout yang diajukan dalam rentang [from, to), aktif maupun arsip.
func (r *Bookings) PayoutsBetween(ctx context.Context, from, to time.Time) ([]models.Payout, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+payoutColumns+` FROM payout_requests WHERE created_at >= $1 AND created_at < $2 ORDER BY created_at, id`, from, to)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, payout)
}

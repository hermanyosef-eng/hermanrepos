package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"lockinspace/booking-service/internal/models"
)

// ErrOwnSlot: jam yang mau diantre sudah dibooking orang itu sendiri.
var ErrOwnSlot = errors.New("jam ini sudah kamu booking")

const waitlistColumns = `id::text, user_id::text, space_id::text, room_id::text, title, slug, timezone, start_time, hours, offered_at`

// JoinWaitlist: mengantre lagi setelah gilirannya lewat berarti mulai dari belakang.
func (r *Bookings) JoinWaitlist(ctx context.Context, w models.Waitlist) error {
	var own bool
	if err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM bookings b WHERE b.renter_id = $1 AND COALESCE(b.room_id, b.space_id) = $2
		AND b.status IN ('PENDING_PAYMENT', 'CONFIRMED') AND b.start_time < $4 AND b.end_time > $3)`, w.UserID, w.RoomID, w.StartTime, w.End()).Scan(&own); err != nil {
		return err
	}
	if own {
		return ErrOwnSlot
	}
	tag, err := r.pool.Exec(ctx, `INSERT INTO waitlist (user_id, space_id, room_id, title, slug, timezone, start_time, hours)
		SELECT $1, $2, $3, $4, $5, $6, $7, $8
		WHERE (SELECT count(*) FROM waitlist WHERE user_id = $1 AND start_time > now()) < $9
		ON CONFLICT (user_id, room_id, start_time, hours) DO UPDATE SET offered_at = NULL, created_at = now()`,
		w.UserID, w.SpaceID, w.RoomID, w.Title, w.Slug, w.Timezone, w.StartTime, w.Hours, models.WaitlistLimit)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrState
	}
	return err
}

// Waitlist mengembalikan antrean yang jadwalnya belum lewat; userID kosong berarti semua, urut dari yang paling lama.
func (r *Bookings) Waitlist(ctx context.Context, userID string) ([]models.Waitlist, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+waitlistColumns+` FROM waitlist
		WHERE start_time > now() AND ($1 = '' OR user_id::text = $1) ORDER BY created_at, id`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.Waitlist])
}

func (r *Bookings) LeaveWaitlist(ctx context.Context, userID, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM waitlist WHERE id = $1 AND user_id = $2`, id, userID)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// PruneWaitlist membuang antrean yang jadwalnya lewat atau sudah dibooking pemiliknya.
func (r *Bookings) PruneWaitlist(ctx context.Context) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM waitlist w WHERE w.start_time <= now() OR EXISTS (SELECT 1 FROM bookings b
		WHERE b.renter_id = w.user_id AND COALESCE(b.room_id, b.space_id) = w.room_id AND b.status IN ('PENDING_PAYMENT', 'CONFIRMED')
		AND b.start_time < w.start_time + w.hours * interval '1 hour' AND b.end_time > w.start_time)`)
	return err
}

// OfferWaitlist menandai giliran; false berarti sudah ditandai proses lain atau antreannya sudah dibatalkan.
func (r *Bookings) OfferWaitlist(ctx context.Context, id string) (bool, error) {
	tag, err := r.pool.Exec(ctx, `UPDATE waitlist SET offered_at = now() WHERE id = $1 AND offered_at IS NULL`, id)
	return err == nil && tag.RowsAffected() == 1, err
}

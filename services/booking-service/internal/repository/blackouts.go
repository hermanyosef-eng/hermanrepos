package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"lockinspace/booking-service/internal/models"
)

const blackoutColumns = `id, space_id, room_id, start_time, end_time, reason, source`

func blackout(row pgx.CollectableRow) (b models.Blackout, err error) {
	err = row.Scan(&b.ID, &b.SpaceID, &b.RoomID, &b.StartTime, &b.EndTime, &b.Reason, &b.Source)
	return b, err
}

// checkBlackout menolak jadwal yang menimpa blokir owner, termasuk jeda buffer di sekitarnya. Antrean room sudah harus dipegang.
func checkBlackout(ctx context.Context, tx pgx.Tx, b models.Booking, buffer time.Duration) error {
	var blocked bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM room_blackouts WHERE room_id = $1 AND start_time < $3 AND end_time > $2)`,
		b.RoomID, b.StartTime.Add(-buffer), b.EndTime.Add(buffer)).Scan(&blocked)
	if err == nil && blocked {
		err = ErrOverlap
	}
	return err
}

// AddBlackout menyimpan blokir kalau tidak menimpa booking yang masih aktif. Antre per room bersama pembuatan booking.
func (r *Bookings) AddBlackout(ctx context.Context, b models.Blackout) (out models.Blackout, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if err := lockRoom(ctx, tx, b.RoomID); err != nil {
			return err
		}
		// Hold yang sudah kedaluwarsa dilepas dulu, supaya tidak ikut menghalangi dan tidak bisa dibayar belakangan.
		slot := models.Booking{RoomID: b.RoomID, StartTime: b.StartTime, EndTime: b.EndTime}
		if err := r.clearSlot(ctx, tx, slot, "", 0); err != nil {
			return err
		}
		var booked bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM bookings WHERE `+roomID+` = $1
			AND status IN ('PENDING_PAYMENT', 'CONFIRMED', 'CHECKED_IN') AND start_time < $3 AND end_time > $2)`,
			b.RoomID, b.StartTime, b.EndTime).Scan(&booked); err != nil {
			return err
		}
		if booked {
			return ErrOverlap
		}
		rows, err := tx.Query(ctx, `INSERT INTO room_blackouts (space_id, room_id, start_time, end_time, reason)
			VALUES ($1, $2, $3, $4, $5) RETURNING `+blackoutColumns, b.SpaceID, b.RoomID, b.StartTime, b.EndTime, b.Reason)
		if err != nil {
			return err
		}
		out, err = pgx.CollectExactlyOneRow(rows, blackout)
		return err
	})
	return out, err
}

// Blackouts berisi blokir satu space yang belum lewat.
func (r *Bookings) Blackouts(ctx context.Context, spaceID string) ([]models.Blackout, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+blackoutColumns+` FROM room_blackouts
		WHERE space_id = $1 AND end_time > now() ORDER BY start_time LIMIT 500`, spaceID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, blackout)
}

func (r *Bookings) Blackout(ctx context.Context, id string) (models.Blackout, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+blackoutColumns+` FROM room_blackouts WHERE id = $1`, id)
	if err != nil {
		return models.Blackout{}, err
	}
	b, err := pgx.CollectExactlyOneRow(rows, blackout)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return b, err
}

func (r *Bookings) DeleteBlackout(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM room_blackouts WHERE id = $1 AND source = ''`, id)
	return err
}

// ClosureBookings: booking terbayar yang belum selesai dan memakai ruangan itu pada rentang tanggal setempat.
func (r *Bookings) ClosureBookings(ctx context.Context, spaceID, room, from, until string) ([]models.BookedTime, error) {
	rows, err := r.pool.Query(ctx, `SELECT id::text, start_time, end_time FROM bookings
		WHERE space_id = $1 AND `+roomID+` = $2 AND status = 'CONFIRMED' AND end_time > now()
		AND ($3 = '' OR ((end_time - interval '1 microsecond') AT TIME ZONE timezone)::date >= NULLIF($3, '')::date)
		AND ($4 = '' OR (start_time AT TIME ZONE timezone)::date <= NULLIF($4, '')::date)
		ORDER BY start_time LIMIT 200`, spaceID, room, from, until)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.BookedTime])
}

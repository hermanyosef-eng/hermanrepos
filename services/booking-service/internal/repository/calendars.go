package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"lockinspace/booking-service/internal/calendar"
	"lockinspace/booking-service/internal/models"
)

const calendarColumns = `room_id::text, space_id::text, provider, url, '', timezone, last_synced_at, failed`

func (r *Bookings) SaveCalendar(ctx context.Context, c models.RoomCalendar) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO room_calendars (room_id, space_id, url, timezone) VALUES ($1, $2, $3, $4)
		ON CONFLICT (room_id) DO UPDATE SET url = $3, timezone = $4, failed = false, last_synced_at = NULL`, c.RoomID, c.SpaceID, c.URL, c.Timezone)
	return err
}

// DeleteCalendar ikut membuang blokir yang berasal darinya.
func (r *Bookings) DeleteCalendar(ctx context.Context, roomID string) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM room_calendars WHERE room_id = $1`, roomID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `DELETE FROM room_blackouts WHERE room_id = $1 AND source = 'ical'`, roomID)
		return err
	})
}

func (r *Bookings) Calendars(ctx context.Context, spaceID string) ([]models.RoomCalendar, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+calendarColumns+` FROM room_calendars WHERE space_id = $1 ORDER BY created_at`, spaceID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.RoomCalendar])
}

// StaleCalendars berisi kalender yang belum disinkronkan 30 menit terakhir.
func (r *Bookings) StaleCalendars(ctx context.Context) ([]models.RoomCalendar, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+calendarColumns+` FROM room_calendars
		WHERE last_synced_at IS NULL OR last_synced_at < now() - interval '30 minutes' ORDER BY last_synced_at NULLS FIRST LIMIT 20`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.RoomCalendar])
}

// ReplaceImported mengganti blokir hasil impor satu room. busy nil berarti sync gagal: blokir lama dipertahankan.
// Booking yang sudah ada tidak disentuh.
func (r *Bookings) ReplaceImported(ctx context.Context, c models.RoomCalendar, busy []calendar.Busy, failed bool) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if err := lockRoom(ctx, tx, c.RoomID); err != nil {
			return err
		}
		var url string
		err := tx.QueryRow(ctx, `UPDATE room_calendars SET last_synced_at = now(), failed = $2 WHERE room_id = $1 RETURNING url`, c.RoomID, failed).Scan(&url)
		// Dihapus atau diganti selagi diunduh: hasilnya dibuang.
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && url != c.URL) || failed {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			return err
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM room_blackouts WHERE room_id = $1 AND source = 'ical'`, c.RoomID); err != nil {
			return err
		}
		rows := make([][]any, len(busy))
		for i, b := range busy {
			rows[i] = []any{c.SpaceID, c.RoomID, b.Start, b.End, "Google Calendar / iCal", "ical", b.UID}
		}
		_, err = tx.CopyFrom(ctx, pgx.Identifier{"room_blackouts"}, []string{"space_id", "room_id", "start_time", "end_time", "reason", "source", "external_uid"}, pgx.CopyFromRows(rows))
		return err
	})
}

package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"lockinspace/booking-service/internal/models"
)

const effectiveNote = `COALESCE(NULLIF(b.access_note, ''), n.note, '')`
const accessJoin = ` FROM bookings b LEFT JOIN room_access_notes n ON n.room_id = COALESCE(b.room_id, b.space_id) `

// AccessNotes: catatan akses yang berlaku untuk tiap booking. Yang kosong tidak ikut.
func (r *Bookings) AccessNotes(ctx context.Context, bookingIDs []string) (map[string]string, error) {
	rows, err := r.pool.Query(ctx, `SELECT b.id::text, `+effectiveNote+accessJoin+`WHERE b.id = ANY($1::uuid[])`, bookingIDs)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	var id, note string
	_, err = pgx.ForEachRow(rows, []any{&id, &note}, func() error {
		if note != "" {
			out[id] = note
		}
		return nil
	})
	return out, err
}

func (r *Bookings) RoomAccessNotes(ctx context.Context, spaceID string) ([]models.RoomAccessNote, error) {
	rows, err := r.pool.Query(ctx, `SELECT room_id::text, note FROM room_access_notes WHERE space_id = $1 ORDER BY room_id`, spaceID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.RoomAccessNote])
}

// SetRoomAccessNote menyimpan catatan bawaan; kosong berarti dihapus.
func (r *Bookings) SetRoomAccessNote(ctx context.Context, spaceID, roomID, note string) error {
	if note == "" {
		_, err := r.pool.Exec(ctx, `DELETE FROM room_access_notes WHERE room_id = $1 AND space_id = $2`, roomID, spaceID)
		return err
	}
	_, err := r.pool.Exec(ctx, `INSERT INTO room_access_notes (room_id, space_id, note) VALUES ($1, $2, $3)
		ON CONFLICT (room_id) DO UPDATE SET note = EXCLUDED.note, updated_at = now() WHERE room_access_notes.space_id = EXCLUDED.space_id`, roomID, spaceID, note)
	return err
}

// SetBookingAccessNote mengganti catatan satu booking lunas milik ownerID, dan mengembalikan penyewa serta nama space-nya.
func (r *Bookings) SetBookingAccessNote(ctx context.Context, ownerID, bookingID, note string) (renterID, title string, err error) {
	err = r.pool.QueryRow(ctx, `UPDATE bookings SET access_note = $3
		WHERE id = $1 AND owner_id = $2 AND status IN ('CONFIRMED', 'CHECKED_IN') AND end_time > now()
		RETURNING renter_id::text, space_title`, bookingID, ownerID, note).Scan(&renterID, &title)
	return renterID, title, noRows(err)
}

// BookingAccessNote: catatan yang sedang berlaku, untuk diisikan ke form owner.
func (r *Bookings) BookingAccessNote(ctx context.Context, ownerID, bookingID string) (note string, err error) {
	err = r.pool.QueryRow(ctx, `SELECT `+effectiveNote+accessJoin+`WHERE b.id = $1 AND b.owner_id = $2`, bookingID, ownerID).Scan(&note)
	return note, noRows(err)
}

func noRows(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

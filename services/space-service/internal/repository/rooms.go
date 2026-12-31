package repository

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"

	"github.com/jackc/pgx/v5"

	"lockinspace/space-service/internal/models"
)

var (
	ErrRoomLimit = errors.New("room di space ini sudah terlalu banyak")
	ErrLastRoom  = errors.New("space harus punya minimal satu room aktif")
)

const roomColumns = `r.id::text, r.space_id::text, r.name, r.category, c.name, COALESCE(c.icon, ''), COALESCE(r.description, ''), r.area_sqm::float8, r.capacity,
	r.price_per_hour, r.min_duration_hours, r.duration_step_hours, r.buffer_minutes, r.is_active, r.created_at, r.updated_at,
	r.op_status, r.op_note, COALESCE(to_char(r.op_from, 'YYYY-MM-DD'), ''), COALESCE(to_char(r.op_until, 'YYYY-MM-DD'), ''),
	r.price_rules, r.last_minute_percent`

func (r *Repo) rooms(ctx context.Context, tail string, args ...any) ([]models.Room, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+roomColumns+` FROM rooms r JOIN space_categories c ON c.slug = r.category `+tail, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.Room])
}

// Rooms mengembalikan semua room di satu space, termasuk yang nonaktif.
func (r *Repo) Rooms(ctx context.Context, spaceID string) ([]models.Room, error) {
	return r.rooms(ctx, `WHERE r.space_id = $1 ORDER BY r.created_at, r.id`, spaceID)
}

func (r *Repo) Room(ctx context.Context, id string) (models.Room, error) {
	list, err := r.rooms(ctx, `WHERE r.id = $1`, id)
	if err == nil && len(list) == 0 {
		err = ErrNotFound
	}
	if err != nil {
		return models.Room{}, err
	}
	return list[0], nil
}

// changeRooms mengunci space milik providerID (kosong berarti admin), menjalankan fn, lalu menyamakan ringkasan space
// dengan room aktifnya. Kuncinya membuat batas jumlah room aman dari dua request bersamaan.
func (r *Repo) changeRooms(ctx context.Context, spaceID, providerID string, fn func(tx pgx.Tx) (id string, err error)) (models.Room, error) {
	var id string
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `SELECT 1 FROM spaces WHERE id = $1 AND ($2 = '' OR provider_id = NULLIF($2, '')::uuid) FOR UPDATE`, spaceID, providerID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		if id, err = fn(tx); err != nil {
			return err
		}
		if tag, err = tx.Exec(ctx, syncSpace, spaceID); err == nil && tag.RowsAffected() == 0 {
			err = ErrLastRoom
		}
		return err
	})
	if err != nil {
		return models.Room{}, translate(err)
	}
	return r.Room(ctx, id)
}

// syncSpace tidak mengubah apa pun kalau tidak ada room aktif.
const syncSpace = `
	UPDATE spaces s SET price_per_hour = x.price, max_capacity = x.capacity, min_duration_hours = x.min_hours
	FROM (SELECT min(price_per_hour) AS price, max(capacity) AS capacity, min(min_duration_hours) AS min_hours
	      FROM rooms WHERE space_id = $1 AND is_active) x
	WHERE s.id = $1 AND x.price IS NOT NULL`

const insertRoom = `
	INSERT INTO rooms (id, space_id, name, category, description, area_sqm, capacity, price_per_hour, min_duration_hours,
	                   duration_step_hours, buffer_minutes, is_active, created_at)
	VALUES (COALESCE(NULLIF($1, '')::uuid, gen_random_uuid()), $2, $3, $4, NULLIF($5, ''), $6, $7, $8, $9, $10, $11, $12,
	        now() + $13 * interval '1 microsecond') RETURNING id::text`

// roomArgs: order menjaga urutan room yang dibuat dalam satu transaksi.
func roomArgs(id, spaceID string, in models.RoomInput, order int) []any {
	return []any{id, spaceID, in.Name, in.Category, in.Description, in.AreaSqm, in.Capacity, in.PricePerHour, in.MinDurationHours,
		in.DurationStepHours, in.BufferMinutes, in.IsActive, order}
}

func (r *Repo) CreateRoom(ctx context.Context, spaceID, providerID string, in models.RoomInput) (models.Room, error) {
	return r.changeRooms(ctx, spaceID, providerID, func(tx pgx.Tx) (id string, err error) {
		var count int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM rooms WHERE space_id = $1`, spaceID).Scan(&count); err != nil {
			return "", err
		}
		if count >= models.MaxRooms {
			return "", ErrRoomLimit
		}
		err = tx.QueryRow(ctx, insertRoom, roomArgs("", spaceID, in, 0)...).Scan(&id)
		return id, err
	})
}

// UpdateRoom juga dipakai untuk menonaktifkan. Room tidak pernah dihapus karena booking lama merujuk ke sana.
func (r *Repo) UpdateRoom(ctx context.Context, room models.Room, providerID string, in models.RoomInput) (models.Room, error) {
	return r.changeRooms(ctx, room.SpaceID, providerID, func(tx pgx.Tx) (string, error) {
		_, err := tx.Exec(ctx, `
			UPDATE rooms SET name = $2, category = $3, description = NULLIF($4, ''), area_sqm = $5, capacity = $6, price_per_hour = $7,
			                 min_duration_hours = $8, duration_step_hours = $9, buffer_minutes = $10, is_active = $11, updated_at = now(),
			                 op_status = $12, op_note = $13, op_from = NULLIF($14, '')::date, op_until = NULLIF($15, '')::date
			WHERE id = $1`, room.ID, in.Name, in.Category, in.Description, in.AreaSqm, in.Capacity, in.PricePerHour,
			in.MinDurationHours, in.DurationStepHours, in.BufferMinutes, in.IsActive,
			in.Status, in.StatusNote, in.ClosedFrom, in.ClosedUntil)
		return room.ID, err
	})
}

// queueRooms menyimpan room space baru. Tanpa daftar room, satu room default dibuat dari isi formulir space, dengan ID
// yang sama dengan space-nya. Aturan yang sama dipakai migrasi dan booking-service untuk data lama.
func queueRooms(batch *pgx.Batch, spaceID string, in models.SpaceInput) {
	if len(in.Rooms) == 0 {
		batch.Queue(`
			INSERT INTO rooms (id, space_id, name, category, area_sqm, capacity, price_per_hour, min_duration_hours, duration_step_hours, buffer_minutes)
			SELECT s.id, s.id, s.title, c.slug, s.area_sqm, s.max_capacity, s.price_per_hour, s.min_duration_hours, s.duration_step_hours, s.buffer_minutes
			FROM spaces s JOIN space_categories c ON c.id = s.category_id WHERE s.id = $1`, spaceID)
		return
	}
	for i, room := range in.Rooms {
		batch.Queue(insertRoom, roomArgs("", spaceID, room, i)...)
	}
}

// CalendarToken mengembalikan kunci feed kalender room, dan membuatnya kalau belum ada. rotate menggantinya, sehingga URL lama mati.
func (r *Repo) CalendarToken(ctx context.Context, roomID string, rotate bool) (token string, err error) {
	raw := make([]byte, 32)
	_, _ = rand.Read(raw) // Tidak pernah gagal sejak Go 1.24.
	err = r.pool.QueryRow(ctx, `UPDATE rooms SET ical_feed_token = CASE WHEN $3 THEN $2 ELSE COALESCE(ical_feed_token, $2) END
		WHERE id = $1 RETURNING ical_feed_token`, roomID, hex.EncodeToString(raw), rotate).Scan(&token)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return token, err
}

// RoomCalendar mengembalikan ErrNotFound kalau token-nya salah, sama seperti room yang tidak ada atau belum punya feed.
func (r *Repo) RoomCalendar(ctx context.Context, roomID, token string) (models.RoomCalendar, error) {
	var out models.RoomCalendar
	var saved string
	err := r.pool.QueryRow(ctx, `
		SELECT s.title || CASE WHEN (SELECT count(*) FROM rooms x WHERE x.space_id = s.id) > 1 THEN ', ' || r.name ELSE '' END,
		       concat_ws(', ', s.address, s.location_city), COALESCE(r.ical_feed_token, '')
		FROM rooms r JOIN spaces s ON s.id = r.space_id WHERE r.id = $1`, roomID).Scan(&out.Title, &out.Location, &saved)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && (saved == "" || subtle.ConstantTimeCompare([]byte(saved), []byte(token)) != 1) {
		return models.RoomCalendar{}, ErrNotFound
	}
	return out, err
}

// SetPricing mengganti aturan harga satu ruangan. Kepemilikannya sudah diperiksa pemanggil.
func (r *Repo) SetPricing(ctx context.Context, roomID string, p models.Pricing) error {
	_, err := r.pool.Exec(ctx, `UPDATE rooms SET price_rules = $2, last_minute_percent = $3, updated_at = now() WHERE id = $1`, roomID, p.PriceRules, p.LastMinutePercent)
	return err
}

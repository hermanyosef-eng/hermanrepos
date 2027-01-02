package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"lockinspace/booking-service/internal/models"
)

const eventColumns = `id::text, slug, organizer_id::text, organizer_role, title, description, city, venue,
	COALESCE(space_id::text, ''), COALESCE(room_id::text, ''), space_name, space_slug, timezone, start_time, end_time,
	youtube, image, status, pinned, reject_note, '', '', currency,
	sales_start, sales_end, '', '', commission_pct, COALESCE(community_id::text, ''), latitude, longitude`

func events(rows pgx.Rows, err error) ([]models.Event, error) {
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[models.Event])
	for i := range out {
		out[i].Localize()
	}
	return out, err
}

// lockEventRoom menutup ruangan selama acara. Ditolak kalau jamnya sudah dibooking.
func (r *Bookings) lockEventRoom(ctx context.Context, tx pgx.Tx, e models.Event) error {
	if e.RoomID == "" {
		return nil
	}
	if err := lockRoom(ctx, tx, e.RoomID); err != nil {
		return err
	}
	slot := models.Booking{RoomID: e.RoomID, StartTime: e.StartTime, EndTime: e.EndTime}
	if err := r.clearSlot(ctx, tx, slot, "", 0); err != nil {
		return err
	}
	var taken bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM bookings WHERE `+roomID+` = $1
			AND status IN ('PENDING_PAYMENT', 'CONFIRMED', 'CHECKED_IN') AND start_time < $3 AND end_time > $2)
		OR EXISTS (SELECT 1 FROM room_blackouts WHERE room_id = $1 AND source = 'event' AND start_time < $3 AND end_time > $2)`,
		e.RoomID, e.StartTime, e.EndTime).Scan(&taken); err != nil {
		return err
	}
	if taken {
		return ErrOverlap
	}
	_, err := tx.Exec(ctx, `INSERT INTO room_blackouts (space_id, room_id, start_time, end_time, reason, source, external_uid)
		VALUES ($1, $2, $3, $4, $5, 'event', $6)`, e.SpaceID, e.RoomID, e.StartTime, e.EndTime, e.Title, e.ID)
	return err
}

// CreateEvent menyimpan event; yang langsung tayang sekaligus mengunci ruangannya.
func (r *Bookings) CreateEvent(ctx context.Context, e models.Event) (out models.Event, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		list, err := events(tx.Query(ctx, `INSERT INTO events (slug, organizer_id, organizer_role, title, description, city, venue, space_id, room_id,
				space_name, space_slug, timezone, start_time, end_time, youtube, image, status, currency, sales_start, sales_end, commission_pct, community_id, latitude, longitude)
			VALUES ($1, $2, $3, $4, $5, $6, $7, NULLIF($8, '')::uuid, NULLIF($9, '')::uuid, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, NULLIF($22, '')::uuid, $23, $24)
			RETURNING `+eventColumns, e.Slug, e.OrganizerID, e.OrganizerRole, e.Title, e.Description, e.City, e.Venue, e.SpaceID, e.RoomID,
			e.SpaceName, e.SpaceSlug, e.Timezone, e.StartTime, e.EndTime, e.Youtube, e.Image, e.Status, e.Currency, e.SalesStartTime, e.SalesEndTime, e.CommissionPct,
			e.CommunityID, e.Latitude, e.Longitude))
		if err != nil {
			return err
		}
		out = list[0]
		for i, d := range e.Documents {
			if _, err := tx.Exec(ctx, `INSERT INTO event_documents (event_id, position, file, name) VALUES ($1, $2, $3, $4)`, out.ID, i, d.File, d.Name); err != nil {
				return err
			}
		}
		out.Documents = e.Documents
		for i, t := range e.Tickets {
			if err := tx.QueryRow(ctx, `INSERT INTO ticket_types (event_id, position, name, price, quota, day) VALUES ($1, $2, $3, $4, $5, NULLIF($6, '')::date) RETURNING id::text`,
				out.ID, i, t.Name, t.Price, t.Quota, t.Day).Scan(&t.ID); err != nil {
				return err
			}
			out.Tickets = append(out.Tickets, t)
		}
		for i, s := range e.Sessions {
			if err := tx.QueryRow(ctx, `INSERT INTO event_sessions (event_id, position, name, day, start_time, end_time, capacity)
				VALUES ($1, $2, $3, $4::date, $5::time, $6::time, $7) RETURNING id::text`, out.ID, i, s.Name, s.Day, s.Start, s.End, s.Capacity).Scan(&s.ID); err != nil {
				return err
			}
			out.Sessions = append(out.Sessions, s)
		}
		if out.Status == models.EventPublished {
			return r.lockEventRoom(ctx, tx, out)
		}
		return nil
	})
	return out, err
}

// PublicEvents: yang tayang dan belum selesai, disematkan dulu lalu yang paling dekat. date (YYYY-MM-DD) opsional.
func (r *Bookings) PublicEvents(ctx context.Context, date string, limit, offset int) ([]models.Event, int, error) {
	const where = ` FROM events WHERE status = 'PUBLISHED' AND end_time > now()
		AND ($1 = '' OR $1::date BETWEEN (start_time AT TIME ZONE timezone)::date AND (end_time AT TIME ZONE timezone)::date)`
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*)`+where, date).Scan(&total); err != nil {
		return nil, 0, err
	}
	out, err := events(r.pool.Query(ctx, `SELECT `+eventColumns+where+` ORDER BY pinned DESC, start_time, id LIMIT $2 OFFSET $3`, date, limit, offset))
	return out, total, err
}

func (r *Bookings) PublicEvent(ctx context.Context, slug string) (models.Event, error) {
	out, err := events(r.pool.Query(ctx, `SELECT `+eventColumns+` FROM events WHERE slug = $1 AND status = 'PUBLISHED' AND end_time > now()`, slug))
	if err == nil && len(out) == 0 {
		err = ErrNotFound
	}
	if err != nil {
		return models.Event{}, err
	}
	return out[0], r.addTickets(ctx, out[:1])
}

// Events berisi event satu penyelenggara, atau semuanya untuk admin (organizerID kosong). Yang menunggu tampil dulu.
func (r *Bookings) Events(ctx context.Context, organizerID string) ([]models.Event, error) {
	out, err := events(r.pool.Query(ctx, `SELECT `+eventColumns+` FROM events WHERE $1 = '' OR organizer_id::text = $1
		ORDER BY (status = 'PENDING') DESC, created_at DESC LIMIT 200`, organizerID))
	if err != nil {
		return nil, err
	}
	if err := r.addDocuments(ctx, out); err != nil {
		return nil, err
	}
	return out, r.addTickets(ctx, out)
}

// ReviewEvent menyetujui (note kosong) atau menolak event yang masih menunggu.
// EventOrganizer mengembalikan pembuat event dan perannya saat membuatnya.
func (r *Bookings) EventOrganizer(ctx context.Context, id string) (organizerID, role string, err error) {
	err = r.pool.QueryRow(ctx, `SELECT organizer_id::text, organizer_role FROM events WHERE id = $1`, id).Scan(&organizerID, &role)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return organizerID, role, err
}

func (r *Bookings) ReviewEvent(ctx context.Context, id, adminID, note string) (out models.Event, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		status := models.EventPublished
		if note != "" {
			status = models.EventRejected
		}
		list, err := events(tx.Query(ctx, `UPDATE events SET status = $2, reject_note = $3, reviewed_by = $4
			WHERE id = $1 AND status = 'PENDING' AND ($2 = 'REJECTED' OR start_time > now()) RETURNING `+eventColumns, id, status, note, adminID))
		if err != nil {
			return err
		}
		if len(list) == 0 {
			return ErrState
		}
		out = list[0]
		if status == models.EventPublished {
			return r.lockEventRoom(ctx, tx, out)
		}
		return nil
	})
	return out, err
}

func (r *Bookings) PinEvent(ctx context.Context, id string, pinned bool) error {
	tag, err := r.pool.Exec(ctx, `UPDATE events SET pinned = $2 WHERE id = $1 AND status = 'PUBLISHED'`, id, pinned)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrState
	}
	return err
}

// DeleteEvent hanya untuk milik sendiri yang belum tayang.
func (r *Bookings) DeleteEvent(ctx context.Context, id, organizerID string) error {
	var status string
	err := r.pool.QueryRow(ctx, `SELECT status FROM events WHERE id = $1 AND organizer_id = $2`, id, organizerID).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	tag, err := r.pool.Exec(ctx, `DELETE FROM events WHERE id = $1 AND status NOT IN ('PUBLISHED', 'CANCELLED')`, id)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrState
	}
	return err
}

// addDocuments hanya dipakai di daftar kelola; halaman publik tidak pernah memuat dokumen.
func (r *Bookings) addDocuments(ctx context.Context, list []models.Event) error {
	at := map[string]int{}
	ids := make([]string, len(list))
	for i, e := range list {
		at[e.ID], ids[i] = i, e.ID
	}
	rows, err := r.pool.Query(ctx, `SELECT event_id::text, file, name FROM event_documents WHERE event_id = ANY($1::uuid[]) ORDER BY position`, ids)
	if err != nil {
		return err
	}
	var event string
	var d models.EventDocument
	_, err = pgx.ForEachRow(rows, []any{&event, &d.File, &d.Name}, func() error {
		list[at[event]].Documents = append(list[at[event]].Documents, d)
		return nil
	})
	return err
}

// EventDocument mengembalikan nama asli dokumen, hanya untuk penyelenggaranya atau admin.
func (r *Bookings) EventDocument(ctx context.Context, eventID, file, userID string, admin bool) (name string, err error) {
	err = r.pool.QueryRow(ctx, `SELECT d.name FROM event_documents d JOIN events e ON e.id = d.event_id
		WHERE e.id = $1 AND d.file = $2 AND (e.organizer_id = $3 OR $4)`, eventID, file, userID, admin).Scan(&name)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return name, err
}

func (r *Bookings) EventDocumentFiles(ctx context.Context, eventID string) ([]string, error) {
	rows, err := r.pool.Query(ctx, `SELECT file FROM event_documents WHERE event_id = $1`, eventID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func (r *Bookings) TicketCommission(ctx context.Context) (int, error) {
	var pct int
	err := r.pool.QueryRow(ctx, `SELECT COALESCE((SELECT value FROM platform_settings WHERE key = 'ticket_commission'), $1)`, models.DefaultTicketCommission).Scan(&pct)
	return pct, err
}

func (r *Bookings) SetTicketCommission(ctx context.Context, pct int, adminID string) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO platform_settings (key, enabled, value, updated_by) VALUES ('ticket_commission', true, $1, $2)
		ON CONFLICT (key) DO UPDATE SET value = $1, updated_by = $2, updated_at = now()`, pct, adminID)
	return err
}

// HasEventSlug dipakai seed supaya event contoh tidak dibuat dua kali.
func (r *Bookings) HasEventSlug(ctx context.Context, slug string) (found bool, err error) {
	err = r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM events WHERE slug = $1)`, slug).Scan(&found)
	return found, err
}

// CommunityListings: event dan experience atas nama satu komunitas, terbaru lebih dulu.
func (r *Bookings) CommunityListings(ctx context.Context, communityID string) ([]models.CommunityListing, error) {
	rows, err := r.pool.Query(ctx, `SELECT kind, title, slug, status FROM (
		SELECT 'event' AS kind, title, slug, status::text AS status, created_at FROM events WHERE community_id = $1
		UNION ALL SELECT 'experience', title, slug, status::text, created_at FROM experiences WHERE community_id = $1) l
		ORDER BY created_at DESC LIMIT 100`, communityID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.CommunityListing])
}

// EventCommunity kosong berarti eventnya tidak membawa nama komunitas.
func (r *Bookings) EventCommunity(ctx context.Context, id string) (community string, err error) {
	err = r.pool.QueryRow(ctx, `SELECT COALESCE(community_id::text, '') FROM events WHERE id = $1`, id).Scan(&community)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return community, err
}

func (r *Bookings) DetachEventCommunity(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `UPDATE events SET community_id = NULL WHERE id = $1`, id)
	return err
}

func (r *Bookings) DetachExperienceCommunity(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `UPDATE experiences SET community_id = NULL WHERE id = $1`, id)
	return err
}

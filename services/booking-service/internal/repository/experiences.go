package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"lockinspace/booking-service/internal/models"
)

var (
	ErrSlotFull    = errors.New("jadwal penuh atau sudah tidak dijual")
	ErrPendingHold = errors.New("terlalu banyak pesanan belum dibayar")
)

const (
	experiencePageSize = 12
	maxPendingHolds    = 3
	// Saat slot mulai dan selesai, di zona waktu experience. Alias: s = experience_slots, e = experiences.
	slotStarts = `((s.slot_date + s.start_time) AT TIME ZONE e.timezone)`
	slotEnds   = `((s.slot_date + s.end_time) AT TIME ZONE e.timezone)`

	// experienceSales: bagian host (space owner) dari booking experience yang sudah lunas. Cair 3 hari sesudah sesinya selesai.
	experienceSales = ` FROM experience_bookings b JOIN experience_slots s ON s.id = b.slot_id JOIN experiences e ON e.id = s.experience_id
		WHERE e.host_id = $1::uuid AND e.host_role = 'spaceowner' AND b.status IN ('PAID', 'COMPLETED') `
	experienceMatured = slotEnds + ` + interval '3 days' <= now()`

	experienceColumns = `id::text, slug, title, summary, description, city, category, duration_minutes, meeting_point_text,
		COALESCE(meeting_space_id::text, ''), meeting_space_name, meeting_space_slug, host_id::text, host_role, COALESCE(community_id::text, ''),
		included_items, excluded_items, cover_image_url, gallery_urls, open_price_per_person, private_price_per_group, max_group_size,
		currency, timezone, commission_pct, transport, activity_level, status, review_note, latitude, longitude`
)

// ExperienceList hanya berisi yang tayang.
func (r *Bookings) ExperienceList(ctx context.Context, f models.ExperienceFilter) (out models.ExperienceList, err error) {
	like := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(f.Query) + "%"
	const from = ` FROM experiences e WHERE e.status = 'PUBLISHED' AND ($1 = '' OR lower(e.city) = lower($1)) AND ($2 = '' OR e.category = $2)
		AND ($3 <> 'OPEN' OR e.open_price_per_person IS NOT NULL) AND ($3 <> 'PRIVATE' OR e.private_price_per_group IS NOT NULL)
		AND (e.title ILIKE $4 OR e.summary ILIKE $4)`
	args := []any{f.City, f.Category, f.Mode, like}
	var total int
	if err = r.pool.QueryRow(ctx, `SELECT count(*)`+from, args...).Scan(&total); err != nil {
		return out, err
	}
	out.TotalPages = max(1, (total+experiencePageSize-1)/experiencePageSize)
	const card = `SELECT e.id::text, e.slug, e.title, e.summary, e.city, e.category, e.duration_minutes, e.cover_image_url,
		e.open_price_per_person, e.private_price_per_group, e.currency, COALESCE(n.day, ''), COALESCE(n.at, '') FROM experiences e
		LEFT JOIN LATERAL (SELECT to_char(s.slot_date, 'YYYY-MM-DD') AS day, to_char(s.start_time, 'HH24:MI') AS at FROM experience_slots s
			WHERE s.experience_id = e.id AND s.status = 'AVAILABLE' AND ($3 = '' OR s.booking_mode = $3) AND ` + slotStarts + ` > now()
			ORDER BY s.slot_date, s.start_time LIMIT 1) n ON true`
	rows, err := r.pool.Query(ctx, card+strings.TrimPrefix(from, ` FROM experiences e`)+` ORDER BY n.day NULLS LAST, e.created_at DESC, e.id LIMIT $5 OFFSET $6`,
		append(args, experiencePageSize, (max(f.Page, 1)-1)*experiencePageSize)...)
	if err != nil {
		return out, err
	}
	if out.Experiences, err = pgx.CollectRows(rows, pgx.RowToStructByPos[models.ExperienceCard]); err != nil {
		return out, err
	}
	rows, err = r.pool.Query(ctx, `SELECT DISTINCT city FROM experiences WHERE status = 'PUBLISHED' ORDER BY city`)
	if err != nil {
		return out, err
	}
	out.Cities, err = pgx.CollectRows(rows, pgx.RowTo[string])
	return out, err
}

func (r *Bookings) experiencesWhere(ctx context.Context, where string, args ...any) ([]models.Experience, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+experienceColumns+` FROM experiences `+where, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.Experience])
}

// Experiences untuk pengelolaan: hostID kosong berarti semuanya (admin).
func (r *Bookings) Experiences(ctx context.Context, hostID string) ([]models.Experience, error) {
	return r.experiencesWhere(ctx, `WHERE $1 = '' OR host_id::text = $1 ORDER BY (status = 'PENDING_APPROVAL') DESC, updated_at DESC LIMIT 200`, hostID)
}

// Experience memuat satu experience berdasarkan slug (publik, hanya yang tayang) atau ID, beserta itinerary-nya.
func (r *Bookings) Experience(ctx context.Context, id, slug string) (models.Experience, error) {
	list, err := r.experiencesWhere(ctx, `WHERE ($1 <> '' AND id::text = $1) OR ($2 <> '' AND slug = $2 AND status = 'PUBLISHED')`, id, slug)
	if err == nil && len(list) == 0 {
		err = ErrNotFound
	}
	if err != nil {
		return models.Experience{}, err
	}
	e := list[0]
	rows, err := r.pool.Query(ctx, `SELECT time_label, title, description, stay_minutes FROM experience_itineraries WHERE experience_id = $1 ORDER BY step_order`, e.ID)
	if err != nil {
		return e, err
	}
	e.Itinerary, err = pgx.CollectRows(rows, pgx.RowToStructByPos[models.ItineraryStep])
	return e, err
}

// SaveExperience membuat (ID kosong) atau mengubah experience beserta itinerary-nya. Mengubah hanya saat DRAFT atau PAUSED,
// dan hasilnya kembali DRAFT supaya ditinjau ulang.
func (r *Bookings) SaveExperience(ctx context.Context, e models.Experience) (id string, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		args := []any{e.Title, e.Summary, e.Description, e.City, e.Category, e.DurationMinutes, e.MeetingPointText, e.MeetingSpaceID, e.MeetingSpaceName,
			e.MeetingSpaceSlug, e.CommunityID, e.IncludedItems, e.ExcludedItems, e.CoverImageURL, e.GalleryURLs, e.OpenPricePerPerson, e.PrivatePricePerGroup,
			e.MaxGroupSize, e.Currency, e.Timezone, e.Latitude, e.Longitude, e.Transport, e.ActivityLevel}
		const cols = `title, summary, description, city, category, duration_minutes, meeting_point_text, meeting_space_id, meeting_space_name,
			meeting_space_slug, community_id, included_items, excluded_items, cover_image_url, gallery_urls, open_price_per_person, private_price_per_group,
			max_group_size, currency, timezone, latitude, longitude, transport, activity_level`
		const vals = `$1, $2, $3, $4, $5, $6, $7, NULLIF($8, '')::uuid, $9, $10, NULLIF($11, '')::uuid, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24`
		if e.ID == "" {
			err := tx.QueryRow(ctx, `INSERT INTO experiences (`+cols+`, slug, host_id, host_role, commission_pct) VALUES (`+vals+`, $25, $26, $27, $28) RETURNING id::text`,
				append(args, e.Slug, e.HostID, e.HostRole, e.CommissionPct)...).Scan(&id)
			if err != nil {
				return err
			}
		} else {
			tag, err := tx.Exec(ctx, `UPDATE experiences SET (`+cols+`) = (`+vals+`), status = 'DRAFT', updated_at = now()
				WHERE id = $25 AND status IN ('DRAFT', 'PAUSED')`, append(args, e.ID)...)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return ErrState
			}
			id = e.ID
			if _, err := tx.Exec(ctx, `DELETE FROM experience_itineraries WHERE experience_id = $1`, id); err != nil {
				return err
			}
		}
		for i, s := range e.Itinerary {
			if _, err := tx.Exec(ctx, `INSERT INTO experience_itineraries (experience_id, step_order, time_label, title, description, stay_minutes) VALUES ($1, $2, $3, $4, $5, $6)`,
				id, i+1, s.TimeLabel, s.Title, s.Description, s.StayMinutes); err != nil {
				return err
			}
		}
		return nil
	})
	return id, err
}

// SetExperienceStatus memindahkan status hanya dari status yang diizinkan, dan mengembalikan host serta judulnya.
func (r *Bookings) SetExperienceStatus(ctx context.Context, id string, from []string, to, note, adminID string) (host, title string, err error) {
	err = r.pool.QueryRow(ctx, `UPDATE experiences SET status = $3, review_note = $4, reviewed_by = COALESCE(NULLIF($5, '')::uuid, reviewed_by), updated_at = now()
		WHERE id = $1 AND status = ANY($2) RETURNING host_id::text, title`, id, from, to, note, adminID).Scan(&host, &title)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrState
	}
	return host, title, err
}

// AddSlots melewati jam yang sudah ada dan mengembalikan jumlah yang benar-benar dibuat.
func (r *Bookings) AddSlots(ctx context.Context, experienceID, mode, start, end string, capacity int, dates []string) (int, error) {
	tag, err := r.pool.Exec(ctx, `INSERT INTO experience_slots (experience_id, slot_date, start_time, end_time, booking_mode, capacity)
		SELECT $1, d::date, $2::time, $3::time, $4, $5 FROM unnest($6::text[]) d ON CONFLICT DO NOTHING`, experienceID, start, end, mode, capacity, dates)
	return int(tag.RowsAffected()), err
}

const slotColumns = `s.id::text, to_char(s.slot_date, 'YYYY-MM-DD'), to_char(s.start_time, 'HH24:MI'), to_char(s.end_time, 'HH24:MI'),
	s.booking_mode, s.capacity, s.booked_count, s.status`

// Slots: month "YYYY-MM" kosong berarti semua yang belum mulai. open: hanya yang masih bisa dibooking.
func (r *Bookings) Slots(ctx context.Context, experienceID, month string, open bool) ([]models.ExperienceSlot, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+slotColumns+` FROM experience_slots s JOIN experiences e ON e.id = s.experience_id
		WHERE s.experience_id = $1 AND (`+slotStarts+` > now() OR NOT $3 AND $2 = '' AND `+slotEnds+` > now() - interval '3 days') AND ($2 = '' OR to_char(s.slot_date, 'YYYY-MM') = $2)
		AND (NOT $3 OR s.status = 'AVAILABLE') ORDER BY s.slot_date, s.start_time LIMIT 400`, experienceID, month, open)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.ExperienceSlot])
}

const experienceSale = `SELECT s.id::text, e.id::text, e.title, s.booking_mode, e.host_id::text, e.host_role, e.currency,
	COALESCE(CASE WHEN s.booking_mode = 'OPEN' THEN e.open_price_per_person ELSE e.private_price_per_group END, 0), e.commission_pct,
	s.capacity, s.booked_count, e.status = 'PUBLISHED' AND s.status = 'AVAILABLE' AND ` + slotStarts + ` > now()
	FROM experience_slots s JOIN experiences e ON e.id = s.experience_id WHERE s.id = $1`

func scanSale(row pgx.Row) (s models.ExperienceSale, err error) {
	err = row.Scan(&s.SlotID, &s.ExperienceID, &s.Title, &s.Mode, &s.HostID, &s.HostRole, &s.Currency, &s.Unit, &s.CommissionPct, &s.Capacity, &s.Booked, &s.Open)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return s, err
}

func (r *Bookings) ExperienceSale(ctx context.Context, slotID string) (models.ExperienceSale, error) {
	return scanSale(r.pool.QueryRow(ctx, experienceSale, slotID))
}

// AddExperienceBooking mengambil kursi dan membuat pesanan dalam satu transaksi dengan baris slot terkunci, jadi dua
// pembeli tidak bisa mengambil kursi yang sama. price menghitung harga dari data slot yang sudah terkunci.
func (r *Bookings) AddExperienceBooking(ctx context.Context, slotID, userID string, guests int, method, key string,
	price func(models.ExperienceSale) (models.ExperiencePrice, error)) (out models.ExperienceBooking, err error) {
	var id string
	var repeated bool
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		// Kunci per user, supaya batas pesanan belum dibayar dan idempotency tidak bisa dilewati permintaan bersamaan.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('experience:' || $1))`, userID); err != nil {
			return err
		}
		if key != "" {
			err := tx.QueryRow(ctx, `SELECT id::text FROM experience_bookings WHERE user_id = $1 AND idempotency_key = $2`, userID, key).Scan(&id)
			if err == nil {
				repeated = true
				return nil
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
		}
		sale, err := scanSale(tx.QueryRow(ctx, experienceSale+` FOR UPDATE OF s`, slotID))
		if err != nil {
			return err
		}
		taken := guests
		if sale.Mode == models.ModePrivate {
			if sale.Booked > 0 || guests > sale.Capacity {
				return ErrSlotFull
			}
			taken = sale.Capacity
		}
		if !sale.Open || sale.Unit <= 0 || sale.Booked+taken > sale.Capacity {
			return ErrSlotFull
		}
		var holds int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM experience_bookings WHERE user_id = $1 AND status = 'PENDING_PAYMENT'`, userID).Scan(&holds); err != nil {
			return err
		}
		if holds >= maxPendingHolds {
			return ErrPendingHold
		}
		p, err := price(sale)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE experience_slots SET booked_count = booked_count + $2,
			status = CASE WHEN booked_count + $2 >= capacity THEN 'FULL' ELSE status END WHERE id = $1`, slotID, taken); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `INSERT INTO experience_bookings (slot_id, user_id, guests_count, booking_mode, base_amount, addons_amount, platform_fee,
			tax_amount, owner_net_amount, total_amount, currency, payment_method, idempotency_key)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, NULLIF($13, '')) RETURNING id::text`,
			slotID, userID, guests, sale.Mode, p.Base, p.Addons, p.Fee, p.Tax, p.OwnerNet, p.Total, p.Currency, method, key).Scan(&id)
	})
	if err != nil {
		return out, err
	}
	if out, err = r.ExperienceBooking(ctx, id); err == nil && repeated {
		err = ErrRepeated
	}
	return out, err
}

const experienceBookings = `SELECT b.id::text, b.user_id::text, e.slug, e.title, e.city, e.meeting_point_text, to_char(s.slot_date, 'YYYY-MM-DD'),
	to_char(s.start_time, 'HH24:MI'), to_char(s.end_time, 'HH24:MI'), b.booking_mode, b.guests_count, b.base_amount, b.addons_amount, b.platform_fee,
	b.tax_amount, b.owner_net_amount, b.total_amount, b.currency, b.payment_method, b.payment_url, b.status,
	b.status = 'CANCELLED' AND b.paid_at IS NOT NULL
	FROM experience_bookings b JOIN experience_slots s ON s.id = b.slot_id JOIN experiences e ON e.id = s.experience_id `

func (r *Bookings) experienceBookingRows(ctx context.Context, where string, args ...any) ([]models.ExperienceBooking, error) {
	rows, err := r.pool.Query(ctx, experienceBookings+where, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.ExperienceBooking])
}

func (r *Bookings) ExperienceBooking(ctx context.Context, id string) (models.ExperienceBooking, error) {
	list, err := r.experienceBookingRows(ctx, `WHERE b.id::text = $1`, id)
	if err == nil && len(list) == 0 {
		err = ErrNotFound
	}
	if err != nil {
		return models.ExperienceBooking{}, err
	}
	return list[0], nil
}

// MyExperiences: pesanan yang masih berarti bagi pembelinya, terbaru dulu.
func (r *Bookings) MyExperiences(ctx context.Context, userID string) ([]models.ExperienceBooking, error) {
	return r.experienceBookingRows(ctx, `WHERE b.user_id = $1 AND (b.status <> 'CANCELLED' OR b.paid_at IS NOT NULL) ORDER BY b.created_at DESC LIMIT 100`, userID)
}

func (r *Bookings) SetExperiencePayment(ctx context.Context, id, ref, url string) error {
	_, err := r.pool.Exec(ctx, `UPDATE experience_bookings SET payment_ref_id = $2, payment_url = $3 WHERE id = $1`, id, ref, url)
	return err
}

// releaseSeats membatalkan pesanan yang belum dibayar dan mengembalikan kursinya. where disambung ke syarat status.
func releaseSeats(where string) string {
	return `WITH gone AS (UPDATE experience_bookings SET status = 'CANCELLED', cancelled_at = now(), updated_at = now(), idempotency_key = NULL
			WHERE status = 'PENDING_PAYMENT' AND ` + where + ` RETURNING slot_id, guests_count, booking_mode)
		UPDATE experience_slots s SET booked_count = greatest(s.booked_count - g.seats, 0), status = CASE WHEN s.status = 'FULL' THEN 'AVAILABLE' ELSE s.status END
		FROM (SELECT slot_id, sum(CASE WHEN booking_mode = 'PRIVATE' THEN 100 ELSE guests_count END)::int AS seats FROM gone GROUP BY slot_id) g WHERE s.id = g.slot_id`
}

func (r *Bookings) CancelExperienceBooking(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, releaseSeats(`id = $1`), id)
	return err
}

// SweepExperiences melepas pesanan yang tidak dibayar dalam masa tahan dan menandai sesi yang sudah lewat sebagai selesai.
func (r *Bookings) SweepExperiences(ctx context.Context) error {
	if _, err := r.pool.Exec(ctx, releaseSeats(`created_at < $1`), time.Now().Add(-r.hold)); err != nil {
		return err
	}
	_, err := r.pool.Exec(ctx, `UPDATE experience_bookings b SET status = 'COMPLETED', updated_at = now() FROM experience_slots s, experiences e
		WHERE s.id = b.slot_id AND e.id = s.experience_id AND b.status = 'PAID' AND `+slotEnds+` <= now()`)
	return err
}

// ApplyExperiencePayment mencatat hasil pembayaran. Uang yang masuk sesudah kursinya dilepas menjadi refund.
func (r *Bookings) ApplyExperiencePayment(ctx context.Context, id, ref string, amount int64, currency string, paid bool) (b models.ExperienceBooking, changed bool, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var status, wantRef, wantCurrency string
		var total int64
		var paidBefore bool
		err := tx.QueryRow(ctx, `SELECT status, COALESCE(payment_ref_id, ''), currency, total_amount, paid_at IS NOT NULL FROM experience_bookings
			WHERE id::text = $1 FOR UPDATE`, id).Scan(&status, &wantRef, &wantCurrency, &total, &paidBefore)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if wantRef != ref || total != amount || wantCurrency != currency {
			return ErrState
		}
		switch {
		case status == models.ExperienceAwaiting && paid:
			changed = true
			_, err = tx.Exec(ctx, `UPDATE experience_bookings SET status = 'PAID', paid_at = now(), updated_at = now() WHERE id = $1`, id)
		case status == models.ExperienceAwaiting:
			changed = true
			_, err = tx.Exec(ctx, releaseSeats(`id = $1`), id)
		case status == models.ExperienceCancelled && paid && !paidBefore:
			changed = true
			_, err = tx.Exec(ctx, `UPDATE experience_bookings SET paid_at = now(), updated_at = now() WHERE id = $1`, id)
		}
		return err
	})
	if err != nil {
		return b, false, err
	}
	b, err = r.ExperienceBooking(ctx, id)
	return b, changed, err
}

// CancelSlot membatalkan jadwal yang belum mulai. hostID kosong berarti admin. Pesanan lunas ditandai menunggu refund.
func (r *Bookings) CancelSlot(ctx context.Context, slotID, hostID string) (title, date string, buyers []string, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT e.title, to_char(s.slot_date, 'YYYY-MM-DD') FROM experience_slots s JOIN experiences e ON e.id = s.experience_id
			WHERE s.id = $1 AND ($2 = '' OR e.host_id::text = $2) AND s.status <> 'CANCELLED' AND (`+slotStarts+` > now() OR $2 = '' AND `+slotEnds+` > now() - interval '3 days') FOR UPDATE OF s`, slotID, hostID).Scan(&title, &date)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrState
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE experience_slots SET status = 'CANCELLED', booked_count = 0 WHERE id = $1`, slotID); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `UPDATE experience_bookings SET status = 'CANCELLED', cancelled_at = now(), updated_at = now(), idempotency_key = NULL
			WHERE slot_id = $1 AND status IN ('PENDING_PAYMENT', 'PAID', 'COMPLETED') RETURNING user_id::text`, slotID)
		if err != nil {
			return err
		}
		buyers, err = pgx.CollectRows(rows, pgx.RowTo[string])
		return err
	})
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "22P02" {
		err = ErrNotFound
	}
	return title, date, buyers, err
}

func (r *Bookings) UncreditedExperiences(ctx context.Context) ([]models.ExperienceBooking, error) {
	return r.experienceBookingRows(ctx, `WHERE b.status = 'CANCELLED' AND b.paid_at IS NOT NULL AND b.refund_credited_at IS NULL LIMIT 100`)
}

func (r *Bookings) MarkExperienceCredited(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `UPDATE experience_bookings SET refund_credited_at = now() WHERE id = $1`, id)
	return err
}

package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"lockinspace/booking-service/internal/models"
)

var (
	ErrSoldOut     = errors.New("tiket habis atau sedang tidak dijual")
	ErrTicketLimit = errors.New("melewati batas tiket per akun")
	ErrSessionRequired = errors.New("sesi belum dipilih")
	ErrTicketVoid  = errors.New("tiket tidak berlaku")
	ErrTicketDay   = errors.New("tiket tidak berlaku hari ini")
)

// onSale dipakai di daftar dan saat membeli, supaya keduanya sepakat.
const onSale = `NOT e.sales_paused AND now() >= COALESCE(e.sales_start, '-infinity') AND now() < COALESCE(e.sales_end, e.end_time) AND e.end_time > now()
			AND (t.day IS NULL OR t.day >= (now() AT TIME ZONE e.timezone)::date)`

// sessionOpen: sesinya belum selesai menurut jam setempat acara.
const sessionOpen = `(s.day + s.end_time) AT TIME ZONE e.timezone > now()`

// addTickets mengisi jenis tiket dan sesi pada daftar event.
func (r *Bookings) addTickets(ctx context.Context, list []models.Event) error {
	at := map[string]int{}
	ids := make([]string, len(list))
	for i, e := range list {
		at[e.ID], ids[i], list[i].Tickets = i, e.ID, []models.TicketType{}
	}
	rows, err := r.pool.Query(ctx, `SELECT t.event_id::text, t.id::text, t.name, t.price, t.quota, t.sold, COALESCE(to_char(t.day, 'YYYY-MM-DD'), ''), `+onSale+`
		FROM ticket_types t JOIN events e ON e.id = t.event_id WHERE t.event_id = ANY($1::uuid[]) ORDER BY t.position`, ids)
	if err != nil {
		return err
	}
	var event string
	var t models.TicketType
	_, err = pgx.ForEachRow(rows, []any{&event, &t.ID, &t.Name, &t.Price, &t.Quota, &t.Sold, &t.Day, &t.Open}, func() error {
		list[at[event]].Tickets = append(list[at[event]].Tickets, t)
		return nil
	})
	if err != nil {
		return err
	}
	for i := range list {
		list[i].Sessions = []models.EventSession{}
	}
	rows, err = r.pool.Query(ctx, `SELECT s.event_id::text, s.id::text, s.name, to_char(s.day, 'YYYY-MM-DD'), to_char(s.start_time, 'HH24:MI'),
			to_char(s.end_time, 'HH24:MI'), s.capacity, s.sold, `+sessionOpen+`
		FROM event_sessions s JOIN events e ON e.id = s.event_id WHERE s.event_id = ANY($1::uuid[]) ORDER BY s.position`, ids)
	if err != nil {
		return err
	}
	var s models.EventSession
	_, err = pgx.ForEachRow(rows, []any{&event, &s.ID, &s.Name, &s.Day, &s.Start, &s.End, &s.Capacity, &s.Sold, &s.Open}, func() error {
		list[at[event]].Sessions = append(list[at[event]].Sessions, s)
		return nil
	})
	return err
}

// TicketSale hanya menemukan tiket dari event yang tayang. Open: di dalam periode penjualan dan tanggal tiketnya belum lewat.
func (r *Bookings) TicketSale(ctx context.Context, typeID string) (s models.TicketSale, err error) {
	err = r.pool.QueryRow(ctx, `SELECT t.id::text, t.name, t.price, t.quota, t.sold, e.id::text, e.title, e.organizer_role, e.currency, e.commission_pct, `+onSale+`
		FROM ticket_types t JOIN events e ON e.id = t.event_id WHERE t.id = $1 AND e.status = 'PUBLISHED'`, typeID).
		Scan(&s.ID, &s.Name, &s.Price, &s.Quota, &s.Sold, &s.EventID, &s.EventTitle, &s.OrganizerRole, &s.Currency, &s.CommissionPct, &s.Open)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return s, err
}

// AddTicketOrder mengambil kuota dan membuat pesanan dalam satu transaksi. Permintaan berulang dengan key yang sama
// mengembalikan pesanan lamanya bersama ErrRepeated.
func (r *Bookings) AddTicketOrder(ctx context.Context, o models.TicketOrder, key string) (out models.TicketOrder, err error) {
	var repeated bool
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		// Dua pembelian bersamaan dari satu akun tidak boleh sama-sama lolos batasnya.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('ticket:' || $1 || ':' || $2))`, o.EventID, o.BuyerID); err != nil {
			return err
		}
		// Event yang dibatalkan admin tidak boleh menerima pesanan baru yang berpapasan dengan pembatalannya.
		var published bool
		if err := tx.QueryRow(ctx, `SELECT status = 'PUBLISHED' FROM events WHERE id = $1 FOR SHARE`, o.EventID).Scan(&published); err != nil {
			return err
		}
		if !published {
			return ErrSoldOut
		}
		if key != "" {
			err := tx.QueryRow(ctx, `SELECT id::text FROM ticket_orders WHERE buyer_id = $1 AND idempotency_key = $2`, o.BuyerID, key).Scan(&o.ID)
			if err == nil {
				repeated = true
				return nil
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
		}
		var held int
		if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(quantity), 0) FROM ticket_orders WHERE event_id = $1 AND buyer_id = $2 AND status IN ('PENDING', 'PAID')`,
			o.EventID, o.BuyerID).Scan(&held); err != nil {
			return err
		}
		if held+o.Quantity > models.TicketLimit {
			return ErrTicketLimit
		}
		tag, err := tx.Exec(ctx, `UPDATE ticket_types SET sold = sold + $2 WHERE id = $1 AND sold + $2 <= quota`, o.TypeID, o.Quantity)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrSoldOut
		}
		var hasSessions bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM event_sessions WHERE event_id = $1)`, o.EventID).Scan(&hasSessions); err != nil {
			return err
		}
		switch {
		case hasSessions && o.SessionID == "":
			return ErrSessionRequired
		case !hasSessions && o.SessionID != "":
			return ErrNotFound
		case hasSessions:
			// Kursi diambil di baris sesi, jadi dua pembeli tidak bisa sama-sama mendapat kursi terakhir.
			tag, err := tx.Exec(ctx, `UPDATE event_sessions s SET sold = s.sold + $4 FROM events e, ticket_types t
				WHERE s.id = $1 AND s.event_id = $2 AND e.id = s.event_id AND t.id = $3 AND (t.day IS NULL OR t.day = s.day)
				  AND s.sold + $4 <= s.capacity AND `+sessionOpen, o.SessionID, o.EventID, o.TypeID, o.Quantity)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return ErrSoldOut
			}
		}
		return tx.QueryRow(ctx, `INSERT INTO ticket_orders (event_id, type_id, buyer_id, quantity, total, commission, organizer_net, currency, payment_method, idempotency_key, session_id)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NULLIF($10, ''), NULLIF($11, '')::uuid) RETURNING id::text`,
			o.EventID, o.TypeID, o.BuyerID, o.Quantity, o.Total, o.Commission, o.Net, o.Currency, o.Method, key, o.SessionID).Scan(&o.ID)
	})
	if err != nil {
		return o, err
	}
	if out, err = r.TicketOrder(ctx, o.ID); err == nil && repeated {
		err = ErrRepeated
	}
	return out, err
}

const ticketOrders = `SELECT o.id::text, o.event_id::text, o.type_id::text, o.buyer_id::text, o.quantity, o.total, o.commission, o.organizer_net,
	o.currency, o.payment_method, COALESCE(o.payment_ref_id, ''), o.payment_url, o.status, e.title, t.name, e.slug, e.venue, e.city,
	e.timezone, e.start_time, e.end_time, ARRAY(SELECT code FROM tickets k WHERE k.order_id = o.id ORDER BY code), COALESCE(to_char(COALESCE(s.day, t.day), 'YYYY-MM-DD'), ''),
	COALESCE(s.id::text, ''), COALESCE(s.name, ''), COALESCE(to_char(s.start_time, 'HH24:MI'), ''), COALESCE(to_char(s.end_time, 'HH24:MI'), '')
	FROM ticket_orders o JOIN events e ON e.id = o.event_id JOIN ticket_types t ON t.id = o.type_id LEFT JOIN event_sessions s ON s.id = o.session_id `

func (r *Bookings) ticketRows(ctx context.Context, where string, args ...any) ([]models.TicketOrder, error) {
	rows, err := r.pool.Query(ctx, ticketOrders+where, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.TicketOrder])
}

func (r *Bookings) TicketOrder(ctx context.Context, id string) (models.TicketOrder, error) {
	list, err := r.ticketRows(ctx, `WHERE o.id::text = $1`, id)
	if err == nil && len(list) == 0 {
		err = ErrNotFound
	}
	if err != nil {
		return models.TicketOrder{}, err
	}
	return list[0], nil
}

// MyTickets: pesanan yang masih berarti bagi pembelinya, jadwal terdekat dulu.
func (r *Bookings) MyTickets(ctx context.Context, buyerID string) ([]models.TicketOrder, error) {
	return r.ticketRows(ctx, `WHERE o.buyer_id = $1 AND o.status <> 'CANCELLED' AND NOT (o.status = 'PENDING' AND e.status = 'CANCELLED') ORDER BY (e.end_time < now()), e.start_time, o.created_at LIMIT 100`, buyerID)
}

func (r *Bookings) SetTicketPayment(ctx context.Context, id, ref, url string) error {
	_, err := r.pool.Exec(ctx, `UPDATE ticket_orders SET payment_ref_id = $2, payment_url = $3 WHERE id = $1`, id, ref, url)
	return err
}

// releaseTickets membatalkan pesanan yang menunggu dan mengembalikan kuotanya. where disambung ke syarat status.
func releaseTickets(where string) string {
	return `WITH gone AS (UPDATE ticket_orders SET status = 'CANCELLED', idempotency_key = NULL WHERE status = 'PENDING' AND ` + where + `
		RETURNING type_id, session_id, quantity),
		seats AS (UPDATE event_sessions s SET sold = s.sold - g.q
			FROM (SELECT session_id, sum(quantity) AS q FROM gone WHERE session_id IS NOT NULL GROUP BY session_id) g WHERE s.id = g.session_id)
		UPDATE ticket_types t SET sold = t.sold - g.q FROM (SELECT type_id, sum(quantity) AS q FROM gone GROUP BY type_id) g WHERE t.id = g.type_id`
}

func (r *Bookings) CancelTicketOrder(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, releaseTickets(`id = $1`), id)
	return err
}

// ExpireTicketOrders melepas kuota pesanan yang tidak dibayar dalam masa tahan.
func (r *Bookings) ExpireTicketOrders(ctx context.Context) error {
	_, err := r.pool.Exec(ctx, releaseTickets(`created_at < $1`), time.Now().Add(-r.hold))
	return err
}

// issue menandai lunas dan menerbitkan QR.
func issue(ctx context.Context, tx pgx.Tx, id string) error {
	if _, err := tx.Exec(ctx, `UPDATE ticket_orders SET status = 'PAID', paid_at = now() WHERE id = $1`, id); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `INSERT INTO tickets (order_id) SELECT id FROM ticket_orders, generate_series(1, quantity) WHERE id = $1`, id)
	return err
}

// IssueFreeTickets untuk RSVP gratis, yang tidak lewat pembayaran.
func (r *Bookings) IssueFreeTickets(ctx context.Context, id string) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error { return issue(ctx, tx, id) })
}

// ApplyTicketPayment mencatat hasil pembayaran. Uang yang masuk sesudah kuotanya dilepas menjadi refund.
func (r *Bookings) ApplyTicketPayment(ctx context.Context, id, ref string, amount int64, currency string, paid bool) (o models.TicketOrder, changed bool, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var status, wantRef, wantCurrency string
		var total int64
		var open bool
		err := tx.QueryRow(ctx, `SELECT o.status, COALESCE(o.payment_ref_id, ''), o.currency, o.total, e.status = 'PUBLISHED' FROM ticket_orders o
			JOIN events e ON e.id = o.event_id WHERE o.id::text = $1 FOR UPDATE OF o`, id).Scan(&status, &wantRef, &wantCurrency, &total, &open)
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
		case status == models.TicketPending && paid && open:
			changed = true
			return issue(ctx, tx, id)
		case status == models.TicketPending && !paid:
			changed = true
			_, err = tx.Exec(ctx, releaseTickets(`id = $1`), id)
		case (status == models.TicketCancelled || status == models.TicketPending) && paid:
			changed = true
			_, err = tx.Exec(ctx, `UPDATE ticket_orders SET status = 'REFUNDED', paid_at = now() WHERE id = $1`, id)
		}
		return err
	})
	if err != nil {
		return o, false, err
	}
	o, err = r.TicketOrder(ctx, id)
	return o, changed, err
}

func (r *Bookings) UncreditedTickets(ctx context.Context) ([]models.TicketOrder, error) {
	return r.ticketRows(ctx, `WHERE o.status = 'REFUNDED' AND o.refund_credited_at IS NULL LIMIT 100`)
}

func (r *Bookings) MarkTicketCredited(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `UPDATE ticket_orders SET refund_credited_at = now() WHERE id = $1`, id)
	return err
}

// ticketEarnings: bagian penyelenggara (space owner) dari tiket yang sudah lunas di event yang tidak dibatalkan.
// matured: acaranya sudah selesai 3 hari, jadi boleh ditarik.
const (
	ticketSales = ` FROM ticket_orders o JOIN events e ON e.id = o.event_id
		WHERE e.organizer_id = $1::uuid AND e.organizer_role = 'spaceowner' AND e.status = 'PUBLISHED' AND o.status = 'PAID' `
	matured = `e.end_time + interval '3 days' <= now()`
)

// ScanTicket mencatat masuknya satu tiket. organizerID kosong berarti petugasnya admin, untuk event buatan admin.
func (r *Bookings) ScanTicket(ctx context.Context, code, organizerID, actorID string) (out models.ScanResult, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var owner, role, event, order, day string
		var start, end time.Time
		// Tiket bersesi hanya berlaku pada hari sesinya, dan nama sesinya tampil ke petugas pintu.
		err := tx.QueryRow(ctx, `SELECT e.organizer_id::text, e.organizer_role, e.status, o.status, e.title,
				t.name || COALESCE(' · ' || s.name || ' ' || to_char(s.start_time, 'HH24:MI') || '–' || to_char(s.end_time, 'HH24:MI'), ''),
				e.timezone, e.start_time, e.end_time, COALESCE(to_char(COALESCE(s.day, t.day), 'YYYY-MM-DD'), '')
			FROM tickets k JOIN ticket_orders o ON o.id = k.order_id JOIN ticket_types t ON t.id = o.type_id JOIN events e ON e.id = o.event_id
			LEFT JOIN event_sessions s ON s.id = o.session_id
			WHERE k.code = $1`, code).Scan(&owner, &role, &event, &order, &out.EventTitle, &out.TypeName, &out.Timezone, &start, &end, &day)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		// Tiket milik penyelenggara lain dijawab sama dengan tiket yang tidak ada.
		if (organizerID == "") == (role == models.RoleSpaceowner) || (organizerID != "" && organizerID != owner) {
			return ErrNotFound
		}
		if event != models.EventPublished || order != models.TicketPaid {
			return ErrTicketVoid
		}
		today, ok := models.TicketDay(time.Now(), start, end, out.Timezone, day)
		if !ok {
			return ErrTicketDay
		}
		tag, err := tx.Exec(ctx, `INSERT INTO ticket_checkins (code, day, scanned_by) VALUES ($1, $2, NULLIF($3, '')::uuid) ON CONFLICT DO NOTHING`, code, today, actorID)
		if err != nil {
			return err
		}
		out.Already = tag.RowsAffected() == 0
		return tx.QueryRow(ctx, `SELECT at FROM ticket_checkins WHERE code = $1 AND day = $2`, code, today).Scan(&out.ScannedAt)
	})
	return out, err
}

// CancelEvent membatalkan event yang gagal diselenggarakan dan menandai semua tiket lunas untuk di-refund. Hanya sebelum
// uangnya cair ke penyelenggara. buyers berisi pembeli yang perlu diberi tahu.
func (r *Bookings) CancelEvent(ctx context.Context, id, adminID, reason string) (e models.Event, buyers []string, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT organizer_id::text, title FROM events e WHERE id = $1 AND status = 'PUBLISHED' AND NOT (`+matured+`) FOR UPDATE`, id).
			Scan(&e.OrganizerID, &e.Title)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrState
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE events SET status = 'CANCELLED', pinned = false, reject_note = $2, reviewed_by = $3 WHERE id = $1`, id, reason, adminID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM room_blackouts WHERE source = 'event' AND external_uid = $1`, id); err != nil {
			return err
		}
		// Tiket gratis tidak punya uang yang dikembalikan, jadi langsung dianggap sudah.
		rows, err := tx.Query(ctx, `UPDATE ticket_orders SET status = 'REFUNDED', refund_credited_at = CASE WHEN total = 0 THEN now() END
			WHERE event_id = $1 AND status = 'PAID' RETURNING buyer_id::text`, id)
		if err != nil {
			return err
		}
		buyers, err = pgx.CollectRows(rows, pgx.RowTo[string])
		return err
	})
	return e, buyers, err
}

// TicketRevenue memakai bulan setempat di kota acara, sama dengan laporan booking.
func (r *Bookings) TicketRevenue(ctx context.Context, month time.Time) ([]models.TicketRevenue, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT e.title, o.currency, sum(o.quantity)::bigint, sum(o.total)::bigint, sum(o.commission)::bigint, sum(o.organizer_net)::bigint
		FROM ticket_orders o JOIN events e ON e.id = o.event_id
		WHERE o.status = 'PAID' AND o.total > 0 AND to_char(o.paid_at AT TIME ZONE e.timezone, 'YYYY-MM') = $1
		GROUP BY e.id, o.currency ORDER BY o.currency, e.title`, month.Format("2006-01"))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.TicketRevenue])
}

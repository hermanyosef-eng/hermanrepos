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
)

// onSale dipakai di daftar dan saat membeli, supaya keduanya sepakat.
const onSale = `now() >= COALESCE(e.sales_start, '-infinity') AND now() < COALESCE(e.sales_end, e.end_time) AND e.end_time > now()
			AND (t.day IS NULL OR t.day >= (now() AT TIME ZONE e.timezone)::date)`

// addTickets mengisi jenis tiket pada daftar event.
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
		return tx.QueryRow(ctx, `INSERT INTO ticket_orders (event_id, type_id, buyer_id, quantity, total, commission, organizer_net, currency, payment_method, idempotency_key)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NULLIF($10, '')) RETURNING id::text`,
			o.EventID, o.TypeID, o.BuyerID, o.Quantity, o.Total, o.Commission, o.Net, o.Currency, o.Method, key).Scan(&o.ID)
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
	e.timezone, e.start_time, e.end_time, ARRAY(SELECT code FROM tickets k WHERE k.order_id = o.id ORDER BY code), COALESCE(to_char(t.day, 'YYYY-MM-DD'), '')
	FROM ticket_orders o JOIN events e ON e.id = o.event_id JOIN ticket_types t ON t.id = o.type_id `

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
	return r.ticketRows(ctx, `WHERE o.buyer_id = $1 AND o.status <> 'CANCELLED' ORDER BY (e.end_time < now()), e.start_time, o.created_at LIMIT 100`, buyerID)
}

func (r *Bookings) SetTicketPayment(ctx context.Context, id, ref, url string) error {
	_, err := r.pool.Exec(ctx, `UPDATE ticket_orders SET payment_ref_id = $2, payment_url = $3 WHERE id = $1`, id, ref, url)
	return err
}

// releaseTickets membatalkan pesanan yang menunggu dan mengembalikan kuotanya. where disambung ke syarat status.
func releaseTickets(where string) string {
	return `WITH gone AS (UPDATE ticket_orders SET status = 'CANCELLED', idempotency_key = NULL WHERE status = 'PENDING' AND ` + where + `
		RETURNING type_id, quantity)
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
		err := tx.QueryRow(ctx, `SELECT status, COALESCE(payment_ref_id, ''), currency, total FROM ticket_orders WHERE id::text = $1 FOR UPDATE`, id).
			Scan(&status, &wantRef, &wantCurrency, &total)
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
		case status == models.TicketPending && paid:
			changed = true
			return issue(ctx, tx, id)
		case status == models.TicketPending:
			changed = true
			_, err = tx.Exec(ctx, releaseTickets(`id = $1`), id)
		case status == models.TicketCancelled && paid:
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

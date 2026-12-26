// Package repository berisi akses data tabel bookings.
package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"lockinspace/booking-service/internal/models"
)

var (
	ErrNotFound = errors.New("booking tidak ditemukan")
	ErrOverlap  = errors.New("jadwal bentrok")
	ErrState    = errors.New("status booking tidak bisa diubah")
)

type Bookings struct {
	pool *pgxpool.Pool
	hold time.Duration
}

func NewBookings(pool *pgxpool.Pool, hold time.Duration) *Bookings { return &Bookings{pool, hold} }

// roomID: booking dari sebelum ada room memakai room default, yang ID-nya sama dengan ID space.
const roomID = `COALESCE(room_id, space_id)`

const columns = `id::text, space_id::text, ` + roomID + `::text, space_title, renter_id::text, start_time, end_time,
	duration_hours, total_price, currency, timezone, status, payment_ref_id, created_at`

func scan(row pgx.Row) (models.Booking, error) {
	var b models.Booking
	err := row.Scan(&b.ID, &b.SpaceID, &b.RoomID, &b.SpaceTitle, &b.RenterID, &b.StartTime, &b.EndTime,
		&b.DurationHours, &b.TotalPrice, &b.Currency, &b.Timezone, &b.Status, &b.PaymentRefID, &b.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return b, ErrNotFound
	}
	return b, err
}

// Create berjalan dalam satu transaksi: antre per room, lepas hold yang kedaluwarsa, lalu kunci slot baru.
// Bentrok jadwal ditolak oleh constraint bookings_no_overlap (SQLSTATE 23P01). Jeda buffer dicek di sini karena
// aturannya berbeda di tiap room; antrean per room membuatnya tetap aman dari request bersamaan.
func (r *Bookings) Create(ctx context.Context, b models.Booking, buffer time.Duration) (out models.Booking, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		// Tanpa antrean ini, dua insert bersamaan bisa saling menunggu di constraint (deadlock).
		// Lock lepas sendiri saat transaksi selesai, dan room lain tidak ikut menunggu.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1::uuid::text, 0))`, b.RoomID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`UPDATE bookings SET status = 'CANCELLED'
			 WHERE `+roomID+` = $1 AND status = 'PENDING_PAYMENT' AND created_at < $2`,
			b.RoomID, time.Now().Add(-r.hold)); err != nil {
			return err
		}
		if buffer > 0 {
			var near bool
			if err := tx.QueryRow(ctx,
				`SELECT EXISTS (SELECT 1 FROM bookings WHERE `+roomID+` = $1 AND status IN ('PENDING_PAYMENT', 'CONFIRMED')
				   AND start_time < $3 AND end_time > $2)`, b.RoomID, b.StartTime.Add(-buffer), b.EndTime.Add(buffer)).Scan(&near); err != nil {
				return err
			}
			if near {
				return ErrOverlap
			}
		}
		out, err = scan(tx.QueryRow(ctx,
			`INSERT INTO bookings (space_id, room_id, space_title, renter_id, start_time, end_time, duration_hours, total_price, currency, timezone)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING `+columns,
			b.SpaceID, b.RoomID, b.SpaceTitle, b.RenterID, b.StartTime, b.EndTime, b.DurationHours, b.TotalPrice, b.Currency, b.Timezone))
		return err
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23P01" {
		return out, ErrOverlap
	}
	return out, err
}

// locked menjalankan fn setelah ikut antrean room milik booking, sama seperti Create. Setiap UPDATE pada booking
// yang masih menempati slot wajib lewat sini: PostgreSQL memeriksa ulang bookings_no_overlap untuk baris barunya,
// dan tanpa antrean pemeriksaan itu bisa deadlock dengan INSERT yang merebut slot yang sama.
func (r *Bookings) locked(ctx context.Context, bookingID string, fn func(tx pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended((`+roomID+`)::text, 0)) FROM bookings WHERE id = $1`,
			bookingID); err != nil {
			return err
		}
		return fn(tx)
	})
}

func (r *Bookings) SetPaymentRef(ctx context.Context, id, ref string) error {
	return r.locked(ctx, id, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE bookings SET payment_ref_id = $2 WHERE id = $1`, id, ref)
		return err
	})
}

func (r *Bookings) Cancel(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `UPDATE bookings SET status = 'CANCELLED' WHERE id = $1 AND status = 'PENDING_PAYMENT'`, id)
	return err
}

// ApplyPayment mengubah status dari hasil pembayaran. Idempotent: webhook yang sama boleh datang berulang,
// dan changed hanya true untuk panggilan yang benar-benar mengubah status.
func (r *Bookings) ApplyPayment(ctx context.Context, id, ref string, amount int64, currency, status string) (b models.Booking, changed bool, err error) {
	err = r.locked(ctx, id, func(tx pgx.Tx) error {
		b, err = scan(tx.QueryRow(ctx,
			`UPDATE bookings SET status = $4
			 WHERE id = $1 AND payment_ref_id = $2 AND total_price = $3 AND currency = $5 AND status = 'PENDING_PAYMENT'
			 RETURNING `+columns, id, ref, amount, status, currency))
		return err
	})
	if !errors.Is(err, ErrNotFound) {
		return b, err == nil, err
	}
	b, err = scan(r.pool.QueryRow(ctx,
		`SELECT `+columns+` FROM bookings WHERE id = $1 AND payment_ref_id = $2 AND total_price = $3 AND currency = $4`, id, ref, amount, currency))
	if err == nil && b.Status != status {
		err = ErrState
	}
	return b, false, err
}

func (r *Bookings) ByRenter(ctx context.Context, renterID string) ([]models.Booking, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+columns+` FROM bookings WHERE renter_id = $1 ORDER BY created_at DESC LIMIT 100`, renterID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.Booking, error) { return scan(row) })
}

// Busy mengembalikan slot terisi per room di rentang waktu. Hold yang kedaluwarsa dianggap kosong.
func (r *Bookings) Busy(ctx context.Context, roomIDs []string, from, to time.Time) (map[string][]models.Slot, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+roomID+`::text, start_time, end_time FROM bookings
		 WHERE `+roomID+` = ANY($1::uuid[]) AND tstzrange(start_time, end_time, '[)') && tstzrange($2, $3, '[)')
		   AND (status = 'CONFIRMED' OR (status = 'PENDING_PAYMENT' AND created_at >= $4))`,
		roomIDs, from, to, time.Now().Add(-r.hold))
	if err != nil {
		return nil, err
	}
	busy := map[string][]models.Slot{}
	var id string
	var s models.Slot
	_, err = pgx.ForEachRow(rows, []any{&id, &s.StartTime, &s.EndTime}, func() error {
		busy[id] = append(busy[id], s)
		return nil
	})
	return busy, err
}

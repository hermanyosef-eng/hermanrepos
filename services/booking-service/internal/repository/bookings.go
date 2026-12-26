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

// columns memakai alias b, juga di RETURNING.
const columns = `b.id::text, b.space_id::text, COALESCE(b.room_id, b.space_id)::text, b.space_title, b.renter_id::text, b.start_time, b.end_time,
	b.duration_hours, b.total_price, b.currency, b.timezone, b.status, b.payment_ref_id, b.created_at,
	COALESCE(b.owner_id::text, ''), b.invoice_number, b.paid_at, b.subtotal_amount, b.discount_amount, b.admin_fee_amount,
	(b.tax_rate * 100)::bigint, b.tax_amount, b.total_paid_amount, b.voucher_id::text, b.voucher_code, b.voucher_funded_by,
	(b.commission_rate * 100)::bigint, b.commission_amount, b.owner_net_amount`

func bookingDest(b *models.Booking) []any {
	return []any{&b.ID, &b.SpaceID, &b.RoomID, &b.SpaceTitle, &b.RenterID, &b.StartTime, &b.EndTime,
		&b.DurationHours, &b.TotalPrice, &b.Currency, &b.Timezone, &b.Status, &b.PaymentRefID, &b.CreatedAt,
		&b.OwnerID, &b.InvoiceNumber, &b.PaidAt, &b.SubtotalAmount, &b.DiscountAmount, &b.AdminFeeAmount,
		&b.TaxRate, &b.TaxAmount, &b.TotalPaidAmount, &b.VoucherID, &b.VoucherCode, &b.VoucherFundedBy,
		&b.CommissionRate, &b.CommissionAmount, &b.OwnerNetAmount}
}

func scan(row pgx.Row) (models.Booking, error) {
	var b models.Booking
	err := row.Scan(bookingDest(&b)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return b, ErrNotFound
	}
	return b, err
}

// Create berjalan dalam satu transaksi: antre per room, kunci voucher, lepas hold yang kedaluwarsa, hitung harga, lalu kunci slot baru.
// Bentrok jadwal ditolak oleh constraint bookings_no_overlap (SQLSTATE 23P01). Jeda buffer dicek di sini karena
// aturannya berbeda di tiap room; antrean per room membuatnya tetap aman dari request bersamaan.
func (r *Bookings) Create(ctx context.Context, b models.Booking, in models.PriceInput, buffer time.Duration) (out models.Booking, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		// Tanpa antrean ini, dua insert bersamaan bisa saling menunggu di constraint (deadlock).
		// Lock lepas sendiri saat transaksi selesai, dan room lain tidak ikut menunggu.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1::uuid::text, 0))`, b.RoomID); err != nil {
			return err
		}
		expired := time.Now().Add(-r.hold)
		// Voucher yang dipakai dan yang kuotanya akan dilepas dikunci sekaligus, urut ID, supaya dua transaksi tidak saling
		// menunggu. Selama terkunci, used_count tidak bisa berubah sampai booking ini tersimpan.
		if _, err := tx.Exec(ctx,
			`SELECT 1 FROM vouchers WHERE code = $1 OR id IN (
			   SELECT voucher_id FROM bookings WHERE `+roomID+` = $2 AND status = 'PENDING_PAYMENT' AND created_at < $3)
			 ORDER BY id FOR UPDATE`, in.VoucherCode, b.RoomID, expired); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`UPDATE bookings SET status = 'CANCELLED'
			 WHERE `+roomID+` = $1 AND status = 'PENDING_PAYMENT' AND created_at < $2`,
			b.RoomID, expired); err != nil {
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
		p, err := price(ctx, tx, in)
		if err != nil {
			return err
		}
		out, err = scan(tx.QueryRow(ctx,
			`INSERT INTO bookings AS b (space_id, room_id, space_title, renter_id, start_time, end_time, duration_hours, currency, timezone,
			   owner_id, voucher_id, voucher_code, voucher_funded_by, subtotal_amount, discount_amount, admin_fee_amount, tax_rate, tax_amount,
			   total_price, total_paid_amount, commission_rate, commission_amount, owner_net_amount)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17::bigint / 100.0, $18, $19, $19, $20::bigint / 100.0, $21, $22)
			 RETURNING `+columns,
			b.SpaceID, b.RoomID, b.SpaceTitle, b.RenterID, b.StartTime, b.EndTime, b.DurationHours, b.Currency, b.Timezone,
			in.OwnerID, p.VoucherID, p.VoucherCode, p.VoucherFundedBy, p.SubtotalAmount, p.DiscountAmount, p.AdminFeeAmount, int64(p.TaxRate), p.TaxAmount,
			p.TotalPaidAmount, int64(p.CommissionRate), p.CommissionAmount, p.OwnerNetAmount))
		if err != nil || p.VoucherID == nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE vouchers SET used_count = used_count + 1 WHERE id = $1`, *p.VoucherID)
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
	return r.locked(ctx, id, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE bookings SET status = 'CANCELLED' WHERE id = $1 AND status = 'PENDING_PAYMENT'`, id)
		return err
	})
}

// ExpiredWithVoucher berisi booking ber-voucher yang tidak dibayar sampai batas waktunya. Tanpa dibersihkan, kuota voucher-nya
// tertahan sampai ada yang membooking room yang sama.
func (r *Bookings) ExpiredWithVoucher(ctx context.Context) ([]string, error) {
	rows, err := r.pool.Query(ctx, `SELECT id::text FROM bookings
		WHERE status = 'PENDING_PAYMENT' AND voucher_id IS NOT NULL AND created_at < $1 ORDER BY created_at LIMIT 100`, time.Now().Add(-r.hold))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// ApplyPayment mengubah status dari hasil pembayaran. Idempotent: webhook yang sama boleh datang berulang,
// dan changed hanya true untuk panggilan yang benar-benar mengubah status. Booking yang lunas langsung mendapat nomor invoice.
func (r *Bookings) ApplyPayment(ctx context.Context, id, ref string, amount int64, currency, status string) (b models.Booking, changed bool, err error) {
	err = r.locked(ctx, id, func(tx pgx.Tx) error {
		b, err = scan(tx.QueryRow(ctx,
			`UPDATE bookings b SET status = $4::text,
			   paid_at = CASE WHEN $4::text = 'CONFIRMED' THEN now() END,
			   invoice_number = CASE WHEN $4::text = 'CONFIRMED' THEN next_invoice_number(b.currency, now() AT TIME ZONE b.timezone) END
			 WHERE id = $1 AND payment_ref_id = $2 AND total_price = $3 AND currency = $5 AND status = 'PENDING_PAYMENT'
			 RETURNING `+columns, id, ref, amount, status, currency))
		return err
	})
	if !errors.Is(err, ErrNotFound) {
		return b, err == nil, err
	}
	b, err = scan(r.pool.QueryRow(ctx,
		`SELECT `+columns+` FROM bookings b WHERE id = $1 AND payment_ref_id = $2 AND total_price = $3 AND currency = $4`, id, ref, amount, currency))
	if err == nil && b.Status != status {
		err = ErrState
	}
	return b, false, err
}

func (r *Bookings) ByRenter(ctx context.Context, renterID string) ([]models.Booking, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+columns+` FROM bookings b WHERE renter_id = $1 ORDER BY created_at DESC LIMIT 100`, renterID)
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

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
	ErrChanged  = errors.New("booking berubah sejak terakhir dibaca")
	// ErrRepeated: customer mengirim lagi permintaan dengan kunci yang sama. Booking pertamanya ikut dikembalikan.
	ErrRepeated = errors.New("permintaan booking dikirim ulang")
	ErrUnpaid   = errors.New("terlalu banyak booking belum dibayar")
)

type Bookings struct {
	pool *pgxpool.Pool
	hold time.Duration
	payWindow time.Duration // batas menerima pembayaran, dihitung dari saat booking dibuat
}

// PayGrace adalah toleransi untuk webhook yang tiba sedikit setelah batas waktu bayar, karena pembayaran dan kedaluwarsanya
// tidak diproses serentak.
const PayGrace = 5 * time.Minute

func NewBookings(pool *pgxpool.Pool, hold time.Duration) *Bookings {
	return &Bookings{pool, hold, hold + PayGrace}
}

// SetPayWindow dipakai kalau tagihan gateway hidup lebih lama dari hold, supaya pembayaran yang sah tidak ditolak.
func (r *Bookings) SetPayWindow(d time.Duration) { r.payWindow = d + PayGrace }

// roomID: booking dari sebelum ada room memakai room default, yang ID-nya sama dengan ID space.
const roomID = `COALESCE(room_id, space_id)`

// isActive: sudah dibayar dan sesinya belum ditandai selesai. Customer yang sudah check-in tetap menempati slotnya.
const isActive = `status IN ('CONFIRMED', 'CHECKED_IN')`

// columns memakai alias b, juga di RETURNING.
const columns = `b.id::text, b.space_id::text, COALESCE(b.room_id, b.space_id)::text, b.space_title, b.renter_id::text, b.start_time, b.end_time,
	b.duration_hours, b.total_price, b.currency, b.timezone, b.status, b.payment_ref_id, b.created_at,
	COALESCE(b.owner_id::text, ''), b.invoice_number, b.paid_at, b.subtotal_amount, b.discount_amount, b.admin_fee_amount,
	(b.tax_rate * 100)::bigint, b.tax_amount, b.total_paid_amount, b.voucher_id::text, b.voucher_code, b.voucher_funded_by,
	(b.commission_rate * 100)::bigint, b.commission_amount, b.owner_net_amount,
	b.reschedule_deadline_days, b.cancel_free_days_before, (b.late_cancel_penalty_percent * 100)::bigint,
	COALESCE(b.original_start_at, b.start_time), b.reschedule_count, b.reschedule_requested_start, b.reschedule_requested_end, b.cancel_penalty_amount, b.refund_amount, b.checked_in_at,
	b.payment_method, b.card_fee_amount, b.addon_amount, b.package_rent, b.package_tax,
	(SELECT json_agg(json_build_object('addon_id', a.addon_id, 'name', a.name, 'addon_type', a.addon_type, 'pricing_unit', a.pricing_unit,
		'unit_price', a.unit_price, 'quantity', a.quantity, 'amount', a.amount) ORDER BY a.name) FROM booking_addons a WHERE a.booking_id = b.id)`

func bookingDest(b *models.Booking) []any {
	return []any{&b.ID, &b.SpaceID, &b.RoomID, &b.SpaceTitle, &b.RenterID, &b.StartTime, &b.EndTime,
		&b.DurationHours, &b.TotalPrice, &b.Currency, &b.Timezone, &b.Status, &b.PaymentRefID, &b.CreatedAt,
		&b.OwnerID, &b.InvoiceNumber, &b.PaidAt, &b.SubtotalAmount, &b.DiscountAmount, &b.AdminFeeAmount,
		&b.TaxRate, &b.TaxAmount, &b.TotalPaidAmount, &b.VoucherID, &b.VoucherCode, &b.VoucherFundedBy,
		&b.CommissionRate, &b.CommissionAmount, &b.OwnerNetAmount,
		&b.RescheduleDeadlineDays, &b.CancelFreeDaysBefore, &b.LateCancelPenaltyPercent,
		&b.OriginalStartAt, &b.RescheduleCount, &b.RescheduleRequestedStart, &b.RescheduleRequestedEnd, &b.CancelPenaltyAmount, &b.RefundAmount, &b.CheckedInAt,
		&b.PaymentMethod, &b.CardFeeAmount, &b.AddonAmount, &b.PackageRent, &b.PackageTax, &b.Addons}
}

func scan(row pgx.Row) (models.Booking, error) {
	var b models.Booking
	err := row.Scan(bookingDest(&b)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return b, ErrNotFound
	}
	return b, err
}

// Create berjalan dalam satu transaksi: antre per customer (lihat checkRenter) lalu per room, kunci voucher, lepas hold yang kedaluwarsa, hitung harga, lalu kunci slot baru.
// Bentrok jadwal ditolak oleh constraint bookings_no_overlap (SQLSTATE 23P01). Jeda buffer dicek di sini karena
// aturannya berbeda di tiap room; antrean per room membuatnya tetap aman dari request bersamaan.
func (r *Bookings) Create(ctx context.Context, b models.Booking, in models.PriceInput, buffer time.Duration) (out models.Booking, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if out, err = r.checkRenter(ctx, tx, b); err != nil {
			return err
		}
		if err := lockRoom(ctx, tx, b.RoomID); err != nil {
			return err
		}
		if err := r.clearSlot(ctx, tx, b, in.VoucherCode, buffer); err != nil {
			return err
		}
		if err := checkBlackout(ctx, tx, b, buffer); err != nil {
			return err
		}
		p, err := price(ctx, tx, in)
		if err != nil {
			return err
		}
		out, err = scan(tx.QueryRow(ctx,
			`INSERT INTO bookings AS b (space_id, room_id, space_title, renter_id, start_time, end_time, duration_hours, currency, timezone,
			   owner_id, voucher_id, voucher_code, voucher_funded_by, subtotal_amount, discount_amount, admin_fee_amount, tax_rate, tax_amount,
			   total_price, total_paid_amount, commission_rate, commission_amount, owner_net_amount,
			   reschedule_deadline_days, cancel_free_days_before, late_cancel_penalty_percent, original_start_at, idempotency_key,
			   payment_method, card_fee_amount, addon_amount)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17::bigint / 100.0, $18, $19, $19, $20::bigint / 100.0, $21, $22,
			   $23, $24, $25::bigint / 100.0, $5, NULLIF($26, ''), $27, $28, $29)
			 RETURNING `+columns,
			b.SpaceID, b.RoomID, b.SpaceTitle, b.RenterID, b.StartTime, b.EndTime, b.DurationHours, b.Currency, b.Timezone,
			in.OwnerID, p.VoucherID, p.VoucherCode, p.VoucherFundedBy, p.SubtotalAmount, p.DiscountAmount, p.AdminFeeAmount, int64(p.TaxRate), p.TaxAmount,
			p.TotalPaidAmount, int64(p.CommissionRate), p.CommissionAmount, p.OwnerNetAmount,
			b.RescheduleDeadlineDays, b.CancelFreeDaysBefore, int64(b.LateCancelPenaltyPercent), b.IdempotencyKey,
			in.Method, p.CardFeeAmount, p.AddonAmount))
		if err != nil {
			return err
		}
		if err = r.addAddons(ctx, tx, out, p.Addons); err != nil {
			return err
		}
		out.Addons = p.Addons
		if p.VoucherID == nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE vouchers SET used_count = used_count + 1 WHERE id = $1`, *p.VoucherID)
		return err
	})
	return out, overlap(err)
}

// checkRenter mengantrekan booking baru dari customer yang sama, mengenali permintaan yang dikirim ulang, dan membatasi slot yang ditahan
// tanpa dibayar. Antrean ini selalu diambil sebelum antrean room, jadi keduanya tidak bisa saling menunggu.
func (r *Bookings) checkRenter(ctx context.Context, tx pgx.Tx, b models.Booking) (first models.Booking, err error) {
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('renter:' || $1::uuid::text, 0))`, b.RenterID); err != nil {
		return first, err
	}
	if b.IdempotencyKey != "" {
		first, err = scan(tx.QueryRow(ctx, `SELECT `+columns+` FROM bookings b WHERE renter_id = $1 AND idempotency_key = $2`, b.RenterID, b.IdempotencyKey))
		if err == nil {
			return first, ErrRepeated
		}
		if !errors.Is(err, ErrNotFound) {
			return first, err
		}
	}
	var unpaid int
	err = tx.QueryRow(ctx, `SELECT count(*) FROM bookings WHERE renter_id = $1 AND status = 'PENDING_PAYMENT' AND created_at >= $2`,
		b.RenterID, time.Now().Add(-r.hold)).Scan(&unpaid)
	if err == nil && unpaid >= models.MaxUnpaid {
		err = ErrUnpaid
	}
	return first, err
}

// overlap mengenali penolakan constraint bookings_room_no_overlap.
func overlap(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23P01" {
		return ErrOverlap
	}
	return err
}

// lockRoom mengantrekan transaksi yang mengisi slot di room yang sama. Tanpa antrean ini, dua insert bersamaan bisa saling
// menunggu di constraint (deadlock). Lock lepas sendiri saat transaksi selesai, dan room lain tidak ikut menunggu.
func lockRoom(ctx context.Context, tx pgx.Tx, id string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1::uuid::text, 0))`, id)
	return err
}

// clearSlot melepas hold yang kedaluwarsa di room lalu memeriksa buffer di sekitar jadwal b. Antrean room sudah harus dipegang.
// Booking dengan ID yang sama tidak dianggap bentrok, supaya reschedule bisa bergeser dari jadwal lamanya.
func (r *Bookings) clearSlot(ctx context.Context, tx pgx.Tx, b models.Booking, voucherCode string, buffer time.Duration) error {
	expired := time.Now().Add(-r.hold)
	// Voucher yang dipakai dan yang kuotanya akan dilepas dikunci sekaligus, urut ID, supaya dua transaksi tidak saling
	// menunggu. Selama terkunci, used_count tidak bisa berubah sampai transaksi ini selesai.
	if _, err := tx.Exec(ctx,
		`SELECT 1 FROM vouchers WHERE code = $1 OR id IN (
		   SELECT voucher_id FROM bookings WHERE `+roomID+` = $2 AND status = 'PENDING_PAYMENT' AND created_at < $3)
		 ORDER BY id FOR UPDATE`, voucherCode, b.RoomID, expired); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`UPDATE bookings SET status = 'CANCELLED'
		 WHERE `+roomID+` = $1 AND status = 'PENDING_PAYMENT' AND created_at < $2`,
		b.RoomID, expired); err != nil {
		return err
	}
	if buffer == 0 {
		return nil
	}
	var near bool
	err := tx.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM bookings WHERE `+roomID+` = $1 AND status IN ('PENDING_PAYMENT', 'CONFIRMED', 'CHECKED_IN')
		   AND start_time < $3 AND end_time > $2 AND id::text <> $4)`,
		b.RoomID, b.StartTime.Add(-buffer), b.EndTime.Add(buffer), b.ID).Scan(&near)
	if err == nil && near {
		err = ErrOverlap
	}
	return err
}

// Reschedule memindahkan jadwal b, yang masih berisi jadwal lama, dalam satu transaksi. Status, jadwal lama, dan permintaan pembatalan
// dicek lagi setelah barisnya terkunci, jadi dua permintaan bersamaan tidak bisa sama-sama lolos.
func (r *Bookings) Reschedule(ctx context.Context, b models.Booking, start, end time.Time, buffer time.Duration) (out models.Booking, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if err := lockRoom(ctx, tx, b.RoomID); err != nil {
			return err
		}
		if err := r.move(ctx, tx, b, start, end, buffer); err != nil {
			return err
		}
		out, err = scan(tx.QueryRow(ctx, `SELECT `+columns+` FROM bookings b WHERE id = $1`, b.ID))
		return err
	})
	return out, overlap(err)
}

// move memindahkan jadwal di dalam transaksi yang sudah memegang antrean room.
func (r *Bookings) move(ctx context.Context, tx pgx.Tx, b models.Booking, start, end time.Time, buffer time.Duration) error {
	if err := lockActive(ctx, tx, b); err != nil {
		return err
	}
	next := b
	next.StartTime, next.EndTime = start, end
	if err := r.clearSlot(ctx, tx, next, "", buffer); err != nil {
		return err
	}
	if err := checkBlackout(ctx, tx, next, buffer); err != nil {
		return err
	}
	if err := r.checkRentals(ctx, tx, b.ID, start, end); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE bookings SET start_time = $2, end_time = $3, reschedule_requested_start = $2, reschedule_requested_end = $3,
		reschedule_count = reschedule_count + 1 WHERE id = $1`, b.ID, start, end)
	if err != nil {
		return err
	}
	return dropScheduleCharges(ctx, tx, b.ID)
}

// dropScheduleCharges membatalkan tagihan tambah jam dan reschedule yang belum dibayar, karena dihitung dari jadwal lama.
// Kalau tetap dibayar, ApplyCharge mengembalikan uangnya.
func dropScheduleCharges(ctx context.Context, tx pgx.Tx, bookingID string) error {
	_, err := tx.Exec(ctx, `UPDATE booking_charges SET status = 'CANCELLED', idempotency_key = NULL
		WHERE booking_id = $1 AND status = 'PENDING' AND kind IN ('EXTEND', 'RESCHEDULE')`, bookingID)
	return err
}

// lockActive mengunci booking dan memastikan ia masih lunas, belum mulai, jadwalnya sama dengan yang dibaca pemanggil, dan tidak sedang
// menunggu jawaban pembatalan.
func lockActive(ctx context.Context, tx pgx.Tx, b models.Booking) error {
	var active, same, pending bool
	if err := tx.QueryRow(ctx, `SELECT status = 'CONFIRMED' AND start_time > now(), start_time = $2 FROM bookings WHERE id = $1 FOR UPDATE`,
		b.ID, b.StartTime).Scan(&active, &same); err != nil {
		return err
	}
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM booking_cancellations c WHERE c.booking_id = $1 AND `+isPending+`)`, b.ID).Scan(&pending); err != nil {
		return err
	}
	switch {
	case !active:
		return ErrState
	case !same:
		return ErrChanged
	case pending:
		return ErrPending
	}
	return nil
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

func (r *Bookings) SetPayment(ctx context.Context, id, ref, url string) error {
	return r.locked(ctx, id, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE bookings SET payment_ref_id = $2, payment_url = $3 WHERE id = $1`, id, ref, url)
		return err
	})
}

// PaymentURL kosong untuk booking dari sebelum alamatnya disimpan.
func (r *Bookings) PaymentURL(ctx context.Context, id string) (url string, err error) {
	err = r.pool.QueryRow(ctx, `SELECT COALESCE(payment_url, '') FROM bookings WHERE id = $1`, id).Scan(&url)
	return url, err
}

// Cancel melepas booking yang belum dibayar. Kunci idempotensinya ikut dilepas, supaya customer bisa mencoba lagi dengan kunci yang sama.
func (r *Bookings) Cancel(ctx context.Context, id string) error {
	return r.locked(ctx, id, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE bookings SET status = 'CANCELLED', idempotency_key = NULL WHERE id = $1 AND status = 'PENDING_PAYMENT'`, id)
		return err
	})
}

// ExpiredUnpaid berisi booking yang tidak dibayar sampai batas waktunya. Yang ber-voucher dilepas begitu hold habis karena
// kuotanya tertahan; sisanya setelah pembayarannya pun tidak akan diterima lagi.
func (r *Bookings) ExpiredUnpaid(ctx context.Context) ([]string, error) {
	now := time.Now()
	rows, err := r.pool.Query(ctx, `SELECT id::text FROM bookings
		WHERE status = 'PENDING_PAYMENT' AND created_at < CASE WHEN voucher_id IS NOT NULL THEN $1::timestamptz ELSE $2::timestamptz END
		ORDER BY created_at LIMIT 100`, now.Add(-r.hold), now.Add(-r.payWindow))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// ApplyPayment mengubah status dari hasil pembayaran. Idempotent: webhook yang sama boleh datang berulang,
// dan changed hanya true untuk panggilan yang benar-benar mengubah status. Booking yang lunas langsung mendapat nomor invoice dan token check-in.
func (r *Bookings) ApplyPayment(ctx context.Context, id, ref string, amount int64, currency, status string) (b models.Booking, changed bool, err error) {
	// Pembayaran yang lewat batas tidak menghidupkan booking: hold-nya ditutup lebih dulu, di transaksi sendiri supaya tidak ikut
	// dibatalkan ketika pembayarannya ditolak di bawah. Setelah itu ia ditangani sebagai uang terlambat.
	if status == models.StatusConfirmed {
		err = r.locked(ctx, id, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE bookings SET status = 'CANCELLED', idempotency_key = NULL
				WHERE id = $1 AND payment_ref_id = $2 AND status = 'PENDING_PAYMENT' AND created_at < $3`, id, ref, time.Now().Add(-r.payWindow))
			return err
		})
		if err != nil {
			return b, false, err
		}
	}
	err = r.locked(ctx, id, func(tx pgx.Tx) error {
		b, err = scan(tx.QueryRow(ctx,
			`UPDATE bookings b SET status = $4::text,
			   paid_at = CASE WHEN $4::text = 'CONFIRMED' THEN now() END,
			   invoice_number = CASE WHEN $4::text = 'CONFIRMED' THEN next_invoice_number(b.currency, now() AT TIME ZONE b.timezone) END,
			   checkin_token = CASE WHEN $4::text = 'CONFIRMED' THEN $6 END
			 WHERE id = $1 AND payment_ref_id = $2 AND total_price = $3 AND currency = $5 AND status = 'PENDING_PAYMENT'
			 RETURNING `+columns, id, ref, amount, status, currency, newCheckinToken()))
		return err
	})
	if !errors.Is(err, ErrNotFound) {
		return b, err == nil, err
	}
	b, err = scan(r.pool.QueryRow(ctx,
		`SELECT `+columns+` FROM bookings b WHERE id = $1 AND payment_ref_id = $2 AND currency = $4
		   AND total_price - COALESCE((SELECT sum(total) FROM booking_charges c WHERE c.booking_id = b.id AND c.status = 'PAID'), 0) = $3`, id, ref, amount, currency))
	// Booking yang pernah lunas bisa sudah check-in, selesai, atau dibatalkan. Webhook lunas yang datang lagi bukan pembayaran baru.
	if err == nil && b.Status != status && !(status == models.StatusConfirmed && b.PaidAt != nil) {
		err = ErrState
	}
	return b, false, err
}

func (r *Bookings) ByRenter(ctx context.Context, renterID string) ([]models.Booking, error) {
	limit, offset := 100, 0
	if p := models.PagerFrom(ctx); p != nil {
		if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM bookings WHERE renter_id = $1 AND archived_at IS NULL`, renterID).Scan(&p.Total); err != nil {
			return nil, err
		}
		limit, offset = models.PageSize, p.Offset()
	}
	rows, err := r.pool.Query(ctx,
		`SELECT `+columns+` FROM bookings b WHERE renter_id = $1 AND archived_at IS NULL ORDER BY created_at DESC, id LIMIT $2 OFFSET $3`, renterID, limit, offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.Booking, error) { return scan(row) })
}

// Busy mengembalikan slot terisi per room di rentang waktu. Hold yang kedaluwarsa dan booking ber-ID except dianggap kosong.
func (r *Bookings) Busy(ctx context.Context, roomIDs []string, from, to time.Time, except string) (map[string][]models.Slot, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+roomID+`::text, start_time, end_time FROM bookings
		 WHERE `+roomID+` = ANY($1::uuid[]) AND tstzrange(start_time, end_time, '[)') && tstzrange($2, $3, '[)')
		   AND (`+isActive+` OR (status = 'PENDING_PAYMENT' AND created_at >= $4)) AND id::text <> lower($5)
		 UNION ALL
		 SELECT room_id::text, start_time, end_time FROM room_blackouts
		 WHERE room_id = ANY($1::uuid[]) AND tstzrange(start_time, end_time, '[)') && tstzrange($2, $3, '[)')`,
		roomIDs, from, to, time.Now().Add(-r.hold), except)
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

// ActiveInRoom berisi booking lunas di satu room yang selesai setelah since, urut jadwal.
func (r *Bookings) ActiveInRoom(ctx context.Context, room string, since time.Time) ([]models.Booking, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+columns+` FROM bookings b
		WHERE `+roomID+` = $1 AND `+isSold+` AND end_time > $2 ORDER BY start_time LIMIT 1000`, room, since)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.Booking, error) { return scan(row) })
}

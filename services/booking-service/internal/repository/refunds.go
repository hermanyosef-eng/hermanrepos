package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"lockinspace/booking-service/internal/models"
)

// UncreditedRefunds berisi refund yang sudah disetujui tetapi belum masuk ke saldo customer, yang terlama lebih dulu.
func (r *Bookings) UncreditedRefunds(ctx context.Context) ([]models.Refund, error) {
	rows, err := r.pool.Query(ctx, `SELECT c.id::text, b.renter_id::text, b.id::text, b.refund_amount, b.currency, b.space_title, b.payment_method
		FROM booking_cancellations c JOIN bookings b ON b.id = c.booking_id
		WHERE c.status = 'APPROVED' AND c.refund_credited_at IS NULL ORDER BY c.updated_at LIMIT 100`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.Refund])
}

// MarkRefundCredited mengembalikan false jika refund ini sudah ditandai lebih dulu oleh proses lain.
func (r *Bookings) MarkRefundCredited(ctx context.Context, cancellationID string) (bool, error) {
	tag, err := r.pool.Exec(ctx, `UPDATE booking_cancellations SET refund_credited_at = now()
		WHERE id = $1 AND status = 'APPROVED' AND refund_credited_at IS NULL`, cancellationID)
	return tag.RowsAffected() == 1, err
}

// VoidedCandidates adalah booking saldo yang batal tanpa pernah lunas, yang saldonya belum dipastikan.
// Booking saldo yang masih menunggu setelah dua menit berarti prosesnya terputus di tengah jalan, jadi dibatalkan dulu di sini.
func (r *Bookings) VoidedCandidates(ctx context.Context) ([]string, error) {
	if _, err := r.pool.Exec(ctx, `UPDATE bookings SET status = 'CANCELLED', idempotency_key = NULL
		WHERE payment_method = 'balance' AND status = 'PENDING_PAYMENT' AND created_at < now() - interval '2 minutes'`); err != nil {
		return nil, err
	}
	if _, err := r.pool.Exec(ctx, `UPDATE booking_charges SET status = 'CANCELLED', idempotency_key = NULL
		WHERE payment_method = 'balance' AND status = 'PENDING' AND created_at < now() - interval '2 minutes'`); err != nil {
		return nil, err
	}
	if _, err := r.pool.Exec(ctx, `UPDATE package_purchases SET status = 'CANCELLED', idempotency_key = NULL
		WHERE payment_method = 'balance' AND status = 'PENDING' AND created_at < now() - interval '2 minutes'`); err != nil {
		return nil, err
	}
	if _, err := r.pool.Exec(ctx, releaseSeats(`payment_method = 'balance' AND created_at < now() - interval '2 minutes'`)); err != nil {
		return nil, err
	}
	if _, err := r.pool.Exec(ctx, releaseTickets(`payment_method = 'balance' AND created_at < now() - interval '2 minutes'`)); err != nil {
		return nil, err
	}
	rows, err := r.pool.Query(ctx, `(SELECT id::text FROM bookings
		WHERE payment_method = 'balance' AND status = 'CANCELLED' AND paid_at IS NULL AND balance_voided_at IS NULL
		ORDER BY created_at LIMIT 100)
		UNION ALL (SELECT id::text FROM booking_charges
		WHERE payment_method = 'balance' AND status = 'CANCELLED' AND paid_at IS NULL AND voided_at IS NULL ORDER BY created_at LIMIT 100)
		UNION ALL (SELECT id::text FROM package_purchases
		WHERE payment_method = 'balance' AND status = 'CANCELLED' AND paid_at IS NULL AND voided_at IS NULL ORDER BY created_at LIMIT 100)
		UNION ALL (SELECT id::text FROM ticket_orders
		WHERE payment_method = 'balance' AND status = 'CANCELLED' AND paid_at IS NULL AND voided_at IS NULL ORDER BY created_at LIMIT 100)
		UNION ALL (SELECT id::text FROM experience_bookings
		WHERE payment_method = 'balance' AND status = 'CANCELLED' AND paid_at IS NULL AND voided_at IS NULL ORDER BY created_at LIMIT 100)`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func (r *Bookings) MarkBalanceVoided(ctx context.Context, id string) error {
	if _, err := r.pool.Exec(ctx, `UPDATE bookings SET balance_voided_at = now() WHERE id = $1`, id); err != nil {
		return err
	}
	if _, err := r.pool.Exec(ctx, `UPDATE booking_charges SET voided_at = now() WHERE id = $1`, id); err != nil {
		return err
	}
	if _, err := r.pool.Exec(ctx, `UPDATE package_purchases SET voided_at = now() WHERE id = $1`, id); err != nil {
		return err
	}
	if _, err := r.pool.Exec(ctx, `UPDATE experience_bookings SET voided_at = now() WHERE id = $1`, id); err != nil {
		return err
	}
	_, err := r.pool.Exec(ctx, `UPDATE ticket_orders SET voided_at = now() WHERE id = $1`, id)
	return err
}

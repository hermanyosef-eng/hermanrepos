package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"lockinspace/booking-service/internal/models"
)

// ByPaymentRef dipakai seed untuk mengenali booking yang sudah pernah dibuatnya.
func (r *Bookings) ByPaymentRef(ctx context.Context, ref string) (models.Booking, error) {
	return scan(r.pool.QueryRow(ctx, `SELECT `+columns+` FROM bookings b WHERE payment_ref_id = $1`, ref))
}

// SeedCompleted mengubah booking simulasi yang belum dibayar menjadi booking lama: dibayar pada paidAt, check-in tepat waktu, dan selesai.
func (r *Bookings) SeedCompleted(ctx context.Context, id string, paidAt time.Time) error {
	return r.locked(ctx, id, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE bookings SET status = 'COMPLETED', created_at = $2, paid_at = $2,
			invoice_number = next_invoice_number(currency, $2::timestamptz AT TIME ZONE timezone),
			checkin_token = $3, checked_in_at = start_time, checked_in_by = owner_id
			WHERE id = $1 AND status = 'PENDING_PAYMENT'`, id, paidAt, newCheckinToken())
		return err
	})
}

// VoucherByCode mencari voucher tanpa melihat siapa pembuatnya.
func (r *Bookings) VoucherByCode(ctx context.Context, code string) (models.Voucher, error) {
	return oneVoucher(vouchers(ctx, r.pool, "", `WHERE v.code = $2`, code))
}

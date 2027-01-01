package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"lockinspace/booking-service/internal/models"
)

// ErrTaxAmount: setoran lebih besar daripada pajak yang belum disetor.
var ErrTaxAmount = errors.New("setoran melebihi saldo pajak")

// Pajak booking dicatat saat lunas, tagihan susulan saat tagihannya lunas, dan paket jam saat dibeli; bagian booking yang
// dibayar jam paket (package_tax) tidak dihitung lagi. $1 adalah zona waktu untuk paket, yang tidak punya kota.
const taxEntries = `
	WITH susulan AS (SELECT booking_id, sum(tax_amount) AS tax FROM booking_charges WHERE status = 'PAID' GROUP BY booking_id),
	entries AS (
		SELECT b.paid_at AT TIME ZONE b.timezone AS at, 'booking' AS source, COALESCE(b.invoice_number, b.id::text) AS ref,
		       b.currency, b.tax_amount - b.package_tax - COALESCE(s.tax, 0) AS amount
		FROM bookings b LEFT JOIN susulan s ON s.booking_id = b.id WHERE b.paid_at IS NOT NULL
		UNION ALL
		SELECT c.paid_at AT TIME ZONE b.timezone, 'addon_or_change', COALESCE(b.invoice_number, b.id::text), c.currency, c.tax_amount
		FROM booking_charges c JOIN bookings b ON b.id = c.booking_id WHERE c.status = 'PAID'
		UNION ALL
		SELECT COALESCE(b.cancelled_at, b.paid_at) AT TIME ZONE b.timezone, 'booking_refund', COALESCE(b.invoice_number, b.id::text),
		       b.currency, b.package_tax - b.tax_amount
		FROM bookings b WHERE b.paid_at IS NOT NULL AND b.status = 'CANCELLED' AND b.refund_amount > 0
		UNION ALL
		SELECT paid_at AT TIME ZONE $1, 'hour_package', id::text, currency, tax_amount
		FROM package_purchases WHERE status IN ('ACTIVE', 'CLOSED')
		UNION ALL
		SELECT closed_at AT TIME ZONE $1, 'hour_package_refund', id::text, currency,
		       -round(refund_amount * tax_amount::numeric / (price + tax_amount))::bigint
		FROM package_purchases WHERE status = 'CLOSED' AND refund_amount > 0
		UNION ALL
		SELECT b.paid_at AT TIME ZONE e.timezone, 'experience', b.id::text, b.currency, b.tax_amount
		FROM experience_bookings b JOIN experience_slots s ON s.id = b.slot_id JOIN experiences e ON e.id = s.experience_id WHERE b.paid_at IS NOT NULL
		UNION ALL
		SELECT b.cancelled_at AT TIME ZONE e.timezone, 'experience_refund', b.id::text, b.currency, -b.tax_amount
		FROM experience_bookings b JOIN experience_slots s ON s.id = b.slot_id JOIN experiences e ON e.id = s.experience_id
		WHERE b.paid_at IS NOT NULL AND b.status = 'CANCELLED'
	)
	SELECT at, source, ref, currency, amount FROM entries WHERE amount <> 0`

func (r *Bookings) TaxEntries(ctx context.Context, zone string) ([]models.TaxEntry, error) {
	rows, err := r.pool.Query(ctx, taxEntries+` ORDER BY at, ref`, zone)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.TaxEntry])
}

func (r *Bookings) Remittances(ctx context.Context) ([]models.Remittance, error) {
	rows, err := r.pool.Query(ctx, `SELECT id::text, currency, period, amount, paid_on::text, reference, created_at
		FROM tax_remittances WHERE voided_at IS NULL ORDER BY paid_on DESC, created_at DESC`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.Remittance])
}

// AddRemittance mengunci per mata uang supaya dua setoran bersamaan tidak melewati saldo.
func (r *Bookings) AddRemittance(ctx context.Context, m models.Remittance, adminID, zone string) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('tax:' || $1))`, m.Currency); err != nil {
			return err
		}
		var outstanding int64
		err := tx.QueryRow(ctx, `SELECT (SELECT COALESCE(sum(amount), 0) FROM (`+taxEntries+`) e WHERE currency = $2)::bigint
			- (SELECT COALESCE(sum(amount), 0) FROM tax_remittances WHERE currency = $2 AND voided_at IS NULL)::bigint`, zone, m.Currency).Scan(&outstanding)
		if err != nil {
			return err
		}
		if m.Amount > outstanding {
			return ErrTaxAmount
		}
		_, err = tx.Exec(ctx, `INSERT INTO tax_remittances (currency, period, amount, paid_on, reference, created_by)
			VALUES ($1, $2, $3, $4::text::date, $5, $6)`, m.Currency, m.Period, m.Amount, m.PaidOn, m.Reference, adminID)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrState
		}
		return err
	})
}

func (r *Bookings) VoidRemittance(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `UPDATE tax_remittances SET voided_at = now() WHERE id = $1 AND voided_at IS NULL`, id)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// PPN: pungutan PPN Indonesia. Bawaannya mati sampai LockinSpace berstatus PKP.
func (r *Bookings) PPN(ctx context.Context) (bool, error) {
	var on bool
	err := r.pool.QueryRow(ctx, `SELECT COALESCE((SELECT enabled FROM platform_settings WHERE key = 'ppn'), false)`).Scan(&on)
	return on, err
}

func (r *Bookings) SetPPN(ctx context.Context, on bool, adminID string) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO platform_settings (key, enabled, updated_by) VALUES ('ppn', $1, $2)
		ON CONFLICT (key) DO UPDATE SET enabled = $1, updated_by = $2, updated_at = now()`, on, adminID)
	return err
}

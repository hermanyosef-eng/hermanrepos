package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"lockinspace/booking-service/internal/models"
)

// Bulan mengikuti tanggal setempat di kota space, sama dengan laporan bulanan. firstMonth berbentuk "2026-07".
const (
	paidMonth = `to_char(paid_at AT TIME ZONE timezone, 'YYYY-MM')`
	isSold    = `status IN ('CONFIRMED', 'CHECKED_IN', 'COMPLETED')`
)

func (r *Bookings) OwnerMonths(ctx context.Context, ownerID, firstMonth string) ([]models.CurrencyMonth, error) {
	rows, err := r.pool.Query(ctx, `SELECT currency, `+paidMonth+`, sum(owner_net_amount)::bigint FROM bookings
		WHERE owner_id = $1 AND paid_at IS NOT NULL AND `+paidMonth+` >= $2 GROUP BY 1, 2`, ownerID, firstMonth)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.CurrencyMonth])
}

// BookedHours menjumlahkan jam terbooking per room di bulan berjalan. Booking yang melewati pergantian bulan hanya dihitung sebagian.
func (r *Bookings) BookedHours(ctx context.Context, ownerID string) (map[string]float64, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT COALESCE(b.room_id, b.space_id)::text, sum(extract(epoch FROM least(b.end_time, m.till) - greatest(b.start_time, m.since)) / 3600)::float8
		FROM bookings b CROSS JOIN LATERAL (
			SELECT date_trunc('month', now() AT TIME ZONE b.timezone) AT TIME ZONE b.timezone AS since,
			       (date_trunc('month', now() AT TIME ZONE b.timezone) + interval '1 month') AT TIME ZONE b.timezone AS till) m
		WHERE b.owner_id = $1 AND b.`+isSold+` AND b.start_time < m.till AND b.end_time > m.since GROUP BY 1`, ownerID)
	if err != nil {
		return nil, err
	}
	out := map[string]float64{}
	var id string
	var hours float64
	_, err = pgx.ForEachRow(rows, []any{&id, &hours}, func() error {
		out[id] = hours
		return nil
	})
	return out, err
}

// StartHours menghitung booking per jam mulai menurut waktu setempat.
func (r *Bookings) StartHours(ctx context.Context, ownerID, firstMonth string) (map[int]int64, error) {
	rows, err := r.pool.Query(ctx, `SELECT extract(hour FROM start_time AT TIME ZONE timezone)::int, count(*) FROM bookings
		WHERE owner_id = $1 AND `+isSold+` AND to_char(start_time AT TIME ZONE timezone, 'YYYY-MM') >= $2 GROUP BY 1`, ownerID, firstMonth)
	if err != nil {
		return nil, err
	}
	out := map[int]int64{}
	var hour int
	var n int64
	_, err = pgx.ForEachRow(rows, []any{&hour, &n}, func() error {
		out[hour] = n
		return nil
	})
	return out, err
}

func (r *Bookings) PlatformTotals(ctx context.Context) ([]models.PlatformTotals, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT currency, COALESCE(sum(total_paid_amount) FILTER (WHERE sold), 0)::bigint, count(*) FILTER (WHERE sold),
		       count(*) FILTER (WHERE paid_at IS NOT NULL AND status = 'CANCELLED'),
		       COALESCE(sum(discount_amount) FILTER (WHERE sold AND voucher_funded_by = 'admin'), 0)::bigint,
		       count(*) FILTER (WHERE voucher_code IS NOT NULL AND status <> 'PENDING_PAYMENT'),
		       count(*) FILTER (WHERE voucher_code IS NOT NULL AND sold)
		FROM (SELECT *, `+isSold+` AS sold FROM bookings) b GROUP BY currency`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.PlatformTotals])
}

func (r *Bookings) PlatformMonths(ctx context.Context, firstMonth string) ([]models.PlatformMonth, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT currency, `+paidMonth+`, COALESCE(sum(total_paid_amount) FILTER (WHERE `+isSold+`), 0)::bigint,
		       count(*) FILTER (WHERE `+isSold+`), count(*) FILTER (WHERE status = 'CANCELLED')
		FROM bookings WHERE paid_at IS NOT NULL AND `+paidMonth+` >= $1 GROUP BY 1, 2`, firstMonth)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.PlatformMonth])
}

// TopVouchers berisi voucher yang paling banyak dipakai di tiap mata uang. Kodenya dibaca dari booking, jadi voucher yang sudah dihapus tetap terhitung.
func (r *Bookings) TopVouchers(ctx context.Context, limit int) ([]models.VoucherUse, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT currency, voucher_code, funded_by, attempts, success FROM (
			SELECT *, row_number() OVER (PARTITION BY currency ORDER BY success DESC, attempts DESC, voucher_code) AS n FROM (
				SELECT currency, voucher_code, COALESCE(voucher_funded_by, '') AS funded_by, count(*) AS attempts, count(*) FILTER (WHERE `+isSold+`) AS success
				FROM bookings WHERE voucher_code IS NOT NULL AND status <> 'PENDING_PAYMENT' GROUP BY 1, 2, 3) used) ranked
		WHERE n <= $1 ORDER BY currency, n`, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (v models.VoucherUse, err error) {
		err = row.Scan(&v.Currency, &v.Code, &v.FundedBy, &v.Attempts, &v.Success)
		return v, err
	})
}

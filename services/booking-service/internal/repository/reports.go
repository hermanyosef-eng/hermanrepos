package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"lockinspace/booking-service/internal/models"
)

// Bulan laporan mengikuti tanggal setempat di kota space, sama dengan bulan di nomor invoice. Syarat paid_at tanpa zona hanya
// supaya indeksnya terpakai. $1 dan $2 adalah awal bulan ini dan bulan berikutnya, $3 pemilik space; kosong berarti semua.
//
// kept menyisakan uang yang benar-benar diterima. Untuk booking yang batal: harga sewa dan diskonnya hilang, sedangkan biaya admin dan
// pajaknya adalah bagian pembayaran yang tidak dikembalikan dan bukan denda.
const reportRows = `WITH paid AS (` + paidRows + `
	AND b.paid_at >= $1::timestamp - interval '1 day' AND b.paid_at < $2::timestamp + interval '1 day'
	AND b.paid_at AT TIME ZONE b.timezone >= $1::timestamp AND b.paid_at AT TIME ZONE b.timezone < $2::timestamp
	AND ($3::text = '' OR b.owner_id::text = $3::text)),
	kept AS (
		SELECT *, status = 'CANCELLED' AS gone, total_paid_amount - refund_amount AS paid_kept,
		       CASE WHEN status = 'CANCELLED' THEN 0 ELSE subtotal_amount END AS rent,
		       CASE WHEN status = 'CANCELLED' THEN 0 ELSE addon_amount END AS addons,
		       CASE WHEN status <> 'CANCELLED' AND voucher_funded_by = 'admin' THEN discount_amount ELSE 0 END AS platform_discount,
		       CASE WHEN status <> 'CANCELLED' AND voucher_funded_by = 'spaceowner' THEN discount_amount ELSE 0 END AS owner_discount,
		       CASE WHEN status = 'CANCELLED' THEN least((admin_fee_amount + card_fee_amount), total_paid_amount - refund_amount - cancel_penalty_amount)
		            ELSE (admin_fee_amount + card_fee_amount) END AS fee,
		       CASE WHEN status = 'CANCELLED' THEN greatest(total_paid_amount - refund_amount - cancel_penalty_amount - (admin_fee_amount + card_fee_amount), 0)
		            ELSE tax_amount END AS tax
		FROM paid) `

func reportArgs(ownerID string, month time.Time) []any {
	first := time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, time.UTC)
	return []any{first, first.AddDate(0, 1, 0), ownerID}
}

func (r *Bookings) ReportTotals(ctx context.Context, ownerID string, month time.Time) ([]models.ReportTotals, error) {
	rows, err := r.pool.Query(ctx, reportRows+`
		SELECT currency, count(*) FILTER (WHERE NOT gone), sum(rent)::bigint, sum(addons)::bigint, sum(platform_discount)::bigint, sum(owner_discount)::bigint,
		       sum(fee)::bigint, sum(tax)::bigint, sum(paid_kept)::bigint, sum(commission_amount)::bigint, sum(cancel_penalty_amount)::bigint,
		       sum(owner_net_amount)::bigint, count(*) FILTER (WHERE gone), sum(refund_amount)::bigint
		FROM kept GROUP BY currency ORDER BY currency`, reportArgs(ownerID, month)...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.ReportTotals])
}

// ReportRows mengurutkan dari yang terbaru. limit 0 berarti semuanya.
func (r *Bookings) ReportRows(ctx context.Context, ownerID string, month time.Time, limit int) ([]models.ReportRow, error) {
	rows, err := r.pool.Query(ctx, reportRows+`
		SELECT id::text, COALESCE(invoice_number, ''), paid_at, space_title, currency, timezone, rent, addons, platform_discount, owner_discount,
		       fee, (tax_rate * 100)::bigint, tax, paid_kept, (commission_rate * 100)::bigint, commission_amount,
		       cancel_penalty_amount, owner_net_amount, refund_amount, gone, payout
		FROM kept ORDER BY paid_at DESC, id LIMIT NULLIF($4::int, 0)`, append(reportArgs(ownerID, month), limit)...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.ReportRow])
}

// OwnerTiers berisi tier owner di setiap mata uang yang pernah dipakainya, atau di fallback kalau belum ada booking.
func (r *Bookings) OwnerTiers(ctx context.Context, ownerID, fallback string) ([]models.TierStatus, error) {
	rows, err := r.pool.Query(ctx, `SELECT DISTINCT currency FROM bookings WHERE owner_id = $1 AND paid_at IS NOT NULL ORDER BY currency`, ownerID)
	if err != nil {
		return nil, err
	}
	currencies, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	if len(currencies) == 0 {
		currencies = []string{fallback}
	}
	var out []models.TierStatus
	for _, currency := range currencies {
		tiers, err := tiersOf(ctx, r.pool, currency)
		if err != nil {
			return nil, err
		}
		revenue, err := revenue30(ctx, r.pool, ownerID, currency)
		if err != nil {
			return nil, err
		}
		out = append(out, models.StatusIn(currency, tiers, revenue))
	}
	return out, nil
}

// SpacesWithoutOwner berisi space dari booking lama yang owner_id-nya belum terisi.
func (r *Bookings) SpacesWithoutOwner(ctx context.Context) ([]string, error) {
	rows, err := r.pool.Query(ctx, `SELECT DISTINCT space_id::text FROM bookings WHERE owner_id IS NULL LIMIT 100`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func (r *Bookings) SetOwner(ctx context.Context, spaceID, ownerID string) error {
	_, err := r.pool.Exec(ctx, `UPDATE bookings SET owner_id = $2 WHERE space_id = $1 AND owner_id IS NULL`, spaceID, ownerID)
	return err
}

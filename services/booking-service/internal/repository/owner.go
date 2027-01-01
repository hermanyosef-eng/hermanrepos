package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"lockinspace/booking-service/internal/models"
)

// Stats menghitung booking owner per space. Yang dihitung adalah pemilik saat booking dibuat, sama seperti Finance, jadi space yang sudah
// berpindah tangan tetap ada di hasil pemilik lamanya. Space tanpa booking tidak ada di hasilnya.
func (r *Bookings) Stats(ctx context.Context, ownerID string) (map[string]models.SpaceStats, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT b.space_id::text,
		       count(*) FILTER (WHERE b.`+isSold+`),
		       count(*) FILTER (WHERE b.`+isActive+` AND b.end_time > now()),
		       count(*) FILTER (WHERE EXISTS (SELECT 1 FROM booking_cancellations c WHERE c.booking_id = b.id AND `+isPending+`))
		FROM bookings b WHERE b.owner_id = $1 GROUP BY b.space_id`, ownerID)
	if err != nil {
		return nil, err
	}
	out := map[string]models.SpaceStats{}
	var id string
	var s models.SpaceStats
	_, err = pgx.ForEachRow(rows, []any{&id, &s.TotalBookings, &s.ActiveBookings, &s.PendingCancellations}, func() error {
		out[id] = s
		return nil
	})
	return out, err
}

// paidRows berisi semua booking yang pernah dibayar, termasuk yang sudah di-refund. Syarat WHERE disambung oleh pemakainya.
const paidRows = `
		SELECT b.*, c.status AS cancel_status,
		       CASE WHEN b.status = 'CANCELLED' AND b.cancel_penalty_amount = 0 THEN 'REFUNDED'
		            WHEN EXISTS (SELECT 1 FROM booking_complaints k WHERE k.booking_id = b.id AND k.status IN ` + openComplaint + `) THEN 'HELD'
		            WHEN b.status <> 'CANCELLED' AND (` + releaseAt + ` > now() OR (c.status IS NOT NULL AND ` + isPending + `)) THEN 'HELD'
		            ELSE 'READY' END AS payout
		FROM bookings b
		LEFT JOIN LATERAL (SELECT status FROM booking_cancellations WHERE booking_id = b.id ORDER BY created_at DESC LIMIT 1) c ON true
		WHERE b.paid_at IS NOT NULL `

const paidBookings = `WITH paid AS (` + paidRows + `AND b.owner_id = $1) `

// Finance menjumlahkan pendapatan bersih owner (setelah diskon owner dan komisi) dari semua transaksi. Yang dihitung adalah pemilik
// saat booking dibuat, sama seperti analitik, laporan, dan saldo payout. Daftar transaksinya 200 yang terbaru, atau satu halaman.
func (r *Bookings) Finance(ctx context.Context, ownerID string) (f models.Finance, err error) {
	totals, err := r.pool.Query(ctx, paidBookings+`
		SELECT currency, sum(net)::bigint, sum(held)::bigint, sum(refunded)::bigint FROM (
			SELECT currency, COALESCE(sum(owner_net_amount), 0) AS net, COALESCE(sum(owner_net_amount) FILTER (WHERE payout = 'HELD'), 0) AS held,
			       COALESCE(sum(refund_amount), 0) AS refunded FROM paid GROUP BY currency
			UNION ALL
			SELECT currency, sum(owner_net_forfeit), 0, 0 FROM package_purchases WHERE owner_id = $1::uuid AND status = 'CLOSED' GROUP BY currency
			UNION ALL
			SELECT o.currency, sum(o.organizer_net), COALESCE(sum(o.organizer_net) FILTER (WHERE NOT (`+matured+`)), 0), 0`+ticketSales+`GROUP BY o.currency
			UNION ALL
			SELECT b.currency, sum(b.owner_net_amount), COALESCE(sum(b.owner_net_amount) FILTER (WHERE NOT (`+experienceMatured+`)), 0), 0`+experienceSales+`GROUP BY b.currency
		) x GROUP BY currency ORDER BY currency <> 'IDR', currency`, ownerID)
	if err != nil {
		return f, err
	}
	if f.Totals, err = pgx.CollectRows(totals, pgx.RowToStructByPos[models.Totals]); err != nil {
		return f, err
	}
	// Saat dibagi per halaman, daftarnya hanya booking yang masih berlaku: itulah yang ditampilkan tab booking.
	where, limit, offset := `WHERE archived_at IS NULL `, 200, 0
	if p := models.PagerFrom(ctx); p != nil {
		where += `AND payout <> 'REFUNDED' AND cancel_penalty_amount = 0 `
		if err := r.pool.QueryRow(ctx, paidBookings+`SELECT count(*) FROM paid `+where, ownerID).Scan(&p.Total); err != nil {
			return f, err
		}
		limit, offset = models.PageSize, p.Offset()
	}
	rows, err := r.pool.Query(ctx, paidBookings+`
		SELECT id::text, space_id::text, space_title, renter_id::text, '', start_time, end_time, duration_hours,
		       CASE WHEN payout = 'REFUNDED' THEN refund_amount ELSE owner_net_amount END, cancel_penalty_amount, currency, timezone, payment_ref_id, payout, cancel_status, created_at
		FROM paid `+where+`ORDER BY created_at DESC, id LIMIT $2 OFFSET $3`, ownerID, limit, offset)
	if err != nil {
		return f, err
	}
	f.Transactions, err = pgx.CollectRows(rows, pgx.RowToStructByPos[models.Transaction])
	return f, err
}

// HasPaidBooking mengikuti models.Booking.ShowsContact.
func (r *Bookings) HasPaidBooking(ctx context.Context, renterID, ownerID string) (ok bool, err error) {
	err = r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM bookings WHERE renter_id = $1 AND owner_id = $2 AND paid_at IS NOT NULL AND `+isActive+`)`,
		renterID, ownerID).Scan(&ok)
	return ok, err
}

// PopularSpaces: space yang paling banyak dibooking dalam 90 hari terakhir.
func (r *Bookings) PopularSpaces(ctx context.Context, limit int) ([]string, error) {
	rows, err := r.pool.Query(ctx, `SELECT space_id::text FROM bookings WHERE `+isSold+` AND paid_at > now() - interval '90 days'
		GROUP BY space_id ORDER BY count(*) DESC, space_id LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

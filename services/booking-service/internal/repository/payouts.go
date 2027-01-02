package repository

import (
	"cmp"
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"lockinspace/booking-service/internal/models"
)

var ErrPayoutNotFound = errors.New("payout tidak ditemukan")

const payoutColumns = `id::text, owner_id::text, bank_name, account_number, account_holder, currency, amount, status,
	admin_note, processed_by::text, processed_at, created_at`

func payout(row pgx.CollectableRow) (p models.Payout, err error) {
	err = row.Scan(&p.ID, &p.OwnerID, &p.BankName, &p.AccountNumber, &p.AccountHolder, &p.Currency, &p.Amount, &p.Status,
		&p.AdminNote, &p.ProcessedBy, &p.ProcessedAt, &p.CreatedAt)
	return p, err
}

// earned menjumlahkan pendapatan bersih yang sudah siap dibayarkan, dengan syarat yang sama seperti status READY di halaman Finance.
const earned = `WITH paid AS (` + paidRows + `AND b.owner_id = $1::uuid)
	SELECT currency, sum(total)::bigint AS total FROM (
		SELECT currency, COALESCE(sum(owner_net_amount) FILTER (WHERE payout = 'READY'), 0) AS total FROM paid GROUP BY currency
		UNION ALL
		SELECT currency, sum(owner_net_forfeit) FROM package_purchases WHERE owner_id = $1::uuid AND status = 'CLOSED' GROUP BY currency
		UNION ALL
		SELECT o.currency, sum(o.organizer_net)` + ticketSales + `AND ` + matured + ` GROUP BY o.currency
		UNION ALL
		SELECT b.currency, sum(b.owner_net_amount)` + experienceSales + `AND ` + experienceMatured + ` GROUP BY b.currency
	) x GROUP BY currency`

func (r *Bookings) PayoutBalances(ctx context.Context, ownerID string) ([]models.PayoutBalance, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT e.currency, greatest(e.total - COALESCE(w.withdrawn, 0), 0)::bigint FROM (`+earned+`) e
		LEFT JOIN owner_wallets w ON w.owner_id = $1::uuid AND w.currency = e.currency ORDER BY e.currency`, ownerID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.PayoutBalance])
}

// lockWallet mengunci dompet sampai transaksinya selesai.
func lockWallet(ctx context.Context, tx pgx.Tx, ownerID, currency string) (w models.Wallet, err error) {
	if _, err = tx.Exec(ctx, `INSERT INTO owner_wallets (owner_id, currency) VALUES ($1, $2) ON CONFLICT DO NOTHING`, ownerID, currency); err != nil {
		return w, err
	}
	if err = tx.QueryRow(ctx, `SELECT withdrawn FROM owner_wallets WHERE owner_id = $1 AND currency = $2 FOR UPDATE`, ownerID, currency).Scan(&w.Withdrawn); err != nil {
		return w, err
	}
	err = tx.QueryRow(ctx, `SELECT COALESCE((SELECT total FROM (`+earned+`) e WHERE currency = $2), 0)`, ownerID, currency).Scan(&w.Earned)
	return w, err
}

func saveWallet(ctx context.Context, tx pgx.Tx, ownerID, currency string, w models.Wallet) error {
	_, err := tx.Exec(ctx, `UPDATE owner_wallets SET withdrawn = $3 WHERE owner_id = $1 AND currency = $2`, ownerID, currency, w.Withdrawn)
	return err
}

// CreatePayout mengurangi saldo dan mencatat pengajuannya dalam satu transaksi.
// Status PAID berarti transfernya otomatis (simulasi), jadi tidak masuk antrean admin.
func (r *Bookings) CreatePayout(ctx context.Context, p models.Payout) (out models.Payout, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		w, err := lockWallet(ctx, tx, p.OwnerID, p.Currency)
		if err != nil {
			return err
		}
		if w, err = w.Withdraw(p.Amount); err != nil {
			return err
		}
		if err := saveWallet(ctx, tx, p.OwnerID, p.Currency, w); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `INSERT INTO payout_requests (owner_id, bank_name, account_number, account_holder, currency, amount, status, admin_note, processed_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7::varchar, $8, CASE WHEN $7::varchar = 'PAID' THEN now() END) RETURNING `+payoutColumns,
			p.OwnerID, p.BankName, p.AccountNumber, p.AccountHolder, p.Currency, p.Amount, cmp.Or(p.Status, models.PayoutPending), p.AdminNote)
		if err != nil {
			return err
		}
		out, err = pgx.CollectExactlyOneRow(rows, payout)
		return err
	})
	return out, err
}

// DecidePayout menyimpan keputusan admin. Baris payout dikunci lebih dulu, jadi dua admin yang memproses bersamaan tidak
// bisa mengembalikan saldo dua kali.
func (r *Bookings) DecidePayout(ctx context.Context, id, adminID string, d models.PayoutDecision) (out models.Payout, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT `+payoutColumns+` FROM payout_requests WHERE id = $1 FOR UPDATE`, id)
		if err != nil {
			return err
		}
		p, err := pgx.CollectExactlyOneRow(rows, payout)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrPayoutNotFound
		}
		if err != nil {
			return err
		}
		w, err := lockWallet(ctx, tx, p.OwnerID, p.Currency)
		if err != nil {
			return err
		}
		if w, err = p.Decide(w, d.Status, adminID); err != nil {
			return err
		}
		if err := saveWallet(ctx, tx, p.OwnerID, p.Currency, w); err != nil {
			return err
		}
		rows, err = tx.Query(ctx, `UPDATE payout_requests SET status = $2, admin_note = COALESCE(NULLIF($3, ''), admin_note),
			processed_by = $4, processed_at = now() WHERE id = $1 RETURNING `+payoutColumns, id, d.Status, d.Note, adminID)
		if err != nil {
			return err
		}
		out, err = pgx.CollectExactlyOneRow(rows, payout)
		return err
	})
	return out, err
}

// Payouts: ownerID dan status kosong berarti semuanya. Antrean admin menaruh yang belum selesai di atas, dari yang paling lama menunggu.
func (r *Bookings) Payouts(ctx context.Context, ownerID, status string) ([]models.Payout, error) {
	const where = ` WHERE ($1::text = '' OR owner_id::text = $1::text) AND ($2::text = '' OR status = $2::text) AND archived_at IS NULL`
	limit, offset := 200, 0
	if p := models.PagerFrom(ctx); p != nil {
		if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM payout_requests`+where, ownerID, status).Scan(&p.Total); err != nil {
			return nil, err
		}
		limit, offset = models.PageSize, p.Offset()
	}
	rows, err := r.pool.Query(ctx, `SELECT `+payoutColumns+` FROM payout_requests`+where+`
		ORDER BY CASE WHEN $1::text = '' AND status IN ('PENDING', 'PROCESSING') THEN created_at END, created_at DESC, id LIMIT $3 OFFSET $4`, ownerID, status, limit, offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, payout)
}

// Obligations menghitung booking yang belum selesai, sebagai penyewa maupun pemilik space, dan payout yang belum diputuskan.
func (r *Bookings) Obligations(ctx context.Context, userID string) (o models.Obligations, err error) {
	err = r.pool.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM bookings WHERE (renter_id = $1 OR owner_id = $1)
		          AND (`+isActive+` AND end_time > now() OR status = 'PENDING_PAYMENT' AND created_at > $2
		               OR EXISTS (SELECT 1 FROM booking_complaints k WHERE k.booking_id = bookings.id AND k.status IN `+openComplaint+`))),
		       (SELECT count(*) FROM payout_requests WHERE owner_id = $1 AND status IN ('PENDING', 'PROCESSING'))`,
		userID, time.Now().Add(-r.hold)).Scan(&o.ActiveBookings, &o.OpenPayouts)
	if err != nil {
		return o, err
	}
	// Tiket dan tur yang sudah dibayar orang lain juga menahan penyelenggaranya.
	var hosted int64
	err = r.pool.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM ticket_orders t JOIN events e ON e.id = t.event_id
		          WHERE e.organizer_id = $1 AND t.status = 'PAID' AND e.status = 'PUBLISHED' AND e.end_time > now())
		     + (SELECT count(*) FROM experience_bookings b JOIN experience_slots s ON s.id = b.slot_id JOIN experiences x ON x.id = s.experience_id
		          WHERE x.host_id = $1 AND b.status = 'PAID' AND s.slot_date >= current_date)`, userID).Scan(&hosted)
	o.ActiveBookings += hosted
	return o, err
}

// SetHostActive menghentikan penjualan tiket dan tur milik akun nonaktif. Event dijual lagi saat akunnya aktif; experience
// diterbitkan ulang oleh host sendiri.
func (r *Bookings) SetHostActive(ctx context.Context, userID string, active bool) error {
	_, err := r.pool.Exec(ctx, `
		WITH paused AS (UPDATE experiences SET status = 'PAUSED' WHERE host_id = $1 AND status = 'PUBLISHED' AND NOT $2)
		UPDATE events SET sales_paused = NOT $2 WHERE organizer_id = $1`, userID, active)
	return err
}

package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"lockinspace/booking-service/internal/models"
)

const (
	openComplaint = `('OPEN', 'AGREED', 'ESCALATED')`
	// releaseAt: kapan dana booking b cair. 3 hari sama dengan models.ReleaseDays.
	releaseAt = `greatest(COALESCE(b.checked_in_at, b.end_time) + interval '3 days', b.end_time)`
	// complainable: komplain dibuka sejak check-in (atau sesi selesai) sampai dananya cair.
	complainable = `b.paid_at IS NOT NULL AND b.status <> 'CANCELLED' AND (b.checked_in_at IS NOT NULL OR b.end_time <= now()) AND ` + releaseAt + ` > now()`

	complaintColumns = `k.id::text, b.id::text, b.space_title, b.start_time, b.currency, b.owner_net_amount + CASE WHEN k.status = 'RESOLVED' THEN k.amount ELSE 0 END,
		k.reason, k.evidence, k.status, k.proposed_amount, k.proposed_by, k.history, k.amount, k.admin_note, k.created_at, b.renter_id::text, COALESCE(b.owner_id::text, '')`
	complaintFrom = ` FROM booking_complaints k JOIN bookings b ON b.id = k.booking_id `
)

var ErrComplaintExists = errors.New("booking ini sudah pernah dikomplain")

func complaint(row pgx.CollectableRow) (c models.Complaint, err error) {
	err = row.Scan(&c.ID, &c.BookingID, &c.SpaceTitle, &c.StartTime, &c.Currency, &c.MaxAmount, &c.Reason, &c.Evidence, &c.Status,
		&c.ProposedAmount, &c.ProposedBy, &c.History, &c.Amount, &c.AdminNote, &c.CreatedAt, &c.RenterID, &c.OwnerID)
	return c, err
}

// Complainable mengembalikan bagian owner kalau booking milik renterID ini masih bisa dikomplain.
func (r *Bookings) Complainable(ctx context.Context, bookingID, renterID string) (max int64, err error) {
	err = r.pool.QueryRow(ctx, `SELECT b.owner_net_amount FROM bookings b WHERE b.id = $1 AND b.renter_id = $2 AND `+complainable+`
		AND NOT EXISTS (SELECT 1 FROM booking_cancellations c WHERE c.booking_id = b.id AND `+isPending+`)`, bookingID, renterID).Scan(&max)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrState
	}
	return max, err
}

// CreateComplaint memeriksa ulang syaratnya sambil mengunci booking, supaya dana yang sudah cair tidak bisa ditahan lagi.
func (r *Bookings) CreateComplaint(ctx context.Context, c models.Complaint) (id string, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		// Dompet owner dikunci lebih dulu: penarikan yang bersamaan menunggu, lalu melihat dana ini ditahan.
		if _, err := tx.Exec(ctx, `SELECT 1 FROM owner_wallets w JOIN bookings b ON b.owner_id = w.owner_id AND b.currency = w.currency
			WHERE b.id = $1 FOR UPDATE OF w`, c.BookingID); err != nil {
			return err
		}
		var ok bool
		err := tx.QueryRow(ctx, `SELECT true FROM bookings b WHERE b.id = $1 AND b.renter_id = $2 AND `+complainable+` FOR UPDATE`, c.BookingID, c.RenterID).Scan(&ok)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrState
		}
		if err != nil {
			return err
		}
		return tx.QueryRow(ctx, `INSERT INTO booking_complaints (booking_id, reason, evidence, proposed_amount, proposed_by, history)
			VALUES ($1, $2, $3, $4, 'customer', $5) RETURNING id::text`, c.BookingID, c.Reason, c.Evidence, c.ProposedAmount, c.History).Scan(&id)
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		err = ErrComplaintExists
	}
	return id, err
}

// Complaints: userID kosong berarti semuanya (admin); yang menunggu admin paling atas.
func (r *Bookings) Complaints(ctx context.Context, userID string) ([]models.Complaint, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+complaintColumns+complaintFrom+`
		WHERE $1 = '' OR b.renter_id::text = $1 OR b.owner_id::text = $1
		ORDER BY CASE WHEN k.status IN ('AGREED', 'ESCALATED') THEN 0 WHEN k.status = 'OPEN' THEN 1 ELSE 2 END, k.created_at DESC LIMIT 200`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, complaint)
}

func (r *Bookings) Complaint(ctx context.Context, id string) (models.Complaint, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+complaintColumns+complaintFrom+`WHERE k.id = $1`, id)
	if err != nil {
		return models.Complaint{}, err
	}
	c, err := pgx.CollectExactlyOneRow(rows, complaint)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return c, err
}

// UpdateComplaint menyimpan hasil satu langkah, hanya kalau belum diubah orang lain sejak dibaca.
func (r *Bookings) UpdateComplaint(ctx context.Context, before, after models.Complaint, entry models.ComplaintEntry) error {
	tag, err := r.pool.Exec(ctx, `UPDATE booking_complaints SET status = $2, proposed_amount = $3, proposed_by = $4,
		history = history || $5::jsonb, updated_at = now() WHERE id = $1 AND status = $6 AND proposed_amount = $7 AND proposed_by = $8`,
		before.ID, after.Status, after.ProposedAmount, after.ProposedBy, []models.ComplaintEntry{entry}, before.Status, before.ProposedAmount, before.ProposedBy)
	if err == nil && tag.RowsAffected() == 0 {
		err = ErrState
	}
	return err
}

// DecideComplaint memindahkan amount dari bagian owner ke refund booking dalam satu transaksi.
func (r *Bookings) DecideComplaint(ctx context.Context, id, adminID, status string, amount int64, note string, entry models.ComplaintEntry) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var bookingID string
		err := tx.QueryRow(ctx, `UPDATE booking_complaints SET status = $2, amount = $3, admin_note = $4, decided_by = $5,
			history = history || $6::jsonb, updated_at = now() WHERE id = $1 AND status IN ('AGREED', 'ESCALATED') RETURNING booking_id::text`,
			id, status, amount, note, adminID, []models.ComplaintEntry{entry}).Scan(&bookingID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrState
		}
		if err != nil || amount == 0 {
			return err
		}
		tag, err := tx.Exec(ctx, `UPDATE bookings SET owner_net_amount = owner_net_amount - $2, refund_amount = refund_amount + $2
			WHERE id = $1 AND status <> 'CANCELLED' AND owner_net_amount >= $2`, bookingID, amount)
		if err == nil && tag.RowsAffected() == 0 {
			err = ErrState
		}
		return err
	})
}

// EscalateStale meneruskan komplain yang terlalu lama tanpa kesepakatan ke admin.
func (r *Bookings) EscalateStale(ctx context.Context) error {
	_, err := r.pool.Exec(ctx, `UPDATE booking_complaints SET status = 'ESCALATED', updated_at = now(),
		history = history || jsonb_build_array(jsonb_build_object('by', 'system', 'action', 'ESCALATE', 'at', now()))
		WHERE status = 'OPEN' AND created_at < now() - $1::interval`, models.ComplaintTalks)
	if err != nil {
		return err
	}
	// Permintaan batal yang tidak dijawab dua hari, atau sesinya sudah mulai, diputuskan admin.
	_, err = r.pool.Exec(ctx, `UPDATE booking_cancellations c SET status = 'PENDING_ADMIN', updated_at = now() FROM bookings b
		WHERE b.id = c.booking_id AND c.status IN ('PENDING_OWNER', 'PENDING_CUSTOMER') AND (c.created_at < now() - interval '48 hours' OR b.start_time <= now())`)
	return err
}

// UncreditedComplaints: refund komplain yang belum sampai ke customer. CancellationID berisi ID komplainnya.
func (r *Bookings) UncreditedComplaints(ctx context.Context) ([]models.Refund, error) {
	rows, err := r.pool.Query(ctx, `SELECT k.id::text, b.renter_id::text, b.id::text, k.amount, b.currency, b.space_title, b.payment_method
		FROM booking_complaints k JOIN bookings b ON b.id = k.booking_id
		WHERE k.status = 'RESOLVED' AND k.amount > 0 AND k.refund_credited_at IS NULL ORDER BY k.updated_at LIMIT 100`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.Refund])
}

func (r *Bookings) MarkComplaintCredited(ctx context.Context, id string) (bool, error) {
	tag, err := r.pool.Exec(ctx, `UPDATE booking_complaints SET refund_credited_at = now() WHERE id = $1 AND refund_credited_at IS NULL`, id)
	return tag.RowsAffected() == 1, err
}

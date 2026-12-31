package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"lockinspace/booking-service/internal/models"
)

var (
	ErrPending  = errors.New("sudah ada permintaan pembatalan yang menunggu")
	ErrResolved = errors.New("permintaan pembatalan sudah diputuskan")
)

const (
	cancelColumns = `c.id::text, c.booking_id::text, c.requested_by::text, c.requester_role, c.reason, c.status,
	c.owner_approved, c.customer_approved, c.admin_resolved_by::text, c.response_note, c.created_at, c.updated_at`
	isPending = `c.status IN ('PENDING_OWNER', 'PENDING_CUSTOMER', 'PENDING_ADMIN')`
)

func cancelDest(c *models.Cancellation) []any {
	return []any{&c.ID, &c.BookingID, &c.RequestedBy, &c.RequesterRole, &c.Reason, &c.Status,
		&c.OwnerApproved, &c.CustomerApproved, &c.AdminResolvedBy, &c.ResponseNote, &c.CreatedAt, &c.UpdatedAt}
}

func scanDetail(row pgx.CollectableRow) (d models.CancellationDetail, err error) {
	err = row.Scan(append(cancelDest(&d.Cancellation), bookingDest(&d.Booking)...)...)
	return d, err
}

func (r *Bookings) details(ctx context.Context, tail string, args ...any) ([]models.CancellationDetail, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+cancelColumns+`, `+columns+`
		FROM booking_cancellations c JOIN bookings b ON b.id = c.booking_id `+tail, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanDetail)
}

func (r *Bookings) ByID(ctx context.Context, id string) (models.Booking, error) {
	return scan(r.pool.QueryRow(ctx, `SELECT `+columns+` FROM bookings b WHERE id = $1`, id))
}

func (r *Bookings) Cancellation(ctx context.Context, id string) (models.CancellationDetail, error) {
	list, err := r.details(ctx, `WHERE c.id = $1`, id)
	if err == nil && len(list) == 0 {
		err = ErrNotFound
	}
	if err != nil {
		return models.CancellationDetail{}, err
	}
	return list[0], nil
}

// PendingAdmin mengembalikan permintaan yang menunggu keputusan admin, yang terlama lebih dulu.
func (r *Bookings) PendingAdmin(ctx context.Context) ([]models.CancellationDetail, error) {
	return r.details(ctx, `WHERE c.status = 'PENDING_ADMIN' ORDER BY c.created_at`)
}

// CancellationsByOwner mendahulukan permintaan yang masih menunggu. Pemiliknya adalah pemilik saat booking dibuat, yang menerima uangnya.
func (r *Bookings) CancellationsByOwner(ctx context.Context, ownerID string) ([]models.CancellationDetail, error) {
	return r.details(ctx, `WHERE b.owner_id = $1 ORDER BY `+isPending+` DESC, c.created_at DESC LIMIT 200`, ownerID)
}

// LatestCancellations mengembalikan permintaan terakhir per booking.
func (r *Bookings) LatestCancellations(ctx context.Context, bookingIDs []string) (map[string]*models.Cancellation, error) {
	rows, err := r.pool.Query(ctx, `SELECT DISTINCT ON (c.booking_id) `+cancelColumns+`
		FROM booking_cancellations c WHERE c.booking_id = ANY($1::uuid[]) ORDER BY c.booking_id, c.created_at DESC`, bookingIDs)
	if err != nil {
		return nil, err
	}
	out := map[string]*models.Cancellation{}
	var c models.Cancellation
	_, err = pgx.ForEachRow(rows, cancelDest(&c), func() error {
		copied := c
		out[c.BookingID] = &copied
		return nil
	})
	return out, err
}

// RequestCancellation hanya berlaku untuk booking yang sudah dibayar dan sesinya belum selesai.
func (r *Bookings) RequestCancellation(ctx context.Context, in models.Cancellation) (out models.Cancellation, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var ok bool
		if err := tx.QueryRow(ctx,
			`SELECT `+isActive+` AND end_time > now() FROM bookings WHERE id = $1 FOR UPDATE`, in.BookingID).Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return ErrState
		}
		return tx.QueryRow(ctx,
			`INSERT INTO booking_cancellations AS c (booking_id, requested_by, requester_role, reason, status, owner_approved, customer_approved)
			 VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING `+cancelColumns,
			in.BookingID, in.RequestedBy, in.RequesterRole, in.Reason, in.Status, in.OwnerApproved, in.CustomerApproved).
			Scan(cancelDest(&out)...)
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return out, ErrPending
	}
	return out, err
}

// Resolve menyimpan jawaban responder. Jika disetujui, booking batal dalam transaksi yang sama sehingga
// slotnya langsung bisa dipakai orang lain. Jawaban kedua untuk permintaan yang sama ditolak.
func (r *Bookings) Resolve(ctx context.Context, d models.CancellationDetail, responder, actorID string, approve bool, note string) (out models.Cancellation, err error) {
	status := models.CancelRejected
	if approve {
		status = models.CancelApproved
	}
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		// Booking dikunci lebih dulu, sama seperti di RequestCancellation, supaya keduanya tidak saling menunggu.
		if _, err := tx.Exec(ctx, `SELECT 1 FROM bookings WHERE id = $1 FOR UPDATE`, d.BookingID); err != nil {
			return err
		}
		err := tx.QueryRow(ctx,
			`UPDATE booking_cancellations AS c SET status = $3, updated_at = now(),
			   owner_approved    = CASE WHEN $4 = 'spaceowner' THEN $5 ELSE owner_approved END,
			   customer_approved = CASE WHEN $4 = 'customer' THEN $5 ELSE customer_approved END,
			   admin_resolved_by = CASE WHEN $4 = 'admin' THEN $6::uuid END,
			   response_note     = NULLIF($7::text, '')
			 WHERE id = $1 AND status = $2 RETURNING `+cancelColumns,
			d.ID, d.Status, status, responder, approve, actorID, note).Scan(cancelDest(&out)...)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResolved
		}
		if err != nil || !approve {
			return err
		}
		return closeBooking(ctx, tx, d.ID, d.Booking, models.Settlement{RefundAmount: d.Booking.AgreedRefund()})
	})
	return out, err
}

// closeBooking membatalkan booking lunas dan mencatat pembagian uangnya. Pendapatan owner tinggal dendanya, tanpa komisi.
// Refund 0 langsung ditandai selesai karena tidak ada yang perlu dikirim ke saldo.
func closeBooking(ctx context.Context, tx pgx.Tx, cancellationID string, b models.Booking, s models.Settlement) error {
	tag, err := tx.Exec(ctx, `UPDATE bookings SET status = 'CANCELLED', cancel_penalty_amount = $2::bigint, owner_net_amount = $2::bigint,
		commission_amount = 0, refund_amount = $3, cancelled_at = now() WHERE id = $1 AND `+isActive, b.ID, s.PenaltyAmount, s.RefundAmount)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrState
	}
	// Jam paket kembali. Kalau yang membatalkan bukan customer, jamnya ditandai supaya di-refund bila tidak sempat terpakai.
	if _, err := tx.Exec(ctx, `UPDATE package_purchases p SET hours_used = p.hours_used - b.package_hours,
		blocked_hours = p.blocked_hours + CASE WHEN c.requester_role = 'customer' THEN 0 ELSE b.package_hours END
		FROM bookings b, booking_cancellations c WHERE b.id = $1 AND c.id = $2 AND p.id = b.package_id`, b.ID, cancellationID); err != nil {
		return err
	}
	if s.RefundAmount == 0 {
		_, err = tx.Exec(ctx, `UPDATE booking_cancellations SET refund_credited_at = now() WHERE id = $1`, cancellationID)
	}
	return err
}

// CancelByRenter membatalkan booking milik customer sesuai s, tanpa menunggu persetujuan. Permintaan yang masih menunggu ikut selesai kalau
// customer sendiri yang mengajukannya; permintaan dari pemilik space harus dijawab dulu, karena itu tidak dikenai denda.
func (r *Bookings) CancelByRenter(ctx context.Context, b models.Booking, s models.Settlement, reason string) (id string, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		lockErr := lockActive(ctx, tx, b)
		if lockErr != nil && !errors.Is(lockErr, ErrPending) {
			return lockErr
		}
		if lockErr != nil {
			err := tx.QueryRow(ctx, `UPDATE booking_cancellations AS c SET status = 'APPROVED', updated_at = now()
				WHERE c.booking_id = $1 AND c.requester_role = 'customer' AND `+isPending+` RETURNING c.id::text`, b.ID).Scan(&id)
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrPending
			}
			if err != nil {
				return err
			}
		} else if err := tx.QueryRow(ctx,
			`INSERT INTO booking_cancellations (booking_id, requested_by, requester_role, reason, status, customer_approved)
			 VALUES ($1, $2, 'customer', $3, 'APPROVED', true) RETURNING id::text`, b.ID, b.RenterID, reason).Scan(&id); err != nil {
			return err
		}
		return closeBooking(ctx, tx, id, b, s)
	})
	return id, err
}

// EscalateFor mengalihkan ke admin semua permintaan yang menunggu jawaban user ini.
func (r *Bookings) EscalateFor(ctx context.Context, userID string) ([]models.CancellationDetail, error) {
	rows, err := r.pool.Query(ctx,
		`UPDATE booking_cancellations c SET status = 'PENDING_ADMIN', updated_at = now() FROM bookings b
		 WHERE b.id = c.booking_id AND ((c.status = 'PENDING_CUSTOMER' AND b.renter_id = $1)
		    OR (c.status = 'PENDING_OWNER' AND b.owner_id = $1))
		 RETURNING `+cancelColumns+`, `+columns, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanDetail)
}

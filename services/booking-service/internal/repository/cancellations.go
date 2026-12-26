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
	c.owner_approved, c.customer_approved, c.admin_resolved_by::text, c.created_at, c.updated_at`
	bookingColumns = `b.id::text, b.space_id::text, COALESCE(b.room_id, b.space_id)::text, b.space_title, b.renter_id::text, b.start_time, b.end_time,
	b.duration_hours, b.total_price, b.currency, b.timezone, b.status, b.payment_ref_id, b.created_at`
	isPending = `c.status IN ('PENDING_OWNER', 'PENDING_CUSTOMER', 'PENDING_ADMIN')`
)

func cancelDest(c *models.Cancellation) []any {
	return []any{&c.ID, &c.BookingID, &c.RequestedBy, &c.RequesterRole, &c.Reason, &c.Status,
		&c.OwnerApproved, &c.CustomerApproved, &c.AdminResolvedBy, &c.CreatedAt, &c.UpdatedAt}
}

func scanDetail(row pgx.CollectableRow) (d models.CancellationDetail, err error) {
	b := &d.Booking
	err = row.Scan(append(cancelDest(&d.Cancellation), &b.ID, &b.SpaceID, &b.RoomID, &b.SpaceTitle, &b.RenterID, &b.StartTime, &b.EndTime,
		&b.DurationHours, &b.TotalPrice, &b.Currency, &b.Timezone, &b.Status, &b.PaymentRefID, &b.CreatedAt)...)
	return d, err
}

func (r *Bookings) details(ctx context.Context, tail string, args ...any) ([]models.CancellationDetail, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+cancelColumns+`, `+bookingColumns+`
		FROM booking_cancellations c JOIN bookings b ON b.id = c.booking_id `+tail, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanDetail)
}

func (r *Bookings) ByID(ctx context.Context, id string) (models.Booking, error) {
	return scan(r.pool.QueryRow(ctx, `SELECT `+columns+` FROM bookings WHERE id = $1`, id))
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

// CancellationsBySpaces mendahulukan permintaan yang masih menunggu.
func (r *Bookings) CancellationsBySpaces(ctx context.Context, spaceIDs []string) ([]models.CancellationDetail, error) {
	return r.details(ctx, `WHERE b.space_id = ANY($1::uuid[]) ORDER BY `+isPending+` DESC, c.created_at DESC LIMIT 200`, spaceIDs)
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
			`SELECT status = 'CONFIRMED' AND end_time > now() FROM bookings WHERE id = $1 FOR UPDATE`, in.BookingID).Scan(&ok); err != nil {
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
func (r *Bookings) Resolve(ctx context.Context, d models.CancellationDetail, responder, actorID string, approve bool) (out models.Cancellation, err error) {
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
			   admin_resolved_by = CASE WHEN $4 = 'admin' THEN $6::uuid END
			 WHERE id = $1 AND status = $2 RETURNING `+cancelColumns,
			d.ID, d.Status, status, responder, approve, actorID).Scan(cancelDest(&out)...)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResolved
		}
		if err != nil || !approve {
			return err
		}
		tag, err := tx.Exec(ctx, `UPDATE bookings SET status = 'CANCELLED' WHERE id = $1 AND status = 'CONFIRMED'`, d.BookingID)
		if err == nil && tag.RowsAffected() == 0 {
			err = ErrState
		}
		return err
	})
	return out, err
}

// EscalateFor mengalihkan ke admin semua permintaan yang menunggu jawaban user ini.
// ownedSpaces adalah space milik user tersebut.
func (r *Bookings) EscalateFor(ctx context.Context, userID string, ownedSpaces []string) ([]models.CancellationDetail, error) {
	rows, err := r.pool.Query(ctx,
		`UPDATE booking_cancellations c SET status = 'PENDING_ADMIN', updated_at = now() FROM bookings b
		 WHERE b.id = c.booking_id AND ((c.status = 'PENDING_CUSTOMER' AND b.renter_id = $1)
		    OR (c.status = 'PENDING_OWNER' AND b.space_id = ANY($2::uuid[])))
		 RETURNING `+cancelColumns+`, `+bookingColumns, userID, ownedSpaces)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanDetail)
}

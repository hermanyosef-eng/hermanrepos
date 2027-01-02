package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"lockinspace/booking-service/internal/models"
)

const packageColumns = `id::text, owner_id::text, title, currency, is_active, space_id::text, room_id::text, name, hours, price, valid_days, days, from_hour, to_hour`

func scanPackage(row pgx.CollectableRow) (p models.Package, err error) {
	err = row.Scan(&p.ID, &p.OwnerID, &p.Title, &p.Currency, &p.IsActive, &p.SpaceID, &p.RoomID, &p.Name, &p.Hours, &p.Price, &p.ValidDays,
		&p.Days, &p.FromHour, &p.ToHour)
	return p, err
}

const purchaseColumns = `p.id::text, p.package_id::text, p.renter_id::text, p.owner_id::text, p.space_id::text, p.room_id::text, p.title, p.name,
	p.hours_total, p.hours_used, p.blocked_hours, p.price, p.admin_fee, (p.tax_rate * 10000)::bigint, p.tax_amount, p.card_fee, p.total,
	(p.commission_rate * 10000)::bigint, p.currency, p.valid_days, p.days, p.from_hour, p.to_hour, p.payment_method,
	COALESCE(p.payment_ref_id, ''), p.payment_url, p.status, p.expires_at, p.refund_amount, p.created_at`

func scanPurchase(row pgx.Row) (p models.Purchase, err error) {
	err = row.Scan(&p.ID, &p.PackageID, &p.RenterID, &p.OwnerID, &p.SpaceID, &p.RoomID, &p.Title, &p.Name,
		&p.HoursTotal, &p.HoursUsed, &p.BlockedHours, &p.Price, &p.AdminFee, &p.TaxRate, &p.TaxAmount, &p.CardFee, &p.Total,
		&p.Commission, &p.Currency, &p.ValidDays, &p.Days, &p.FromHour, &p.ToHour, &p.Method,
		&p.PaymentRef, &p.PaymentURL, &p.Status, &p.ExpiresAt, &p.Refund, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return p, err
}

func (r *Bookings) packages(ctx context.Context, where string, arg string) ([]models.Package, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+packageColumns+` FROM hour_packages WHERE `+where+` ORDER BY created_at DESC, id`, arg)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanPackage)
}

func (r *Bookings) OwnerPackages(ctx context.Context, ownerID string) ([]models.Package, error) {
	return r.packages(ctx, `owner_id = $1`, ownerID)
}

func (r *Bookings) SpacePackages(ctx context.Context, spaceID string) ([]models.Package, error) {
	return r.packages(ctx, `is_active AND space_id = $1`, spaceID)
}

func (r *Bookings) Package(ctx context.Context, id string) (models.Package, error) {
	list, err := r.packages(ctx, `id::text = $1`, id)
	if err == nil && len(list) == 0 {
		err = ErrNotFound
	}
	if err != nil {
		return models.Package{}, err
	}
	return list[0], nil
}

func (r *Bookings) CreatePackage(ctx context.Context, p models.Package) (models.Package, error) {
	err := r.pool.QueryRow(ctx, `INSERT INTO hour_packages (owner_id, space_id, room_id, title, name, hours, price, currency, valid_days, days, from_hour, to_hour)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) RETURNING id::text, is_active`,
		p.OwnerID, p.SpaceID, p.RoomID, p.Title, p.Name, p.Hours, p.Price, p.Currency, p.ValidDays, p.Days, p.FromHour, p.ToHour).Scan(&p.ID, &p.IsActive)
	return p, err
}

// SetPackageActive menghentikan atau membuka penjualan. Yang sudah dibeli tetap berlaku.
func (r *Bookings) SetPackageActive(ctx context.Context, ownerID, id string, active bool) error {
	tag, err := r.pool.Exec(ctx, `UPDATE hour_packages SET is_active = $3 WHERE id::text = $2 AND owner_id = $1`, ownerID, id, active)
	if err == nil && tag.RowsAffected() == 0 {
		err = ErrNotFound
	}
	return err
}

// CommissionFor adalah tier komisi owner saat ini; dikunci di pembelian paket.
func (r *Bookings) CommissionFor(ctx context.Context, ownerID, currency string) (models.Rate, error) {
	tiers, err := tiersOf(ctx, r.pool, currency)
	if err != nil {
		return 0, err
	}
	revenue, err := revenue30(ctx, r.pool, ownerID, currency)
	return models.RateFor(tiers, revenue), err
}

func (r *Bookings) Purchase(ctx context.Context, id string) (models.Purchase, error) {
	return scanPurchase(r.pool.QueryRow(ctx, `SELECT `+purchaseColumns+` FROM package_purchases p WHERE p.id::text = $1`, id))
}

// Purchases: pembelian yang pernah lunas, ditambah yang masih menunggu pembayaran.
func (r *Bookings) Purchases(ctx context.Context, renterID string) ([]models.Purchase, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+purchaseColumns+` FROM package_purchases p
		WHERE p.renter_id = $1 AND p.status <> 'CANCELLED' ORDER BY p.created_at DESC LIMIT 100`, renterID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.Purchase, error) { return scanPurchase(row) })
}

// AddPurchase menyimpan pembelian yang belum dibayar. Kunci yang sama mengembalikan pembelian pertamanya.
func (r *Bookings) AddPurchase(ctx context.Context, p models.Purchase, key string) (out models.Purchase, err error) {
	var id string
	err = r.pool.QueryRow(ctx, `INSERT INTO package_purchases (package_id, renter_id, owner_id, space_id, room_id, title, name, hours_total, price,
			admin_fee, tax_rate, tax_amount, card_fee, total, commission_rate, currency, valid_days, days, from_hour, to_hour, payment_method, idempotency_key)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11::bigint / 10000.0, $12, $13, $14, $15::bigint / 10000.0, $16, $17, $18, $19, $20, $21, NULLIF($22, ''))
		ON CONFLICT (renter_id, idempotency_key) DO NOTHING RETURNING id::text`,
		p.PackageID, p.RenterID, p.OwnerID, p.SpaceID, p.RoomID, p.Title, p.Name, p.HoursTotal, p.Price, p.AdminFee, int64(p.TaxRate), p.TaxAmount,
		p.CardFee, p.Total, int64(p.Commission), p.Currency, p.ValidDays, p.Days, p.FromHour, p.ToHour, p.Method, key).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		out, err = scanPurchase(r.pool.QueryRow(ctx, `SELECT `+purchaseColumns+` FROM package_purchases p WHERE p.renter_id = $1 AND p.idempotency_key = $2`, p.RenterID, key))
		if err == nil {
			err = ErrRepeated
		}
		return out, err
	}
	if err != nil {
		return out, err
	}
	return r.Purchase(ctx, id)
}

func (r *Bookings) SetPurchasePayment(ctx context.Context, id, ref, url string) error {
	_, err := r.pool.Exec(ctx, `UPDATE package_purchases SET payment_ref_id = $2, payment_url = $3 WHERE id = $1`, id, ref, url)
	return err
}

func (r *Bookings) CancelPurchase(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `UPDATE package_purchases SET status = 'CANCELLED', idempotency_key = NULL WHERE id = $1 AND status = 'PENDING'`, id)
	return err
}

// ApplyPurchase mencatat hasil pembayaran paket. Uang yang masuk sesudah pembeliannya dibatalkan langsung jadi refund.
func (r *Bookings) ApplyPurchase(ctx context.Context, id, ref string, amount int64, currency string, paid bool) (p models.Purchase, changed bool, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if p, err = scanPurchase(tx.QueryRow(ctx, `SELECT `+purchaseColumns+` FROM package_purchases p WHERE p.id::text = $1 FOR UPDATE`, id)); err != nil {
			return err
		}
		if p.PaymentRef != ref || p.Total != amount || p.Currency != currency {
			return ErrState
		}
		var sql string
		switch {
		case p.Status == models.PurchasePending && paid:
			sql, p.Status = `status = 'ACTIVE', paid_at = now(), expires_at = now() + make_interval(days => valid_days)`, models.PurchaseActive
		case p.Status == models.PurchasePending:
			sql, p.Status = `status = 'CANCELLED', idempotency_key = NULL`, models.PurchaseCancelled
		case p.Status == models.PurchaseCancelled && paid:
			sql, p.Status = `status = 'REFUNDED', paid_at = now(), refund_amount = total`, models.PurchaseRefunded
		default:
			return nil
		}
		changed = true
		_, err := tx.Exec(ctx, `UPDATE package_purchases SET `+sql+` WHERE id::text = $1`, id)
		return err
	})
	return p, changed, err
}

// ExpiredPurchases: paket yang masa berlakunya habis dan belum ditutup.
func (r *Bookings) ExpiredPurchases(ctx context.Context) ([]models.Purchase, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+purchaseColumns+` FROM package_purchases p WHERE p.status = 'ACTIVE' AND p.expires_at <= $1 LIMIT 100`, time.Now())
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.Purchase, error) { return scanPurchase(row) })
}

// ClosePurchase menyimpan pembagian sisa jam. used memastikan jamnya tidak berubah sejak dihitung.
func (r *Bookings) ClosePurchase(ctx context.Context, id string, used int, refund, ownerNet int64) error {
	_, err := r.pool.Exec(ctx, `UPDATE package_purchases SET status = 'CLOSED', closed_at = now(), refund_amount = $3, owner_net_forfeit = $4
		WHERE id = $1 AND status = 'ACTIVE' AND hours_used = $2`, id, used, refund, ownerNet)
	return err
}

func (r *Bookings) UncreditedPurchases(ctx context.Context) ([]models.Purchase, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+purchaseColumns+` FROM package_purchases p WHERE p.refund_amount > 0 AND p.refund_credited_at IS NULL LIMIT 100`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.Purchase, error) { return scanPurchase(row) })
}

func (r *Bookings) MarkPurchaseCredited(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `UPDATE package_purchases SET refund_credited_at = now() WHERE id = $1`, id)
	return err
}

// CreateFromPackage memotong jam paket dan membuat booking yang langsung lunas dalam satu transaksi.
func (r *Bookings) CreateFromPackage(ctx context.Context, b models.Booking, purchaseID, voucherCode string, buffer time.Duration) (out models.Booking, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if out, err = r.checkRenter(ctx, tx, b); err != nil {
			return err
		}
		if err := lockRoom(ctx, tx, b.RoomID); err != nil {
			return err
		}
		if err := r.clearSlot(ctx, tx, b, voucherCode, buffer); err != nil {
			return err
		}
		if err := checkBlackout(ctx, tx, b, buffer); err != nil {
			return err
		}
		p, err := scanPurchase(tx.QueryRow(ctx, `UPDATE package_purchases p SET hours_used = p.hours_used + $3
			WHERE p.id::text = $1 AND p.renter_id = $2 AND p.status = 'ACTIVE' AND p.hours_total - p.hours_used >= $3 AND p.expires_at > $4
			RETURNING `+purchaseColumns, purchaseID, b.RenterID, b.DurationHours, b.StartTime))
		if errors.Is(err, ErrNotFound) {
			return models.ErrPackageHours
		}
		if err != nil {
			return err
		}
		rent, tax := p.Share(p.Price, b.DurationHours), p.Share(p.TaxAmount, b.DurationHours)
		commission := p.Commission.Of(rent)
		out, err = scan(tx.QueryRow(ctx,
			`INSERT INTO bookings AS b (space_id, room_id, space_title, renter_id, start_time, end_time, duration_hours, currency, timezone,
			   owner_id, subtotal_amount, discount_amount, admin_fee_amount, tax_rate, tax_amount, total_price, total_paid_amount,
			   commission_rate, commission_amount, owner_net_amount, reschedule_deadline_days, cancel_free_days_before, late_cancel_penalty_percent,
			   original_start_at, idempotency_key, payment_method, package_id, package_rent, package_tax, package_hours,
			   status, paid_at, payment_ref_id, invoice_number, checkin_token)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8::text, $9::text, $10, $11, 0, 0, $12::bigint / 10000.0, $13, $11::bigint + $13::bigint, $11::bigint + $13::bigint,
			   $14::bigint / 10000.0, $15, $11::bigint - $15::bigint, $16, $17, $18::bigint / 100.0, $5, NULLIF($19, ''), 'package', $20, $11, $13, $7,
			   'CONFIRMED', now(), 'PKG-' || gen_random_uuid()::text, next_invoice_number($8::text, now() AT TIME ZONE $9::text), $21)
			 RETURNING `+columns,
			b.SpaceID, b.RoomID, b.SpaceTitle, b.RenterID, b.StartTime, b.EndTime, b.DurationHours, b.Currency, b.Timezone,
			p.OwnerID, rent, int64(p.TaxRate), tax, int64(p.Commission), commission,
			b.RescheduleDeadlineDays, b.CancelFreeDaysBefore, int64(b.LateCancelPenaltyPercent), b.IdempotencyKey, p.ID, newCheckinToken()))
		return err
	})
	return out, overlap(err)
}

// extend memperpanjang booking sampai end di dalam transaksi yang sudah mengunci booking-nya.
func (r *Bookings) extend(ctx context.Context, tx pgx.Tx, b models.Booking, end time.Time, buffer time.Duration) error {
	if err := lockRoom(ctx, tx, b.RoomID); err != nil {
		return err
	}
	longer := b
	longer.EndTime = end
	if err := r.clearSlot(ctx, tx, longer, "", buffer); err != nil {
		return err
	}
	if err := checkBlackout(ctx, tx, longer, buffer); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE bookings SET end_time = $2, duration_hours = duration_hours + $3 WHERE id = $1`, b.ID, end, int(end.Sub(b.EndTime)/time.Hour)); err != nil {
		return err
	}
	return dropScheduleCharges(ctx, tx, b.ID)
}

// CanExtend memeriksa jam tambahannya masih kosong sebelum ditagih, tanpa mengubah booking.
func (r *Bookings) CanExtend(ctx context.Context, id string, end time.Time, buffer time.Duration) error {
	return overlap(pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		b, err := lockBooking(ctx, tx, id)
		if err != nil {
			return err
		}
		if err := lockRoom(ctx, tx, b.RoomID); err != nil {
			return err
		}
		longer := b
		longer.EndTime = end
		if err := r.clearSlot(ctx, tx, longer, "", buffer); err != nil {
			return err
		}
		return checkBlackout(ctx, tx, longer, buffer)
	}))
}

// ExtendFromPackage menambah jam dengan jam paket: potong jam dan perpanjang booking dalam satu transaksi.
func (r *Bookings) ExtendFromPackage(ctx context.Context, id, purchaseID string, hours int, buffer time.Duration) (out models.Booking, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		b, err := lockBooking(ctx, tx, id)
		if err != nil {
			return err
		}
		if err := changeable(ctx, tx, b); err != nil {
			return err
		}
		end := b.EndTime.Add(time.Duration(hours) * time.Hour)
		p, err := scanPurchase(tx.QueryRow(ctx, `UPDATE package_purchases p SET hours_used = p.hours_used + $3
			FROM bookings b WHERE p.id::text = $1 AND b.id = $4 AND p.renter_id = b.renter_id AND p.room_id = COALESCE(b.room_id, b.space_id)
			  AND (b.package_id IS NULL OR b.package_id = p.id)
			  AND p.status = 'ACTIVE' AND p.hours_total - p.hours_used >= $3 AND p.expires_at > $2
			RETURNING `+purchaseColumns, purchaseID, b.EndTime, hours, b.ID))
		if errors.Is(err, ErrNotFound) {
			return models.ErrPackageHours
		}
		if err != nil {
			return err
		}
		if err := r.extend(ctx, tx, b, end, buffer); err != nil {
			return err
		}
		rent, tax := p.Share(p.Price, hours), p.Share(p.TaxAmount, hours)
		commission := p.Commission.Of(rent)
		if _, err := tx.Exec(ctx, `UPDATE bookings SET package_id = $2, package_hours = package_hours + $3, package_rent = package_rent + $4,
			package_tax = package_tax + $5, subtotal_amount = subtotal_amount + $4, tax_amount = tax_amount + $5,
			total_price = total_price + $4 + $5, total_paid_amount = total_paid_amount + $4 + $5,
			commission_amount = commission_amount + $6, owner_net_amount = owner_net_amount + $4 - $6 WHERE id = $1`,
			b.ID, p.ID, hours, rent, tax, commission); err != nil {
			return err
		}
		out, err = scan(tx.QueryRow(ctx, `SELECT `+columns+` FROM bookings b WHERE id = $1`, b.ID))
		return err
	})
	return out, overlap(err)
}

func (r *Bookings) BookingPurchase(ctx context.Context, bookingID string) (models.Purchase, error) {
	return scanPurchase(r.pool.QueryRow(ctx, `SELECT `+purchaseColumns+` FROM package_purchases p JOIN bookings b ON b.package_id = p.id WHERE b.id = $1`, bookingID))
}

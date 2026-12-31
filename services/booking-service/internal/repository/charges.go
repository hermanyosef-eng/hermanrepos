package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"lockinspace/booking-service/internal/models"
)

const chargeColumns = `c.id::text, c.booking_id::text, c.kind, c.lines, c.rent_amount, c.addon_amount, c.tax_amount, c.card_fee_amount, c.total,
	c.commission, c.owner_net, c.currency, c.payment_method, COALESCE(c.payment_ref_id, ''), COALESCE(c.payment_url, ''), c.status,
	c.new_start, c.new_end, c.served_at, c.created_at`

// storedLine menyimpan batas stok bersama baris pesanan, yang tidak dikirim ke client.
type storedLine struct {
	models.AddonLine
	Stock *int `json:"stock_limit"`
}

func chargeDest(c *models.Charge, lines *[]storedLine) []any {
	return []any{&c.ID, &c.BookingID, &c.Kind, lines, &c.RentAmount, &c.AddonAmount, &c.TaxAmount, &c.CardFeeAmount, &c.Total,
		&c.Commission, &c.OwnerNet, &c.Currency, &c.Method, &c.PaymentRef, &c.PaymentURL, &c.Status, &c.NewStart, &c.NewEnd, &c.ServedAt, &c.CreatedAt}
}

func unpack(c *models.Charge, lines []storedLine) {
	c.Lines = make([]models.AddonLine, len(lines))
	for i, l := range lines {
		c.Lines[i], c.Lines[i].StockQty = l.AddonLine, l.Stock
	}
}

func scanCharge(row pgx.Row) (c models.Charge, err error) {
	var lines []storedLine
	err = row.Scan(chargeDest(&c, &lines)...)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	unpack(&c, lines)
	return c, err
}

func (r *Bookings) charges(ctx context.Context, sql string, args ...any) ([]models.Charge, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+chargeColumns+` FROM booking_charges c `+sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.Charge, error) { return scanCharge(row) })
}

func (r *Bookings) Charges(ctx context.Context, bookingID string) ([]models.Charge, error) {
	return r.charges(ctx, `WHERE c.booking_id = $1 ORDER BY c.created_at DESC`, bookingID)
}

func (r *Bookings) Charge(ctx context.Context, id string) (models.Charge, error) {
	return scanCharge(r.pool.QueryRow(ctx, `SELECT `+chargeColumns+` FROM booking_charges c WHERE c.id = $1`, id))
}

// lockBooking mengantrekan perubahan satu booking: antrean room dulu, baru barisnya.
func lockBooking(ctx context.Context, tx pgx.Tx, id string) (models.Booking, error) {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended((`+roomID+`)::text, 0)) FROM bookings WHERE id = $1`, id); err != nil {
		return models.Booking{}, err
	}
	return scan(tx.QueryRow(ctx, `SELECT `+columns+` FROM bookings b WHERE id = $1 FOR UPDATE`, id))
}

// changeable: booking lunas tanpa permintaan pembatalan yang menunggu.
func changeable(ctx context.Context, tx pgx.Tx, b models.Booking) error {
	if b.Status != models.StatusConfirmed && b.Status != models.StatusCheckedIn {
		return ErrState
	}
	var pending bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM booking_cancellations c WHERE c.booking_id = $1 AND `+isPending+`)`, b.ID).Scan(&pending); err != nil {
		return err
	}
	if pending {
		return ErrPending
	}
	return nil
}

// AddCharge menyimpan tagihan yang belum dibayar dan menahan stoknya selama batas waktu bayar. Kunci yang sama
// mengembalikan tagihan pertamanya dengan ErrRepeated.
func (r *Bookings) AddCharge(ctx context.Context, in models.Charge) (out models.Charge, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		b, err := lockBooking(ctx, tx, in.BookingID)
		if err != nil {
			return err
		}
		if in.Key != "" {
			out, err = scanCharge(tx.QueryRow(ctx, `SELECT `+chargeColumns+` FROM booking_charges c WHERE booking_id = $1 AND idempotency_key = $2`, b.ID, in.Key))
			if err == nil {
				return ErrRepeated
			}
			if !errors.Is(err, ErrNotFound) {
				return err
			}
		}
		if err := changeable(ctx, tx, b); err != nil {
			return err
		}
		stored := make([]storedLine, len(in.Lines))
		if len(in.Lines) > 0 {
			if err := lockAddons(ctx, tx, b.SpaceID); err != nil {
				return err
			}
		}
		for i, l := range in.Lines {
			stored[i] = storedLine{l, l.StockQty}
			if l.StockQty != nil {
				used, err := r.addonUsed(ctx, tx, b, l, l.StockSetAt, "")
				if err != nil {
					return err
				}
				// Barang sewaan yang sudah dipegang booking ini ikut mengurangi stok.
				if used+l.Quantity > *l.StockQty {
					return models.ErrAddonStock
				}
			}
		}
		out, err = scanCharge(tx.QueryRow(ctx, `INSERT INTO booking_charges AS c (booking_id, kind, lines, rent_amount, addon_amount, tax_amount,
			card_fee_amount, total, commission, owner_net, currency, payment_method, new_start, new_end, idempotency_key)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, NULLIF($15, '')) RETURNING `+chargeColumns,
			b.ID, in.Kind, stored, in.RentAmount, in.AddonAmount, in.TaxAmount, in.CardFeeAmount, in.Total, in.Commission, in.OwnerNet,
			in.Currency, in.Method, in.NewStart, in.NewEnd, in.Key))
		return err
	})
	return out, err
}

func (r *Bookings) SetChargePayment(ctx context.Context, id, ref, url string) error {
	_, err := r.pool.Exec(ctx, `UPDATE booking_charges SET payment_ref_id = $2, payment_url = $3 WHERE id = $1`, id, ref, url)
	return err
}

func (r *Bookings) CancelCharge(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `UPDATE booking_charges SET status = 'CANCELLED', idempotency_key = NULL WHERE id = $1 AND status = 'PENDING'`, id)
	return err
}

// fold menambahkan (sign 1) atau mengembalikan (sign -1) nilai tagihan ke booking dan daftar itemnya.
func fold(ctx context.Context, tx pgx.Tx, c models.Charge, sign int64) error {
	if _, err := tx.Exec(ctx, `UPDATE bookings SET subtotal_amount = subtotal_amount + $2, addon_amount = addon_amount + $3,
		tax_amount = tax_amount + $4, card_fee_amount = card_fee_amount + $5, total_price = total_price + $6,
		total_paid_amount = total_paid_amount + $6, commission_amount = commission_amount + $7, owner_net_amount = owner_net_amount + $8
		WHERE id = $1`, c.BookingID, sign*c.RentAmount, sign*c.AddonAmount, sign*c.TaxAmount, sign*c.CardFeeAmount, sign*c.Total,
		sign*c.Commission, sign*c.OwnerNet); err != nil {
		return err
	}
	for _, l := range c.Lines {
		var err error
		if sign > 0 {
			_, err = tx.Exec(ctx, `INSERT INTO booking_addons AS a (booking_id, addon_id, name, addon_type, pricing_unit, unit_price, quantity, amount, stock_limit)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
				ON CONFLICT (booking_id, addon_id) DO UPDATE SET quantity = a.quantity + EXCLUDED.quantity, amount = a.amount + EXCLUDED.amount`,
				c.BookingID, l.AddonID, l.Name, l.Type, l.Unit, l.UnitPrice, l.Quantity, l.Amount, l.StockQty)
		} else if _, err = tx.Exec(ctx, `DELETE FROM booking_addons WHERE booking_id = $1 AND addon_id = $2 AND quantity <= $3`,
			c.BookingID, l.AddonID, l.Quantity); err == nil {
			_, err = tx.Exec(ctx, `UPDATE booking_addons SET quantity = quantity - $3, amount = amount - $4 WHERE booking_id = $1 AND addon_id = $2 AND quantity > $3`,
				c.BookingID, l.AddonID, l.Quantity, l.Amount)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// ApplyCharge mencatat hasil pembayaran tagihan. changed false berarti webhook yang sama datang lagi. Uang yang masuk
// tetapi tidak bisa dipakai lagi (lewat batas, booking batal, jadwal baru terisi) membuat tagihannya REFUNDED.
func (r *Bookings) ApplyCharge(ctx context.Context, id, ref string, amount int64, currency string, paid bool, buffer func(models.Booking) time.Duration) (c models.Charge, b models.Booking, changed bool, err error) {
	if c, err = r.Charge(ctx, id); err != nil {
		return c, b, false, err
	}
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if b, err = lockBooking(ctx, tx, c.BookingID); err != nil {
			return err
		}
		if c, err = scanCharge(tx.QueryRow(ctx, `SELECT `+chargeColumns+` FROM booking_charges c WHERE c.id = $1 FOR UPDATE`, id)); err != nil {
			return err
		}
		if c.PaymentRef != ref || c.Total != amount || c.Currency != currency {
			return ErrState
		}
		if !paid {
			if c.Status != models.ChargePending {
				return nil
			}
			_, err := tx.Exec(ctx, `UPDATE booking_charges SET status = 'CANCELLED', idempotency_key = NULL WHERE id = $1`, id)
			c.Status, changed = models.ChargeCancelled, true
			return err
		}
		// CANCELLED yang belum pernah lunas berarti uangnya datang terlambat.
		if c.Status == models.ChargePaid || c.Status == models.ChargeRefunded {
			return nil
		}
		status := models.ChargeRefunded
		if c.Status == models.ChargePending && time.Since(c.CreatedAt) <= r.payWindow && changeable(ctx, tx, b) == nil &&
			(c.Kind != models.ChargeReschedule || b.RescheduleCount < models.MaxReschedules) {
			// Perubahannya di savepoint sendiri: jadwal yang bentrok tidak membatalkan pencatatan uangnya.
			err := pgx.BeginFunc(ctx, tx, func(sp pgx.Tx) error {
				if c.Kind == models.ChargeReschedule {
					if err := r.move(ctx, sp, b, *c.NewStart, *c.NewEnd, buffer(b)); err != nil {
						return err
					}
				}
				if c.Kind == models.ChargeExtend {
					if err := r.extend(ctx, sp, b, *c.NewEnd, buffer(b)); err != nil {
						return err
					}
				}
				return fold(ctx, sp, c, 1)
			})
			switch err = overlap(err); {
			case err == nil:
				status = models.ChargePaid
			case !errors.Is(err, ErrOverlap) && !errors.Is(err, ErrState) && !errors.Is(err, ErrChanged) && !errors.Is(err, models.ErrAddonStock):
				return err
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE booking_charges SET status = $2, paid_at = now() WHERE id = $1`, id, status); err != nil {
			return err
		}
		c.Status, changed = status, true
		b, err = scan(tx.QueryRow(ctx, `SELECT `+columns+` FROM bookings b WHERE id = $1`, c.BookingID))
		return err
	})
	return c, b, changed, err
}

// RejectCharge dipakai owner untuk pesanan yang tidak bisa dipenuhi: nilainya keluar dari booking dan dikembalikan penuh.
func (r *Bookings) RejectCharge(ctx context.Context, ownerID, id string) (c models.Charge, err error) {
	if c, err = r.Charge(ctx, id); err != nil {
		return c, err
	}
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		b, err := lockBooking(ctx, tx, c.BookingID)
		if err != nil {
			return err
		}
		if b.OwnerID != ownerID {
			return ErrNotFound
		}
		if err := changeable(ctx, tx, b); err != nil {
			return err
		}
		c, err = scanCharge(tx.QueryRow(ctx, `UPDATE booking_charges c SET status = 'REFUNDED'
			WHERE c.id = $1 AND c.kind = 'ADDON' AND c.status = 'PAID' AND c.served_at IS NULL
			  AND EXISTS (SELECT 1 FROM bookings b WHERE b.id = c.booking_id AND b.end_time > now())
			RETURNING `+chargeColumns, id))
		if errors.Is(err, ErrNotFound) {
			return ErrState
		}
		if err != nil {
			return err
		}
		return fold(ctx, tx, c, -1)
	})
	return c, err
}

func (r *Bookings) ServeCharge(ctx context.Context, ownerID, id string) error {
	tag, err := r.pool.Exec(ctx, `UPDATE booking_charges c SET served_at = now() FROM bookings b
		WHERE c.id = $1 AND b.id = c.booking_id AND b.owner_id = $2 AND c.kind = 'ADDON' AND c.status = 'PAID' AND c.served_at IS NULL`, id, ownerID)
	if err == nil && tag.RowsAffected() == 0 {
		err = ErrNotFound
	}
	return err
}

// OwnerOrders: pesanan lunas untuk sesi yang belum lama selesai, yang belum dilayani lebih dulu.
func (r *Bookings) OwnerOrders(ctx context.Context, ownerID string) ([]models.OwnerOrder, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+chargeColumns+`, b.space_title, b.start_time, b.end_time, b.timezone, COALESCE(b.invoice_number, '')
		FROM booking_charges c JOIN bookings b ON b.id = c.booking_id
		WHERE b.owner_id = $1 AND c.kind = 'ADDON' AND c.status = 'PAID' AND b.status <> 'CANCELLED' AND b.end_time > now() - interval '1 day'
		ORDER BY c.served_at IS NOT NULL, b.start_time, c.created_at LIMIT 100`, ownerID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (o models.OwnerOrder, err error) {
		var lines []storedLine
		err = row.Scan(append(chargeDest(&o.Charge, &lines), &o.SpaceTitle, &o.StartTime, &o.EndTime, &o.Timezone, &o.Invoice)...)
		unpack(&o.Charge, lines)
		return o, err
	})
}

// UncreditedCharges: tagihan yang uangnya harus dikembalikan.
func (r *Bookings) UncreditedCharges(ctx context.Context) ([]models.Refund, error) {
	rows, err := r.pool.Query(ctx, `SELECT c.id::text, b.renter_id::text, c.id::text, c.total, c.currency, b.space_title, c.payment_method
		FROM booking_charges c JOIN bookings b ON b.id = c.booking_id
		WHERE c.status = 'REFUNDED' AND c.credited_at IS NULL ORDER BY c.created_at LIMIT 100`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.Refund])
}

func (r *Bookings) MarkChargeCredited(ctx context.Context, id string) (bool, error) {
	tag, err := r.pool.Exec(ctx, `UPDATE booking_charges SET credited_at = now() WHERE id = $1 AND status = 'REFUNDED' AND credited_at IS NULL`, id)
	return tag.RowsAffected() == 1, err
}

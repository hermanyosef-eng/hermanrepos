package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"lockinspace/booking-service/internal/models"
)

// lockAddons mengantrekan pemesanan item satu space, termasuk antar room, supaya stok terakhir tidak terjual dua kali.
// Selalu diambil sesudah antrean room.
func lockAddons(ctx context.Context, tx pgx.Tx, spaceID string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('addon:' || $1::uuid::text, 0))`, spaceID)
	return err
}

// addonUsed: barang sewaan dihitung dari jadwal yang bertabrakan; barang habis pakai sejak stok terakhir diisi.
// Booking batal dan tagihan yang sudah hangus tidak dihitung.
//
// except adalah booking yang tidak dihitung, karena barisnya sendiri sedang dipindah atau dibuat. Tagihan tambahan yang
// belum dibayar tetapi belum hangus ikut menahan stok.
func (r *Bookings) addonUsed(ctx context.Context, tx pgx.Tx, b models.Booking, l models.AddonLine, since time.Time, except string) (n int, err error) {
	err = tx.QueryRow(ctx, `WITH taken AS (
		SELECT a.booking_id, a.quantity FROM booking_addons a WHERE a.addon_id = $2
		UNION ALL
		SELECT c.booking_id, (x->>'quantity')::int FROM booking_charges c, jsonb_array_elements(c.lines) x
		WHERE c.status = 'PENDING' AND c.created_at >= $4 AND x->>'addon_id' = $2::text)
		SELECT COALESCE(sum(t.quantity), 0)::int FROM taken t JOIN bookings o ON o.id = t.booking_id
		WHERE o.space_id = $1 AND o.id::text <> $3
		  AND o.status <> 'CANCELLED' AND NOT (o.status = 'PENDING_PAYMENT' AND o.created_at < $4)
		  AND CASE WHEN $5 = 'rent' THEN o.start_time < $7 AND o.end_time > $6 ELSE o.created_at >= $8 END`,
		b.SpaceID, l.AddonID, except, time.Now().Add(-r.hold), l.Type, b.StartTime, b.EndTime, since).Scan(&n)
	return n, err
}

// addAddons memeriksa stok lalu menyimpan item booking, di transaksi yang sama dengan booking-nya.
func (r *Bookings) addAddons(ctx context.Context, tx pgx.Tx, b models.Booking, lines []models.AddonLine) error {
	if len(lines) == 0 {
		return nil
	}
	if err := lockAddons(ctx, tx, b.SpaceID); err != nil {
		return err
	}
	for _, l := range lines {
		if l.StockQty != nil {
			used, err := r.addonUsed(ctx, tx, b, l, l.StockSetAt, b.ID)
			if err != nil {
				return err
			}
			if used+l.Quantity > *l.StockQty {
				return models.ErrAddonStock
			}
		}
		if _, err := tx.Exec(ctx, `INSERT INTO booking_addons (booking_id, addon_id, name, addon_type, pricing_unit, unit_price, quantity, amount, stock_limit)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`, b.ID, l.AddonID, l.Name, l.Type, l.Unit, l.UnitPrice, l.Quantity, l.Amount, l.StockQty); err != nil {
			return err
		}
	}
	return nil
}

// checkRentals memeriksa ulang barang sewaan saat jadwal booking dipindah, memakai batas stok saat dipesan.
func (r *Bookings) checkRentals(ctx context.Context, tx pgx.Tx, id string, start, end time.Time) error {
	b := models.Booking{ID: id, StartTime: start, EndTime: end}
	rows, err := tx.Query(ctx, `SELECT b.space_id::text, a.addon_id::text, a.quantity, a.stock_limit FROM booking_addons a
		JOIN bookings b ON b.id = a.booking_id WHERE b.id = $1 AND a.addon_type = 'rent' AND a.stock_limit IS NOT NULL`, id)
	if err != nil {
		return err
	}
	lines, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (l models.AddonLine, err error) {
		l.Type = "rent"
		err = row.Scan(&b.SpaceID, &l.AddonID, &l.Quantity, &l.StockQty)
		return l, err
	})
	if err != nil || len(lines) == 0 {
		return err
	}
	if err := lockAddons(ctx, tx, b.SpaceID); err != nil {
		return err
	}
	for _, l := range lines {
		used, err := r.addonUsed(ctx, tx, b, l, time.Time{}, b.ID)
		if err != nil {
			return err
		}
		if used+l.Quantity > *l.StockQty {
			return models.ErrAddonStock
		}
	}
	return nil
}

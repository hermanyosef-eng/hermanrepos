package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"lockinspace/booking-service/internal/models"
)

// Billings: data perusahaan per booking. Booking tanpa data tidak ikut.
func (r *Bookings) Billings(ctx context.Context, bookingIDs []string) (map[string]models.Billing, error) {
	rows, err := r.pool.Query(ctx, `SELECT id::text, billing_name, billing_tax_id, billing_address FROM bookings
		WHERE id = ANY($1::uuid[]) AND billing_name <> ''`, bookingIDs)
	if err != nil {
		return nil, err
	}
	out := map[string]models.Billing{}
	var id string
	var b models.Billing
	_, err = pgx.ForEachRow(rows, []any{&id, &b.CompanyName, &b.TaxID, &b.Address}, func() error {
		out[id] = b
		return nil
	})
	return out, err
}

// SetBilling: changed false kalau isinya sama, supaya kwitansi tidak dikirim ulang tanpa perubahan.
func (r *Bookings) SetBilling(ctx context.Context, bookingID string, b models.Billing) (changed bool, err error) {
	tag, err := r.pool.Exec(ctx, `UPDATE bookings SET billing_name = $2, billing_tax_id = $3, billing_address = $4
		WHERE id = $1 AND (billing_name, billing_tax_id, billing_address) IS DISTINCT FROM ($2::varchar, $3::varchar, $4::varchar)`,
		bookingID, b.CompanyName, b.TaxID, b.Address)
	return tag.RowsAffected() > 0, err
}

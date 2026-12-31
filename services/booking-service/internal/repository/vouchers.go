package repository

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"lockinspace/booking-service/internal/models"
)

var (
	ErrVoucherNotFound = errors.New("voucher tidak ditemukan")
	ErrCodeTaken       = errors.New("kode voucher sudah dipakai")
	ErrTiersChanged    = errors.New("tier komisi sedang diubah admin lain")
)

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// voucherColumns: $1 selalu ID owner yang bertanya, atau kosong.
const voucherColumns = `v.id::text, v.code, v.name, (v.discount_percent * 100)::bigint, v.max_discount_amount, v.min_transaction, v.currency,
	v.usage_limit, v.space_id::text, v.starts_at, v.ends_at, v.is_active, v.created_by_role, v.created_by_user_id::text, v.used_count, v.created_at,
	(SELECT count(*) FROM voucher_activations a WHERE a.voucher_id = v.id),
	EXISTS (SELECT 1 FROM voucher_activations a WHERE a.voucher_id = v.id AND a.owner_id = NULLIF($1::text, '')::uuid),
	v.is_public, v.description, v.terms, v.image_url, v.windows, v.min_hours, v.room_ids::text[], v.free_addon_id::text, v.free_addon_name`

func scanVoucher(row pgx.CollectableRow) (v models.Voucher, err error) {
	err = row.Scan(&v.ID, &v.Code, &v.Name, &v.Percent, &v.MaxDiscount, &v.MinSpend, &v.Currency,
		&v.UsageLimit, &v.SpaceID, &v.StartsAt, &v.EndsAt, &v.IsActive, &v.CreatedByRole, &v.CreatedBy, &v.UsedCount, &v.CreatedAt,
		&v.Activations, &v.Activated, &v.IsPublic, &v.Description, &v.Terms, &v.ImageURL,
		&v.Windows, &v.MinHours, &v.RoomIDs, &v.FreeAddonID, &v.FreeAddonName)
	return v, err
}

func vouchers(ctx context.Context, q querier, ownerID, tail string, args ...any) ([]models.Voucher, error) {
	rows, err := q.Query(ctx, `SELECT `+voucherColumns+` FROM vouchers v `+tail, append([]any{ownerID}, args...)...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanVoucher)
}

func oneVoucher(list []models.Voucher, err error) (models.Voucher, error) {
	if err == nil && len(list) == 0 {
		err = ErrVoucherNotFound
	}
	if err != nil {
		return models.Voucher{}, err
	}
	return list[0], nil
}

// price menghitung harga dengan voucher, tier komisi, dan pendapatan owner saat ini. Di Create, voucher-nya sudah dikunci.
func price(ctx context.Context, q querier, in models.PriceInput) (models.Price, error) {
	var voucher *models.Voucher
	if in.VoucherCode != "" {
		v, err := oneVoucher(vouchers(ctx, q, in.OwnerID, `WHERE v.code = $2`, in.VoucherCode))
		if errors.Is(err, ErrVoucherNotFound) {
			err = models.ErrVoucherUnknown
		}
		if err == nil {
			err = v.Check(in, time.Now())
		}
		if err != nil {
			return models.Price{}, err
		}
		voucher = &v
	}
	tiers, err := tiersOf(ctx, q, in.Currency)
	if err != nil {
		return models.Price{}, err
	}
	revenue, err := revenue30(ctx, q, in.OwnerID, in.Currency)
	if err != nil {
		return models.Price{}, err
	}
	lines := slices.Clone(in.Addons)
	// Hanya satu potongan: last-minute dipakai kalau nilainya lebih besar daripada voucher (termasuk item gratisnya).
	lastMinute := in.LastMinute.Of(in.Subtotal) > 0 && in.LastMinute.Of(in.Subtotal) > voucherValue(voucher, in)
	if lastMinute {
		voucher = &models.Voucher{VoucherInput: models.VoucherInput{Percent: in.LastMinute}, CreatedByRole: models.VoucherByOwner}
	}
	if voucher != nil && voucher.FreeAddonID != nil {
		if lines, err = models.FreeLine(lines, in.Offered, *voucher.FreeAddonID, in.Currency); err != nil {
			return models.Price{}, err
		}
	}
	p := models.Calculate(in.Subtotal, models.AddonTotal(lines), in.Fees, models.RateFor(tiers, revenue), voucher)
	p.Addons = lines
	if lastMinute {
		p.LastMinute, p.VoucherID, p.VoucherCode = true, nil, nil
	}
	if in.Method == models.MethodCard {
		p.CardFeeAmount = models.CardFee.Of(p.TotalPaidAmount)
		p.TotalPaidAmount += p.CardFeeAmount
	}
	if p.TotalPaidAmount <= 0 { // Payment gateway tidak menerima tagihan nol.
		return p, models.ErrVoucherZero
	}
	return p, nil
}

// Quote menghitung harga tanpa menyimpan apa pun.
func (r *Bookings) Quote(ctx context.Context, in models.PriceInput) (models.Price, error) { return price(ctx, r.pool, in) }

// revenue30 adalah pendapatan owner 30 hari terakhir sebelum komisi, setelah diskon yang ditanggungnya sendiri.
func revenue30(ctx context.Context, q querier, ownerID, currency string) (n int64, err error) {
	err = q.QueryRow(ctx, `SELECT COALESCE(sum(subtotal_amount + addon_amount - CASE WHEN voucher_funded_by = 'spaceowner' THEN discount_amount ELSE 0 END), 0)::bigint
		FROM bookings WHERE owner_id = $1 AND currency = $2 AND `+isSold+` AND paid_at > now() - interval '30 days'`,
		ownerID, currency).Scan(&n)
	return n, err
}

func tiersOf(ctx context.Context, q querier, currency string) ([]models.CommissionTier, error) {
	rows, err := q.Query(ctx, `SELECT id::text, currency, min_monthly_revenue, max_monthly_revenue, (commission_rate * 100)::bigint, updated_at
		FROM commission_tiers WHERE currency = $1 ORDER BY min_monthly_revenue`, currency)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.CommissionTier])
}

func (r *Bookings) Tiers(ctx context.Context, currency string) ([]models.CommissionTier, error) {
	return tiersOf(ctx, r.pool, currency)
}

// SaveTiers mengganti semua tier satu mata uang. Booking yang sudah ada tetap memakai komisi saat dibuat.
func (r *Bookings) SaveTiers(ctx context.Context, in models.TiersInput) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM commission_tiers WHERE currency = $1`, in.Currency); err != nil {
			return err
		}
		for i, t := range in.Tiers {
			var upper *int64
			if i+1 < len(in.Tiers) {
				upper = &in.Tiers[i+1].Min
			}
			if _, err := tx.Exec(ctx, `INSERT INTO commission_tiers (currency, min_monthly_revenue, max_monthly_revenue, commission_rate)
				VALUES ($1, $2, $3, $4::bigint / 100.0)`, in.Currency, t.Min, upper, int64(t.Rate)); err != nil {
				return err
			}
		}
		return nil
	})
	if isUnique(err) {
		return ErrTiersChanged
	}
	return err
}

func isUnique(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505"
}

// Vouchers mengembalikan voucher platform, atau voucher milik satu owner.
func (r *Bookings) Vouchers(ctx context.Context, role, userID string) ([]models.Voucher, error) {
	return vouchers(ctx, r.pool, userID, `WHERE v.created_by_role = $2 AND ($2 = 'admin' OR v.created_by_user_id::text = $1) ORDER BY v.created_at DESC LIMIT 500`, role)
}

// Voucher hanya menemukan voucher platform (role admin) atau voucher milik userID sendiri.
func (r *Bookings) Voucher(ctx context.Context, role, userID, id string) (models.Voucher, error) {
	return oneVoucher(vouchers(ctx, r.pool, userID, `WHERE v.id = $3 AND v.created_by_role = $2 AND ($2 = 'admin' OR v.created_by_user_id::text = $1)`, role, id))
}

// SaveVoucher membuat voucher baru kalau id kosong. used_count tidak pernah diubah dari sini.
func (r *Bookings) SaveVoucher(ctx context.Context, role, userID, id string, in models.VoucherInput) (models.Voucher, error) {
	args := []any{in.Code, in.Name, int64(in.Percent), in.MaxDiscount, in.MinSpend, in.Currency, in.UsageLimit, in.SpaceID, in.StartsAt, in.EndsAt, in.IsActive, role, userID,
		in.IsPublic, in.Description, in.Terms, in.ImageURL, in.Windows, in.MinHours, in.RoomIDs, in.FreeAddonID, in.FreeAddonName}
	query := `INSERT INTO vouchers (code, name, discount_percent, max_discount_amount, min_transaction, currency, usage_limit, space_id,
			starts_at, ends_at, is_active, created_by_role, created_by_user_id, is_public, description, terms, image_url,
			windows, min_hours, room_ids, free_addon_id, free_addon_name)
		VALUES ($1, $2, $3::bigint / 100.0, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20::uuid[], $21, $22) RETURNING id::text`
	if id != "" {
		query = `UPDATE vouchers SET code = $1, name = $2, discount_percent = $3::bigint / 100.0, max_discount_amount = $4, min_transaction = $5,
				currency = $6, usage_limit = $7, space_id = $8, starts_at = $9, ends_at = $10, is_active = $11,
				is_public = $14, description = $15, terms = $16, image_url = $17,
				windows = $18, min_hours = $19, room_ids = $20::uuid[], free_addon_id = $21, free_addon_name = $22
			WHERE id = $23 AND created_by_role = $12::varchar AND ($12::varchar = 'admin' OR created_by_user_id = $13::uuid) RETURNING id::text`
		args = append(args, id)
	}
	err := r.pool.QueryRow(ctx, query, args...).Scan(&id)
	switch {
	case isUnique(err):
		return models.Voucher{}, ErrCodeTaken
	case errors.Is(err, pgx.ErrNoRows):
		return models.Voucher{}, ErrVoucherNotFound
	case err != nil:
		return models.Voucher{}, err
	}
	return r.Voucher(ctx, role, userID, id)
}

// DeleteVoucher tidak mengubah booking yang sudah memakainya: kode dan nominal diskonnya tersimpan di booking.
func (r *Bookings) DeleteVoucher(ctx context.Context, role, userID, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM vouchers WHERE id = $1 AND created_by_role = $2::varchar AND ($2::varchar = 'admin' OR created_by_user_id = $3::uuid)`,
		id, role, userID)
	if err == nil && tag.RowsAffected() == 0 {
		err = ErrVoucherNotFound
	}
	return err
}

const usablePlatform = `v.created_by_role = 'admin' AND v.is_active AND (v.ends_at IS NULL OR v.ends_at > now())
	AND (v.usage_limit IS NULL OR v.used_count < v.usage_limit) AND v.currency = ANY(`

// PlatformVouchers adalah voucher platform yang masih bisa dipakai, beserta pilihan owner ini.
func (r *Bookings) PlatformVouchers(ctx context.Context, ownerID string, currencies []string) ([]models.Voucher, error) {
	return vouchers(ctx, r.pool, ownerID, `WHERE `+usablePlatform+`$2) ORDER BY v.created_at DESC LIMIT 200`, currencies)
}

// ActivateVoucher aman diulang.
func (r *Bookings) ActivateVoucher(ctx context.Context, ownerID, id string, on bool, currencies []string) error {
	if !on {
		_, err := r.pool.Exec(ctx, `DELETE FROM voucher_activations WHERE voucher_id = $1 AND owner_id = $2`, id, ownerID)
		return err
	}
	var found bool
	err := r.pool.QueryRow(ctx, `WITH v AS (SELECT v.id FROM vouchers v WHERE v.id = $1 AND `+usablePlatform+`$3)),
			added AS (INSERT INTO voucher_activations (voucher_id, owner_id) SELECT id, $2 FROM v ON CONFLICT DO NOTHING)
		SELECT EXISTS (SELECT 1 FROM v)`, id, ownerID, currencies).Scan(&found)
	if err == nil && !found {
		err = ErrVoucherNotFound
	}
	return err
}

// listed adalah voucher yang boleh tampil ke customer: aktif, belum berakhir (boleh belum mulai), dan kuotanya masih ada.
const listed = `v.is_active AND (v.ends_at IS NULL OR v.ends_at > now()) AND (v.usage_limit IS NULL OR v.used_count < v.usage_limit)`

// PublicVouchers adalah voucher yang dipajang di halaman Promo, diskon terbesar lebih dulu.
func (r *Bookings) PublicVouchers(ctx context.Context, currencies []string) ([]models.Voucher, error) {
	return vouchers(ctx, r.pool, "", `WHERE v.is_public AND `+listed+` AND v.currency = ANY($2)
		ORDER BY v.discount_percent DESC, v.ends_at NULLS LAST, v.code LIMIT 100`, currencies)
}

// SavedVouchers adalah voucher simpanan userID yang masih berjalan.
func (r *Bookings) SavedVouchers(ctx context.Context, userID string) ([]models.Voucher, error) {
	return vouchers(ctx, r.pool, "", `JOIN saved_vouchers s ON s.voucher_id = v.id
		WHERE s.user_id = $2::uuid AND `+listed+` ORDER BY s.created_at DESC LIMIT 100`, userID)
}

// ActivationOwners memetakan ID voucher platform ke owner yang memakainya.
func (r *Bookings) ActivationOwners(ctx context.Context, ids []string) (map[string][]string, error) {
	rows, err := r.pool.Query(ctx, `SELECT voucher_id::text, owner_id::text FROM voucher_activations WHERE voucher_id = ANY($1::uuid[])`, ids)
	if err != nil {
		return nil, err
	}
	out := map[string][]string{}
	var voucher, owner string
	_, err = pgx.ForEachRow(rows, []any{&voucher, &owner}, func() error {
		out[voucher] = append(out[voucher], owner)
		return nil
	})
	return out, err
}

// SaveForUser menyimpan voucher publik saja, jadi kode privat tidak bisa diuji lewat sini. Aman diulang.
func (r *Bookings) SaveForUser(ctx context.Context, userID, code string) error {
	var found bool
	err := r.pool.QueryRow(ctx, `WITH v AS (SELECT v.id FROM vouchers v WHERE v.code = $2 AND v.is_public AND `+listed+`),
			added AS (INSERT INTO saved_vouchers (user_id, voucher_id) SELECT $1::uuid, id FROM v ON CONFLICT DO NOTHING)
		SELECT EXISTS (SELECT 1 FROM v)`, userID, code).Scan(&found)
	if err == nil && !found {
		err = ErrVoucherNotFound
	}
	return err
}

// Unsave aman diulang.
func (r *Bookings) Unsave(ctx context.Context, userID, code string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM saved_vouchers WHERE user_id = $1::uuid AND voucher_id IN (SELECT id FROM vouchers WHERE code = $2)`, userID, code)
	return err
}

func voucherValue(v *models.Voucher, in models.PriceInput) int64 {
	if v == nil {
		return 0
	}
	n := v.Discount(in.Subtotal)
	if v.FreeAddonID != nil {
		for _, a := range in.Offered {
			if a.ID == *v.FreeAddonID {
				n += a.Price
			}
		}
	}
	return n
}

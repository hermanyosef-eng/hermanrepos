package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"lockinspace/space-service/internal/models"
)

var ErrAddonLimit = errors.New("item katalog sudah terlalu banyak")

const addonColumns = `id::text, name, description, category, addon_type, pricing_unit, currency, base_price, image_url, pay_at_venue, is_active, stock_qty`

func (r *Repo) addons(ctx context.Context, sql string, args ...any) ([]models.Addon, error) {
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (a models.Addon, err error) {
		err = row.Scan(&a.ID, &a.Name, &a.Description, &a.Category, &a.Type, &a.Unit, &a.Currency, &a.BasePrice, &a.ImageURL, &a.PayAtVenue, &a.IsActive, &a.StockQty)
		return a, err
	})
}

func (r *Repo) Addons(ctx context.Context, ownerID string) ([]models.Addon, error) {
	return r.addons(ctx, `SELECT `+addonColumns+` FROM addons WHERE owner_id = $1 ORDER BY created_at, id`, ownerID)
}

// SaveAddon membuat item baru kalau id kosong. Item tidak pernah dihapus, hanya dinonaktifkan.
func (r *Repo) SaveAddon(ctx context.Context, ownerID, id string, in models.AddonInput) (models.Addon, error) {
	args := []any{ownerID, in.Name, in.Description, in.Category, in.Type, in.Unit, in.Currency, in.BasePrice, in.ImageURL, in.PayAtVenue, in.IsActive, in.StockQty}
	sql := `INSERT INTO addons (owner_id, name, description, category, addon_type, pricing_unit, currency, base_price, image_url, pay_at_venue, is_active, stock_qty)
		SELECT $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12 WHERE (SELECT count(*) FROM addons WHERE owner_id = $1) < 100 RETURNING ` + addonColumns
	if id != "" {
		sql = `UPDATE addons SET name = $2, description = $3, category = $4, addon_type = $5, pricing_unit = $6, currency = $7, base_price = $8,
			image_url = $9, pay_at_venue = $10, is_active = $11, stock_qty = $12, updated_at = now(),
			stock_set_at = CASE WHEN stock_qty IS DISTINCT FROM $12 THEN now() ELSE stock_set_at END WHERE owner_id = $1 AND id = $13 RETURNING ` + addonColumns
		args = append(args, id)
	}
	list, err := r.addons(ctx, sql, args...)
	switch {
	case err != nil:
		return models.Addon{}, err
	case len(list) == 0 && id == "":
		return models.Addon{}, ErrAddonLimit
	case len(list) == 0:
		return models.Addon{}, ErrNotFound
	}
	return list[0], nil
}

func (r *Repo) AddonLinks(ctx context.Context, spaceID string) ([]models.AddonLink, error) {
	rows, err := r.pool.Query(ctx, `SELECT addon_id::text, override_price, stock_qty FROM space_addons WHERE space_id = $1 ORDER BY addon_id`, spaceID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.AddonLink])
}

// SetAddonLinks mengganti daftar item satu space. Hanya item milik ownerID dengan mata uang currency yang diterima.
// Waktu pengisian stok hanya berubah kalau angkanya berubah.
func (r *Repo) SetAddonLinks(ctx context.Context, ownerID, spaceID, currency string, links []models.AddonLink) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		ids := make([]string, len(links))
		for i, l := range links {
			ids[i] = l.AddonID
		}
		if _, err := tx.Exec(ctx, `DELETE FROM space_addons WHERE space_id = $1 AND NOT addon_id = ANY($2::uuid[])`, spaceID, ids); err != nil {
			return err
		}
		for _, l := range links {
			tag, err := tx.Exec(ctx, `INSERT INTO space_addons AS s (space_id, addon_id, override_price, stock_qty)
				SELECT $1, id, $3, $4 FROM addons WHERE id = $2 AND owner_id = $5 AND currency = $6
				ON CONFLICT (space_id, addon_id) DO UPDATE SET override_price = EXCLUDED.override_price, stock_qty = EXCLUDED.stock_qty,
					stock_set_at = CASE WHEN s.stock_qty IS DISTINCT FROM EXCLUDED.stock_qty THEN now() ELSE s.stock_set_at END`,
				spaceID, l.AddonID, l.OverridePrice, l.StockQty, ownerID, currency)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return ErrNotFound
			}
		}
		return nil
	})
}

// SpaceAddons: item aktif yang tertaut ke space.
func (r *Repo) SpaceAddons(ctx context.Context, spaceID string) ([]models.SpaceAddon, error) {
	rows, err := r.pool.Query(ctx, `SELECT a.id::text, a.name, a.description, a.category, a.addon_type, a.pricing_unit, a.currency,
		COALESCE(s.override_price, a.base_price), a.image_url, a.pay_at_venue, COALESCE(s.stock_qty, a.stock_qty),
		CASE WHEN s.stock_qty IS NULL THEN a.stock_set_at ELSE s.stock_set_at END
		FROM space_addons s JOIN addons a ON a.id = s.addon_id WHERE s.space_id = $1 AND a.is_active ORDER BY a.category, a.name, a.id`, spaceID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.SpaceAddon])
}

// SeedAddon membuat item contoh sekali saja dan menautkannya ke space milik ownerID.
func (r *Repo) SeedAddon(ctx context.Context, id, ownerID string, in models.AddonInput, spaces []string) (bool, error) {
	created := false
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `INSERT INTO addons (id, owner_id, name, description, category, addon_type, pricing_unit, currency, base_price, image_url)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) ON CONFLICT (id) DO NOTHING`,
			id, ownerID, in.Name, in.Description, in.Category, in.Type, in.Unit, in.Currency, in.BasePrice, in.ImageURL)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		created = true
		_, err = tx.Exec(ctx, `INSERT INTO space_addons (space_id, addon_id) SELECT s.id, $1 FROM spaces s WHERE s.slug = ANY($2) AND s.provider_id = $3
			ON CONFLICT DO NOTHING`, id, spaces, ownerID)
		return err
	})
	return created, err
}

package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"lockinspace/space-service/internal/models"
)

const categoryColumns = `id::text, slug, name, COALESCE(icon, ''), is_highlighted, is_active, display_order, created_at, updated_at`

func oneCategory(ctx context.Context, q querier, sql string, args ...any) (models.Category, error) {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return models.Category{}, err
	}
	k, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[models.Category])
	return k, translate(err)
}

// Categories mengurutkan "Lainnya" paling akhir, berapa pun display_order-nya.
func (r *Repo) Categories(ctx context.Context, f models.CategoryFilter) ([]models.Category, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+categoryColumns+` FROM space_categories
		WHERE (is_active OR NOT $1) AND (is_highlighted OR NOT $2)
		ORDER BY slug = $3, display_order, name`, f.Active, f.Highlighted, models.OtherCategory)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.Category])
}

// CategoriesActive memeriksa slug atau ID kategori. false kalau salah satunya tidak ada atau nonaktif.
func (r *Repo) CategoriesActive(ctx context.Context, refs []string) (ok bool, err error) {
	err = r.pool.QueryRow(ctx, `SELECT NOT EXISTS (SELECT 1 FROM unnest($1::text[]) ref
		WHERE NOT EXISTS (SELECT 1 FROM space_categories c WHERE c.is_active AND lower(ref) IN (c.slug, c.id::text)))`, refs).Scan(&ok)
	return ok, err
}

// CreateCategory: order nil menaruh kategori tepat sebelum "Lainnya".
func (r *Repo) CreateCategory(ctx context.Context, k models.Category, order *int) (models.Category, error) {
	return oneCategory(ctx, r.pool, `INSERT INTO space_categories (slug, name, icon, is_highlighted, is_active, display_order)
		VALUES ($1, $2, NULLIF($3, ''), $4, $5,
		        COALESCE($6, (SELECT LEAST(max(display_order) + 1, 9999) FROM space_categories WHERE slug <> $7), 0))
		RETURNING `+categoryColumns, k.Slug, k.Name, k.Icon, k.IsHighlighted, k.IsActive, order, models.OtherCategory)
}

// UpdateCategory menyerahkan kategori yang tersimpan ke change, lalu menyimpan hasilnya. Error dari change membatalkan semuanya.
func (r *Repo) UpdateCategory(ctx context.Context, id string, change func(*models.Category) error) (k models.Category, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if k, err = oneCategory(ctx, tx, `SELECT `+categoryColumns+` FROM space_categories WHERE id = $1 FOR UPDATE`, id); err != nil {
			return err
		}
		if err := change(&k); err != nil {
			return err
		}
		k, err = oneCategory(ctx, tx, `UPDATE space_categories SET name = $2, icon = NULLIF($3, ''), is_highlighted = $4, is_active = $5,
				display_order = $6, updated_at = now()
			WHERE id = $1 RETURNING `+categoryColumns, id, k.Name, k.Icon, k.IsHighlighted, k.IsActive, k.DisplayOrder)
		return err
	})
	return k, err
}

// DeleteCategory mengembalikan ErrReference kalau masih ada space atau room, aktif atau tidak, yang memakainya.
func (r *Repo) DeleteCategory(ctx context.Context, id string) error {
	return r.exec(ctx, `DELETE FROM space_categories WHERE id = $1`, id)
}

func (r *Repo) Category(ctx context.Context, id string) (models.Category, error) {
	return oneCategory(ctx, r.pool, `SELECT `+categoryColumns+` FROM space_categories WHERE id = $1`, id)
}

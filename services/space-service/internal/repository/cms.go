package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"lockinspace/space-service/internal/models"
)

// Tiles mengembalikan tile landing. Untuk publik hanya yang visible, space-nya aktif, dan ada di negara pengunjung.
func (r *Repo) Tiles(ctx context.Context, country string, admin bool) ([]models.LandingTile, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT t.id::text, t.space_id::text, t.title_override, t.col_span, t.row_span, t.order_index, t.is_visible
		FROM landing_tiles t JOIN spaces s ON s.id = t.space_id
		WHERE $1 OR (t.is_visible AND `+available+` AND s.country = $2) ORDER BY t.order_index, t.id`, admin, country)
	if err != nil {
		return nil, err
	}
	tiles, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (t models.LandingTile, err error) {
		err = row.Scan(&t.ID, &t.SpaceID, &t.TitleOverride, &t.ColSpan, &t.RowSpan, &t.OrderIndex, &t.IsVisible)
		return t, err
	})
	if err != nil {
		return nil, err
	}
	spaces, err := r.spaces(ctx, `WHERE s.id IN (SELECT space_id FROM landing_tiles)`)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]*models.Space, len(spaces))
	for i := range spaces {
		byID[spaces[i].ID] = &spaces[i]
	}
	for i := range tiles {
		tiles[i].Space = byID[tiles[i].SpaceID]
	}
	return tiles, nil
}

// SaveTile membuat tile baru, atau memperbarui tile milik space yang sama (satu space, satu tile).
func (r *Repo) SaveTile(ctx context.Context, t models.LandingTile) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx, `
		INSERT INTO landing_tiles (space_id, title_override, col_span, row_span, order_index, is_visible)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (space_id) DO UPDATE SET title_override = EXCLUDED.title_override, col_span = EXCLUDED.col_span,
			row_span = EXCLUDED.row_span, order_index = EXCLUDED.order_index, is_visible = EXCLUDED.is_visible
		RETURNING id::text`,
		t.SpaceID, t.TitleOverride, t.ColSpan, t.RowSpan, t.OrderIndex, t.IsVisible).Scan(&id)
	return id, translate(err)
}

func (r *Repo) DeleteTile(ctx context.Context, id string) error {
	return r.exec(ctx, `DELETE FROM landing_tiles WHERE id = $1`, id)
}

func (r *Repo) Highlights(ctx context.Context, admin bool) ([]models.Highlight, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, title, content, banner_url, is_published, created_at
		FROM highlights WHERE $1 OR is_published ORDER BY created_at DESC LIMIT 50`, admin)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.Highlight])
}

func (r *Repo) CreateHighlight(ctx context.Context, h models.Highlight) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx,
		`INSERT INTO highlights (title, content, banner_url, is_published) VALUES ($1, $2, $3, $4) RETURNING id::text`,
		h.Title, h.Content, h.BannerURL, h.IsPublished).Scan(&id)
	return id, translate(err)
}

func (r *Repo) UpdateHighlight(ctx context.Context, h models.Highlight) error {
	return r.exec(ctx, `UPDATE highlights SET title = $2, content = $3, banner_url = $4, is_published = $5 WHERE id = $1`,
		h.ID, h.Title, h.Content, h.BannerURL, h.IsPublished)
}

func (r *Repo) DeleteHighlight(ctx context.Context, id string) error {
	return r.exec(ctx, `DELETE FROM highlights WHERE id = $1`, id)
}

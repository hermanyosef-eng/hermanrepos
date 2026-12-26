package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"lockinspace/space-service/internal/models"
)

const pageColumns = `slug, locale, title, content, updated_at, updated_by::text`

func (r *Repo) pages(ctx context.Context, sql string, args ...any) ([]models.AdminPage, error) {
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (p models.AdminPage, err error) {
		err = row.Scan(&p.Slug, &p.Locale, &p.Title, &p.Content, &p.UpdatedAt, &p.UpdatedBy)
		return p, err
	})
}

func (r *Repo) onePage(ctx context.Context, sql string, args ...any) (models.AdminPage, error) {
	list, err := r.pages(ctx, sql, args...)
	if err != nil {
		return models.AdminPage{}, err
	}
	if len(list) == 0 {
		return models.AdminPage{}, ErrNotFound
	}
	return list[0], nil
}

func (r *Repo) SitePages(ctx context.Context) ([]models.AdminPage, error) {
	// Baris 'faqs' adalah arsip; isinya sudah dipindah ke faq_items.
	return r.pages(ctx, `SELECT `+pageColumns+` FROM site_pages WHERE slug = ANY ($1) ORDER BY slug, locale`, models.PageSlugs)
}

// SitePage memakai versi Inggris, lalu Indonesia, kalau bahasa yang diminta belum ada.
func (r *Repo) SitePage(ctx context.Context, slug, locale string) (models.AdminPage, error) {
	return r.onePage(ctx, `SELECT `+pageColumns+` FROM site_pages WHERE slug = $1 AND locale IN ($2, 'en', 'id')
		ORDER BY array_position(ARRAY[$2::text, 'en', 'id'], locale::text) LIMIT 1`, slug, locale)
}

func (r *Repo) SaveSitePage(ctx context.Context, slug, userID string, in models.PageInput) (models.AdminPage, error) {
	return r.onePage(ctx, `INSERT INTO site_pages (slug, locale, title, content, updated_by) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (slug, locale) DO UPDATE SET title = EXCLUDED.title, content = EXCLUDED.content,
			updated_by = EXCLUDED.updated_by, updated_at = now()
		RETURNING `+pageColumns, slug, in.Locale, in.Title, in.Content, userID)
}

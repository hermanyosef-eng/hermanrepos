package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"lockinspace/space-service/internal/models"
)

const postColumns = `id::text, title, slug, category, content, cover_url, status, author_id::text, wp_post_id,
	published_at, created_at, updated_at, content_format`

func (r *Repo) posts(ctx context.Context, sql string, args ...any) ([]models.BlogPost, error) {
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[models.BlogPost])
	return list, translate(err)
}

func (r *Repo) post(ctx context.Context, sql string, args ...any) (models.BlogPost, error) {
	list, err := r.posts(ctx, sql, args...)
	if err != nil {
		return models.BlogPost{}, err
	}
	if len(list) == 0 {
		return models.BlogPost{}, ErrNotFound
	}
	return list[0], nil
}

// Posts mengembalikan semua artikel, draf maupun terbit, dari semua kategori.
func (r *Repo) Posts(ctx context.Context) ([]models.BlogPost, error) {
	return r.posts(ctx, `SELECT `+postColumns+` FROM blog_posts ORDER BY updated_at DESC, id`)
}

// PublishedPosts mengembalikan 100 artikel terbit terbaru dari kategori yang diminta.
func (r *Repo) PublishedPosts(ctx context.Context, categories []string) ([]models.BlogPost, error) {
	return r.posts(ctx, `SELECT `+postColumns+` FROM blog_posts WHERE status = 'PUBLISHED' AND category = ANY($1)
		ORDER BY published_at DESC, id LIMIT 100`, categories)
}

func (r *Repo) Post(ctx context.Context, id string) (models.BlogPost, error) {
	return r.post(ctx, `SELECT `+postColumns+` FROM blog_posts WHERE id = $1`, id)
}

func (r *Repo) PublishedPost(ctx context.Context, slug string) (models.BlogPost, error) {
	return r.post(ctx, `SELECT `+postColumns+` FROM blog_posts WHERE slug = $1 AND status = 'PUBLISHED'`, slug)
}

func (r *Repo) CreatePost(ctx context.Context, authorID string, in models.BlogInput) (models.BlogPost, error) {
	return r.post(ctx, `INSERT INTO blog_posts (title, slug, category, content, cover_url, status, author_id, published_at, content_format)
		VALUES ($1, $2, $3, $4, $5, $6, $7, CASE WHEN $6 = 'PUBLISHED' THEN now() END, 'HTML') RETURNING `+postColumns,
		in.Title, in.Slug, in.Category, in.Content, in.CoverURL, in.Status, authorID)
}

// UpdatePost mempertahankan tanggal terbit pertama walau artikelnya sempat dijadikan draf.
func (r *Repo) UpdatePost(ctx context.Context, id string, in models.BlogInput) (models.BlogPost, error) {
	return r.post(ctx, `UPDATE blog_posts SET title = $2, slug = $3, category = $4, content = $5, content_format = 'HTML', cover_url = $6, status = $7,
		published_at = CASE WHEN $7 = 'PUBLISHED' THEN COALESCE(published_at, now()) ELSE published_at END, updated_at = now()
		WHERE id = $1 RETURNING `+postColumns, id, in.Title, in.Slug, in.Category, in.Content, in.CoverURL, in.Status)
}

func (r *Repo) SetWordPressID(ctx context.Context, id string, wpID int64) error {
	return r.exec(ctx, `UPDATE blog_posts SET wp_post_id = $2 WHERE id = $1`, id, wpID)
}

func (r *Repo) DeletePost(ctx context.Context, id string) (models.BlogPost, error) {
	return r.post(ctx, `DELETE FROM blog_posts WHERE id = $1 RETURNING `+postColumns, id)
}

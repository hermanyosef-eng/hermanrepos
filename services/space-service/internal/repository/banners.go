package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"lockinspace/space-service/internal/models"
)

var ErrBannerLimit = errors.New("kuota banner aktif sudah penuh")

const publicBannerColumns = `id::text, title, category, image_url, image_width, image_height, link_url, open_in_new_tab, ends_at`

const bannerColumns = publicBannerColumns + `, display_order, is_active, starts_at, created_by::text, created_at, updated_at`

const bannerOrder = ` ORDER BY display_order, created_at DESC, id`

func scanBanner(row pgx.CollectableRow) (b models.Banner, err error) {
	err = row.Scan(&b.ID, &b.Title, &b.Category, &b.ImageURL, &b.ImageWidth, &b.ImageHeight, &b.LinkURL, &b.OpenInNewTab, &b.EndsAt,
		&b.DisplayOrder, &b.IsActive, &b.StartsAt, &b.CreatedBy, &b.CreatedAt, &b.UpdatedAt)
	return b, err
}

// ActiveBanners mengembalikan paling banyak limit banner yang aktif dan sedang dalam jadwal tayangnya.
func (r *Repo) ActiveBanners(ctx context.Context, limit int) ([]models.PublicBanner, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+publicBannerColumns+` FROM home_banners
		WHERE is_active AND (starts_at IS NULL OR starts_at <= now()) AND (ends_at IS NULL OR ends_at > now())`+bannerOrder+` LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.PublicBanner])
}

func (r *Repo) Banners(ctx context.Context) ([]models.Banner, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+bannerColumns+` FROM home_banners`+bannerOrder)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanBanner)
}

func oneBanner(ctx context.Context, tx pgx.Tx, sql string, args ...any) (models.Banner, error) {
	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return models.Banner{}, err
	}
	b, err := pgx.CollectExactlyOneRow(rows, scanBanner)
	return b, translate(err)
}

// changeBanners menjalankan perubahan satu per satu, supaya dua admin yang mengaktifkan banner bersamaan tidak melewati kuota.
func (r *Repo) changeBanners(ctx context.Context, change func(tx pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `LOCK TABLE home_banners IN SHARE ROW EXCLUSIVE MODE`); err != nil {
			return err
		}
		return change(tx)
	})
}

// checkQuota memastikan masih ada tempat untuk satu banner aktif lagi. Yang sudah kedaluwarsa tidak dihitung, sama seperti UsesQuota.
func checkQuota(ctx context.Context, tx pgx.Tx) error {
	var active int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM home_banners WHERE is_active AND (ends_at IS NULL OR ends_at > now())`).Scan(&active); err != nil {
		return err
	}
	if active >= models.MaxActiveBanners {
		return ErrBannerLimit
	}
	return nil
}

func (r *Repo) CreateBanner(ctx context.Context, userID string, in models.BannerInput, width, height int) (b models.Banner, err error) {
	err = r.changeBanners(ctx, func(tx pgx.Tx) error {
		if (models.Banner{PublicBanner: models.PublicBanner{EndsAt: in.EndsAt}, IsActive: in.IsActive}).UsesQuota(time.Now()) {
			if err := checkQuota(ctx, tx); err != nil {
				return err
			}
		}
		b, err = oneBanner(ctx, tx, `INSERT INTO home_banners (title, category, image_url, image_width, image_height, link_url,
				open_in_new_tab, display_order, is_active, starts_at, ends_at, created_by)
			VALUES ($1, $2, $3, $4, $5, $6, $7, COALESCE($8, (SELECT max(display_order) + 1 FROM home_banners), 0), $9, $10, $11, $12)
			RETURNING `+bannerColumns,
			in.Title, in.Category, in.ImageURL, width, height, in.LinkURL, in.OpenInNewTab, in.DisplayOrder, in.IsActive, in.StartsAt, in.EndsAt, userID)
		return err
	})
	return b, err
}

// UpdateBanner menyerahkan banner yang tersimpan ke change, lalu menyimpan hasilnya. Error dari change membatalkan semuanya.
func (r *Repo) UpdateBanner(ctx context.Context, id string, change func(*models.Banner) error) (b models.Banner, err error) {
	err = r.changeBanners(ctx, func(tx pgx.Tx) error {
		if b, err = oneBanner(ctx, tx, `SELECT `+bannerColumns+` FROM home_banners WHERE id = $1`, id); err != nil {
			return err
		}
		counted := b.UsesQuota(time.Now())
		if err := change(&b); err != nil {
			return err
		}
		// Memperpanjang banner yang sudah kedaluwarsa juga memakai kuota lagi.
		if !counted && b.UsesQuota(time.Now()) {
			if err := checkQuota(ctx, tx); err != nil {
				return err
			}
		}
		b, err = oneBanner(ctx, tx, `UPDATE home_banners SET title = $2, category = $3, image_url = $4, image_width = $5, image_height = $6,
				link_url = $7, open_in_new_tab = $8, display_order = $9, is_active = $10, starts_at = $11, ends_at = $12, updated_at = now()
			WHERE id = $1 RETURNING `+bannerColumns,
			id, b.Title, b.Category, b.ImageURL, b.ImageWidth, b.ImageHeight, b.LinkURL, b.OpenInNewTab, b.DisplayOrder, b.IsActive, b.StartsAt, b.EndsAt)
		return err
	})
	return b, err
}

func (r *Repo) DeleteBanner(ctx context.Context, id string) error {
	return r.exec(ctx, `DELETE FROM home_banners WHERE id = $1`, id)
}

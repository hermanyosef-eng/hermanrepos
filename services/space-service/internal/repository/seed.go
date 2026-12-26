package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"lockinspace/space-service/internal/models"
)

// Fungsi di file ini hanya dipakai data simulasi. ID-nya tetap, jadi menjalankannya lagi tidak membuat baris kembar dan
// tidak menimpa baris yang sudah diubah admin. Hasil bool berarti barisnya baru dibuat.

func (r *Repo) insertOnce(ctx context.Context, sql string, args ...any) (bool, error) {
	tag, err := r.pool.Exec(ctx, sql+` ON CONFLICT DO NOTHING`, args...)
	return tag.RowsAffected() == 1, translate(err)
}

func (r *Repo) SeedCategory(ctx context.Context, k models.Category) (bool, error) {
	return r.insertOnce(ctx, `INSERT INTO space_categories (slug, name, icon, is_active, display_order) VALUES ($1, $2, $3, $4, $5)`,
		k.Slug, k.Name, k.Icon, k.IsActive, k.DisplayOrder)
}

func (r *Repo) SeedFAQ(ctx context.Context, id, userID string, in models.FAQInput) (bool, error) {
	return r.insertOnce(ctx, `INSERT INTO faq_items (id, locale, category, question, answer, display_order, is_active, updated_by)
		VALUES ($1, $2::varchar, $3, $4, $5, COALESCE((SELECT max(display_order) + 1 FROM faq_items WHERE locale = $2::varchar), 0), $6, $7)`,
		id, in.Locale, in.Category, in.Question, in.Answer, in.IsActive, userID)
}

func (r *Repo) SeedCareer(ctx context.Context, id, userID string, in models.CareerInput) (bool, error) {
	return r.insertOnce(ctx, `INSERT INTO career_jobs (id, title, department, location, employment_type, description, requirements, apply_url, expires_at, is_active, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		id, in.Title, in.Department, in.Location, in.EmploymentType, in.Description, in.Requirements, in.ApplyURL, in.ExpiresAt, in.IsActive, userID)
}

// SeedBanner tetap mematuhi kuota banner aktif; ErrBannerLimit berarti tidak ada tempat lagi.
func (r *Repo) SeedBanner(ctx context.Context, id, userID string, in models.BannerInput, width, height int) (created bool, err error) {
	err = r.changeBanners(ctx, func(tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM home_banners WHERE id = $1)`, id).Scan(&exists); err != nil || exists {
			return err
		}
		if (models.Banner{PublicBanner: models.PublicBanner{EndsAt: in.EndsAt}, IsActive: in.IsActive}).UsesQuota(time.Now()) {
			if err := checkQuota(ctx, tx); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `INSERT INTO home_banners (id, title, category, image_url, image_width, image_height, link_url, open_in_new_tab,
				display_order, is_active, starts_at, ends_at, created_by)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, COALESCE((SELECT max(display_order) + 1 FROM home_banners), 0), $9, $10, $11, $12)`,
			id, in.Title, in.Category, in.ImageURL, width, height, in.LinkURL, in.OpenInNewTab, in.IsActive, in.StartsAt, in.EndsAt, userID)
		created = err == nil
		return err
	})
	return created, err
}

// MoveDemoSpace memindahkan space demo dari akun lama dan menambahkan keterangan di awal deskripsinya. Space yang sudah
// dipindahkan, atau yang pemiliknya bukan akun lama itu, tidak disentuh.
func (r *Repo) MoveDemoSpace(ctx context.Context, id, from, to, prefix string) error {
	_, err := r.pool.Exec(ctx, `UPDATE spaces SET provider_id = $3,
		description = CASE WHEN starts_with(description, $4) THEN description ELSE $4 || description END
		WHERE id = $1 AND provider_id = $2`, id, from, to, prefix)
	return err
}

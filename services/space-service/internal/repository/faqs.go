package repository

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"

	"lockinspace/space-service/internal/models"
)

const faqColumns = `id::text, locale, category, question, answer, image_url, display_order, is_active, updated_by::text, created_at, updated_at`

const faqOrder = ` ORDER BY display_order, created_at, id`

// likeEscaper membuat % dan _ dari pengunjung dicari apa adanya, bukan sebagai wildcard.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func scanFAQ(row pgx.CollectableRow) (f models.FAQ, err error) {
	err = row.Scan(&f.ID, &f.Locale, &f.Category, &f.Question, &f.Answer, &f.ImageURL, &f.DisplayOrder, &f.IsActive, &f.UpdatedBy, &f.CreatedAt, &f.UpdatedAt)
	return f, err
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func faqs(ctx context.Context, q querier, sql string, args ...any) ([]models.FAQ, error) {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanFAQ)
}

func oneFAQ(ctx context.Context, q querier, sql string, args ...any) (models.FAQ, error) {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return models.FAQ{}, err
	}
	f, err := pgx.CollectExactlyOneRow(rows, scanFAQ)
	return f, translate(err)
}

// ActiveFAQs memakai versi Inggris, lalu Indonesia, kalau bahasa yang diminta belum punya pertanyaan aktif.
// Setiap kata di Words harus ada di pertanyaan atau jawabannya.
func (r *Repo) ActiveFAQs(ctx context.Context, f models.FAQFilter) ([]models.FAQ, error) {
	patterns := make([]string, len(f.Words))
	for i, w := range f.Words {
		patterns[i] = "%" + likeEscaper.Replace(w) + "%"
	}
	return faqs(ctx, r.pool, `SELECT `+faqColumns+` FROM faq_items
		WHERE is_active AND ($2 = '' OR category = $2) AND (question || E'\n' || answer) ILIKE ALL ($3::text[])
			AND locale = (SELECT locale FROM faq_items WHERE is_active AND locale IN ($1, 'en', 'id')
				ORDER BY array_position(ARRAY[$1::text, 'en', 'id'], locale::text) LIMIT 1)`+faqOrder, f.Locale, f.Category, patterns)
}

func (r *Repo) FAQs(ctx context.Context, locale string) ([]models.FAQ, error) {
	return faqs(ctx, r.pool, `SELECT `+faqColumns+` FROM faq_items WHERE locale = $1`+faqOrder, locale)
}

func (r *Repo) CreateFAQ(ctx context.Context, userID string, in models.FAQInput) (models.FAQ, error) {
	return oneFAQ(ctx, r.pool, `INSERT INTO faq_items (locale, category, question, answer, image_url, display_order, is_active, updated_by)
		VALUES ($1::varchar, $2, $3, $4, $5, COALESCE($6, (SELECT max(display_order) + 1 FROM faq_items WHERE locale = $1::varchar), 0), $7, $8)
		RETURNING `+faqColumns, in.Locale, in.Category, in.Question, in.Answer, in.ImageURL, in.DisplayOrder, in.IsActive, userID)
}

// UpdateFAQ menyerahkan pertanyaan yang tersimpan ke change, lalu menyimpan hasilnya. Error dari change membatalkan semuanya.
func (r *Repo) UpdateFAQ(ctx context.Context, id, userID string, change func(*models.FAQ) error) (f models.FAQ, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if f, err = oneFAQ(ctx, tx, `SELECT `+faqColumns+` FROM faq_items WHERE id = $1 FOR UPDATE`, id); err != nil {
			return err
		}
		if err := change(&f); err != nil {
			return err
		}
		f, err = oneFAQ(ctx, tx, `UPDATE faq_items SET category = $2, question = $3, answer = $4, image_url = $5, display_order = $6,
				is_active = $7, updated_by = $8, updated_at = now()
			WHERE id = $1 RETURNING `+faqColumns, id, f.Category, f.Question, f.Answer, f.ImageURL, f.DisplayOrder, f.IsActive, userID)
		return err
	})
	return f, err
}

func (r *Repo) DeleteFAQ(ctx context.Context, id string) error {
	return r.exec(ctx, `DELETE FROM faq_items WHERE id = $1`, id)
}

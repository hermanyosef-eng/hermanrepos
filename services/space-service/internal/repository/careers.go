package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"lockinspace/space-service/internal/models"
)

const careerColumns = `id::text, title, department, location, employment_type, description, requirements, apply_url, expires_at,
	is_active, created_by::text, created_at, updated_at`

func scanCareer(row pgx.CollectableRow) (j models.Career, err error) {
	err = row.Scan(&j.ID, &j.Title, &j.Department, &j.Location, &j.EmploymentType, &j.Description, &j.Requirements, &j.ApplyURL, &j.ExpiresAt,
		&j.IsActive, &j.CreatedBy, &j.CreatedAt, &j.UpdatedAt)
	return j, err
}

func careers(ctx context.Context, q querier, sql string, args ...any) ([]models.Career, error) {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanCareer)
}

func oneCareer(ctx context.Context, q querier, sql string, args ...any) (models.Career, error) {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return models.Career{}, err
	}
	j, err := pgx.CollectExactlyOneRow(rows, scanCareer)
	return j, translate(err)
}

// OpenCareers adalah lowongan yang tayang. Setiap kata di Words harus ada di judul, requirements, atau lokasinya.
func (r *Repo) OpenCareers(ctx context.Context, f models.CareerFilter) ([]models.Career, error) {
	patterns := make([]string, len(f.Words))
	for i, w := range f.Words {
		patterns[i] = "%" + likeEscaper.Replace(w) + "%"
	}
	return careers(ctx, r.pool, `SELECT `+careerColumns+` FROM career_jobs
		WHERE is_active AND (expires_at IS NULL OR expires_at > now()) AND ($1 = '' OR lower(department) = lower($1))
			AND concat_ws(E'\n', title, requirements, location) ILIKE ALL ($2::text[])
		ORDER BY expires_at ASC NULLS LAST, created_at DESC, id`, f.Department, patterns)
}

// Careers adalah semua lowongan, termasuk yang kedaluwarsa dan nonaktif.
func (r *Repo) Careers(ctx context.Context) ([]models.Career, error) {
	return careers(ctx, r.pool, `SELECT `+careerColumns+` FROM career_jobs ORDER BY created_at DESC, id`)
}

func (r *Repo) CreateCareer(ctx context.Context, userID string, in models.CareerInput) (models.Career, error) {
	return oneCareer(ctx, r.pool, `INSERT INTO career_jobs (title, department, location, employment_type, description, requirements, apply_url, expires_at, is_active, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING `+careerColumns,
		in.Title, in.Department, in.Location, in.EmploymentType, in.Description, in.Requirements, in.ApplyURL, in.ExpiresAt, in.IsActive, userID)
}

// UpdateCareer menyerahkan lowongan yang tersimpan ke change, lalu menyimpan hasilnya. Error dari change membatalkan semuanya.
func (r *Repo) UpdateCareer(ctx context.Context, id string, change func(models.Career) (models.CareerInput, error)) (j models.Career, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if j, err = oneCareer(ctx, tx, `SELECT `+careerColumns+` FROM career_jobs WHERE id = $1 FOR UPDATE`, id); err != nil {
			return err
		}
		in, err := change(j)
		if err != nil {
			return err
		}
		j, err = oneCareer(ctx, tx, `UPDATE career_jobs SET title = $2, department = $3, location = $4, employment_type = $5, description = $6,
				requirements = $7, apply_url = $8, expires_at = $9, is_active = $10, updated_at = now()
			WHERE id = $1 RETURNING `+careerColumns,
			id, in.Title, in.Department, in.Location, in.EmploymentType, in.Description, in.Requirements, in.ApplyURL, in.ExpiresAt, in.IsActive)
		return err
	})
	return j, err
}

func (r *Repo) DeleteCareer(ctx context.Context, id string) error {
	return r.exec(ctx, `DELETE FROM career_jobs WHERE id = $1`, id)
}

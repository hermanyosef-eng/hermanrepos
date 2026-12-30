package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"lockinspace/auth-service/internal/models"
)

var (
	ErrQuota     = errors.New("kuota sudah penuh")
	ErrDuplicate = errors.New("sudah ada")
	ErrState     = errors.New("status sudah berubah")
)

const talentPageSize = 12

// Talent menyimpan profil, paket, portofolio, dan job. Setiap perubahan milik talent dibatasi user_id pemiliknya.
type Talent struct{ pool *pgxpool.Pool }

func NewTalent(pool *pgxpool.Pool) *Talent { return &Talent{pool} }

const profileColumns = `p.id::text, p.user_id::text, p.slug, p.name, p.headline, p.bio, p.photo_url, p.categories, p.cities, p.availability, p.status, p.rejection_reason`

func profileFields(p *models.TalentProfile) []any {
	return []any{&p.ID, &p.UserID, &p.Slug, &p.Name, &p.Headline, &p.Bio, &p.PhotoURL, &p.Categories, &p.Cities, &p.Availability, &p.Status, &p.RejectionReason}
}

func (r *Talent) profile(ctx context.Context, where string, arg any) (p models.TalentProfile, err error) {
	err = r.pool.QueryRow(ctx, `SELECT `+profileColumns+` FROM talent_profiles p JOIN users u ON u.id = p.user_id WHERE `+where, arg).Scan(profileFields(&p)...)
	return p, notFound(err)
}

func (r *Talent) ByUser(ctx context.Context, userID string) (models.TalentProfile, error) {
	return r.profile(ctx, `p.user_id = $1`, userID)
}

func (r *Talent) ByID(ctx context.Context, id string) (models.TalentProfile, error) {
	return r.profile(ctx, `p.id = $1`, id)
}

// Published: profil yang boleh dilihat publik, milik akun yang masih aktif.
func (r *Talent) Published(ctx context.Context, slug string) (models.TalentProfile, error) {
	return r.profile(ctx, `p.slug = $1 AND p.status = 'PUBLISHED' AND u.is_active`, slug)
}

// Detail melengkapi profil dengan paket aktif dan portofolionya.
func (r *Talent) Detail(ctx context.Context, p models.TalentProfile) (d models.TalentDetail, err error) {
	d.TalentProfile = p
	rows, err := r.pool.Query(ctx, `SELECT id::text, title, description, price, currency, duration_hours FROM talent_packages
		WHERE profile_id = $1 AND is_active ORDER BY price, id`, p.ID)
	if err != nil {
		return d, err
	}
	if d.Packages, err = pgx.CollectRows(rows, pgx.RowToStructByPos[models.TalentPackage]); err != nil {
		return d, err
	}
	rows, err = r.pool.Query(ctx, `SELECT id::text, media_url, media_type, caption FROM talent_portfolio WHERE profile_id = $1 ORDER BY created_at, id`, p.ID)
	if err != nil {
		return d, err
	}
	d.Portfolio, err = pgx.CollectRows(rows, pgx.RowToStructByPos[models.PortfolioItem])
	return d, err
}

// List: profil tayang, yang Tersedia lebih dulu.
func (r *Talent) List(ctx context.Context, f models.TalentFilter) (out models.TalentPage, err error) {
	const from = ` FROM talent_profiles p JOIN users u ON u.id = p.user_id AND u.is_active
		JOIN LATERAL (SELECT price, currency FROM talent_packages WHERE profile_id = p.id AND is_active ORDER BY price, id LIMIT 1) k ON true
		WHERE p.status = 'PUBLISHED' AND ($1 = '' OR $1 = ANY(p.categories))
		  AND ($2 = '' OR EXISTS (SELECT 1 FROM unnest(p.cities) c WHERE lower(c) = lower($2)))
		  AND ($3::bigint = 0 OR k.price >= $3) AND ($4::bigint = 0 OR k.price <= $4)`
	args := []any{f.Category, f.City, f.MinPrice, f.MaxPrice}
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*)`+from, args...).Scan(&total); err != nil {
		return out, err
	}
	out.TotalPages = max(1, (total+talentPageSize-1)/talentPageSize)
	rows, err := r.pool.Query(ctx, `SELECT p.slug, p.name, p.headline, p.photo_url, p.categories, p.cities, p.availability, k.price, k.currency`+from+
		` ORDER BY p.availability, p.created_at DESC, p.id LIMIT $5 OFFSET $6`, append(args, talentPageSize, (max(f.Page, 1)-1)*talentPageSize)...)
	if err != nil {
		return out, err
	}
	out.Talents, err = pgx.CollectRows(rows, pgx.RowToStructByPos[models.TalentCard])
	return out, err
}

// Save membuat profil (sekaligus menandai akunnya talent) atau memperbaruinya. Slug dan status tidak berubah.
func (r *Talent) Save(ctx context.Context, userID, slug string, in models.TalentInput) (models.TalentProfile, error) {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO talent_profiles (user_id, slug, name, headline, bio, categories, cities) VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (user_id) DO UPDATE SET name = $3, headline = $4, bio = $5, categories = $6, cities = $7, updated_at = now()`,
			userID, slug, in.Name, in.Headline, in.Bio, in.Categories, in.Cities); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE users SET is_talent = true WHERE id = $1`, userID)
		return err
	})
	if err != nil {
		return models.TalentProfile{}, err
	}
	return r.ByUser(ctx, userID)
}

func (r *Talent) one(ctx context.Context, sql string, args ...any) error {
	tag, err := r.pool.Exec(ctx, sql, args...)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// SetPhoto mengembalikan alamat foto lama supaya filenya bisa dihapus.
func (r *Talent) SetPhoto(ctx context.Context, userID, url string) (old string, err error) {
	err = r.pool.QueryRow(ctx, `UPDATE talent_profiles p SET photo_url = $2, updated_at = now() FROM talent_profiles o
		WHERE p.user_id = $1 AND o.id = p.id RETURNING o.photo_url`, userID, url).Scan(&old)
	return old, notFound(err)
}

func (r *Talent) SetAvailability(ctx context.Context, userID, value string) error {
	return r.one(ctx, `UPDATE talent_profiles SET availability = $2 WHERE user_id = $1`, userID, value)
}

// SetStatus hanya mengubah profil yang statusnya masih salah satu dari from.
func (r *Talent) SetStatus(ctx context.Context, id string, from []string, to, reason string) error {
	err := r.one(ctx, `UPDATE talent_profiles SET status = $3, rejection_reason = $4, updated_at = now() WHERE id = $1 AND status = ANY($2)`, id, from, to, reason)
	if errors.Is(err, ErrNotFound) {
		return ErrState
	}
	return err
}

// limited menjalankan add kalau jumlahnya masih di bawah batas. Baris profil dikunci supaya dua request bersamaan tidak melewatinya.
func (r *Talent) limited(ctx context.Context, profileID, count string, limit int, add func(pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var n int
		if _, err := tx.Exec(ctx, `SELECT 1 FROM talent_profiles WHERE id = $1 FOR UPDATE`, profileID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, count, profileID).Scan(&n); err != nil {
			return err
		}
		if n >= limit {
			return ErrQuota
		}
		return add(tx)
	})
}

func (r *Talent) AddPackage(ctx context.Context, profileID, currency string, in models.PackageInput) error {
	return r.limited(ctx, profileID, `SELECT count(*) FROM talent_packages WHERE profile_id = $1 AND is_active`, models.MaxPackages, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO talent_packages (profile_id, title, description, price, currency, duration_hours) VALUES ($1, $2, $3, $4, $5, $6)`,
			profileID, in.Title, in.Description, in.Price, currency, in.DurationHours)
		return err
	})
}

func (r *Talent) UpdatePackage(ctx context.Context, profileID, id string, in models.PackageInput) error {
	return r.one(ctx, `UPDATE talent_packages SET title = $3, description = $4, price = $5, duration_hours = $6 WHERE id = $2 AND profile_id = $1 AND is_active`,
		profileID, id, in.Title, in.Description, in.Price, in.DurationHours)
}

func (r *Talent) RemovePackage(ctx context.Context, profileID, id string) error {
	return r.one(ctx, `UPDATE talent_packages SET is_active = false WHERE id = $2 AND profile_id = $1 AND is_active`, profileID, id)
}

func (r *Talent) AddPortfolio(ctx context.Context, profileID, url, kind, caption string) error {
	return r.limited(ctx, profileID, `SELECT count(*) FROM talent_portfolio WHERE profile_id = $1`, models.MaxPortfolio, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO talent_portfolio (profile_id, media_url, media_type, caption) VALUES ($1, $2, $3, $4)`, profileID, url, kind, caption)
		return err
	})
}

// RemovePortfolio mengembalikan alamat media yang dihapus.
func (r *Talent) RemovePortfolio(ctx context.Context, profileID, id string) (url string, err error) {
	err = r.pool.QueryRow(ctx, `DELETE FROM talent_portfolio WHERE id = $2 AND profile_id = $1 RETURNING media_url`, profileID, id).Scan(&url)
	return url, notFound(err)
}

// AdminList: antrean moderasi, yang menunggu lebih dulu.
func (r *Talent) AdminList(ctx context.Context, status string) ([]models.TalentAdminRow, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+profileColumns+`, u.full_name, u.email,
		(SELECT k.status FROM kyc_verifications k WHERE k.user_id = u.id ORDER BY k.submitted_at DESC LIMIT 1)
		FROM talent_profiles p JOIN users u ON u.id = p.user_id
		WHERE $1 = '' OR p.status = $1 ORDER BY (p.status <> 'PENDING'), p.updated_at DESC LIMIT 100`, status)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (a models.TalentAdminRow, err error) {
		err = row.Scan(append(profileFields(&a.TalentProfile), &a.FullName, &a.Email, &a.KYCStatus)...)
		return a, err
	})
	for i := range list {
		if list[i].TalentDetail, err = r.Detail(ctx, list[i].TalentProfile); err != nil {
			return nil, err
		}
	}
	return list, err
}

// CreateJob menyalin judul, harga, dan durasi dari paket aktif di database, bukan dari client.
func (r *Talent) CreateJob(ctx context.Context, profileID, customerID string, in models.JobInput) (id string, err error) {
	err = r.pool.QueryRow(ctx, `INSERT INTO talent_jobs (profile_id, package_id, customer_id, title, price, currency, duration_hours, job_date, location, note)
		SELECT profile_id, id, $3, title, price, currency, duration_hours, $4, $5, $6 FROM talent_packages WHERE id = $2 AND profile_id = $1 AND is_active
		RETURNING id::text`, profileID, in.PackageID, customerID, in.Date, in.Location, in.Note).Scan(&id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return "", ErrDuplicate
	}
	return id, notFound(err)
}

const jobQuery = `SELECT j.id::text, j.profile_id::text, p.user_id::text, j.customer_id::text, p.slug, j.title, j.price, j.currency, j.duration_hours,
	to_char(j.job_date, 'YYYY-MM-DD'), j.location, j.note, j.status, j.rejection_reason, j.created_at
	FROM talent_jobs j JOIN talent_profiles p ON p.id = j.profile_id`

func scanJob(row pgx.CollectableRow) (j models.TalentJob, err error) {
	err = row.Scan(&j.ID, &j.ProfileID, &j.TalentUserID, &j.CustomerID, &j.TalentSlug, &j.Title, &j.Price, &j.Currency, &j.DurationHours,
		&j.Date, &j.Location, &j.Note, &j.Status, &j.RejectionReason, &j.CreatedAt)
	return j, err
}

func (r *Talent) jobs(ctx context.Context, where string, arg any) ([]models.TalentJob, error) {
	rows, err := r.pool.Query(ctx, jobQuery+` WHERE `+where+` ORDER BY j.created_at DESC, j.id LIMIT 200`, arg)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanJob)
}

func (r *Talent) CustomerJobs(ctx context.Context, customerID string) ([]models.TalentJob, error) {
	return r.jobs(ctx, `j.customer_id = $1`, customerID)
}

func (r *Talent) TalentJobs(ctx context.Context, userID string) ([]models.TalentJob, error) {
	return r.jobs(ctx, `p.user_id = $1`, userID)
}

func (r *Talent) Job(ctx context.Context, id string) (models.TalentJob, error) {
	list, err := r.jobs(ctx, `j.id = $1`, id)
	if err == nil && len(list) == 0 {
		err = ErrNotFound
	}
	if err != nil {
		return models.TalentJob{}, err
	}
	return list[0], nil
}

func (r *Talent) SetJobStatus(ctx context.Context, id string, from []string, to, reason string) error {
	err := r.one(ctx, `UPDATE talent_jobs SET status = $3, rejection_reason = $4 WHERE id = $1 AND status = ANY($2)`, id, from, to, reason)
	if errors.Is(err, ErrNotFound) {
		return ErrState
	}
	return err
}

// ContactOpen: apakah customer punya job yang sudah diterima talent ini. Dipakai untuk membuka kontak di chat.
func (r *Talent) ContactOpen(ctx context.Context, customerID, talentUserID string) (ok bool, err error) {
	err = r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM talent_jobs j JOIN talent_profiles p ON p.id = j.profile_id
		WHERE j.customer_id = $1 AND p.user_id = $2 AND j.status IN ('CONFIRMED', 'COMPLETED'))`, customerID, talentUserID).Scan(&ok)
	return ok, err
}

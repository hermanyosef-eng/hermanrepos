package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"lockinspace/space-service/internal/models"
)

// SetUserActive menyimpan status akun dari auth-service. Aman diulang.
func (r *Repo) SetUserActive(ctx context.Context, userID string, active bool) error {
	sql := `INSERT INTO inactive_users (user_id) VALUES ($1) ON CONFLICT DO NOTHING`
	if active {
		sql = `DELETE FROM inactive_users WHERE user_id = $1`
	}
	_, err := r.pool.Exec(ctx, sql, userID)
	return err
}

// AddView mencatat satu kunjungan. Kunjungan pemilik ke space miliknya sendiri tidak dihitung.
func (r *Repo) AddView(ctx context.Context, slug, viewerID, ipHash string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO space_views (space_id, viewer_id, ip_hash)
		SELECT id, NULLIF($2, '')::uuid, $3 FROM spaces
		WHERE slug = $1 AND is_active AND provider_id IS DISTINCT FROM NULLIF($2, '')::uuid`, slug, viewerID, ipHash)
	return err
}

const selectSummary = `SELECT s.id::text, s.provider_id::text, s.title, s.slug, s.is_active, ` + available + `,
	(SELECT count(*) FROM space_views v WHERE v.space_id = s.id),
	concat_ws(', ', s.address, s.location_city), COALESCE(s.contact_phone, ''), ` + serving + ` FROM spaces s `

func (r *Repo) SummariesByID(ctx context.Context, ids []string) ([]models.SpaceSummary, error) {
	return r.summaries(ctx, `WHERE s.id = ANY($1::uuid[])`, ids)
}

func (r *Repo) SummariesByOwner(ctx context.Context, ownerID string) ([]models.SpaceSummary, error) {
	return r.summaries(ctx, `WHERE s.provider_id = $1 ORDER BY s.created_at DESC`, ownerID)
}

func (r *Repo) RoomSchedules(ctx context.Context, ownerID string) ([]models.RoomSchedule, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT r.id::text, r.name, s.title, s.timezone, r.created_at,
		       COALESCE((SELECT json_agg(json_build_object('day_of_week', h.day_of_week, 'open_time', left(h.open_time::text, 5),
		                 'close_time', left(h.close_time::text, 5)) ORDER BY h.day_of_week)
		                 FROM space_operating_hours h WHERE h.space_id = s.id), '[]')
		FROM rooms r JOIN spaces s ON s.id = r.space_id
		WHERE s.provider_id = $1 AND s.is_active AND r.is_active ORDER BY s.created_at, r.created_at, r.id`, ownerID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.RoomSchedule])
}

func (r *Repo) summaries(ctx context.Context, tail string, arg any) ([]models.SpaceSummary, error) {
	rows, err := r.pool.Query(ctx, selectSummary+tail, arg)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.SpaceSummary])
}

// PromoSpaces: hanya space yang sedang bisa dibooking, beserta foto pertamanya.
func (r *Repo) PromoSpaces(ctx context.Context, ownerIDs []string) ([]models.PromoSpace, error) {
	rows, err := r.pool.Query(ctx, `SELECT s.id::text, s.provider_id::text, s.title, s.slug, s.location_city,
		COALESCE((SELECT m.url FROM space_media m WHERE m.space_id = s.id AND m.media_type = 'IMAGE' ORDER BY m.sort_order LIMIT 1), ''),
		s.country, s.price_per_hour,
		COALESCE((SELECT json_agg(json_build_object('id', r.id, 'name', r.name) ORDER BY r.created_at) FROM rooms r WHERE r.space_id = s.id AND r.is_active), '[]')
		FROM spaces s WHERE s.provider_id = ANY($1::uuid[]) AND `+available+` ORDER BY s.title LIMIT 500`, ownerIDs)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[models.PromoSpace])
	for i := range list { // Kolomnya berisi negara; mata uang mengikuti negaranya.
		list[i].Currency = models.Currency(list[i].Currency)
	}
	return list, err
}

func (r *Repo) ErasePersonal(ctx context.Context, userID string) error {
	_, err := r.pool.Exec(ctx, `UPDATE spaces SET host_display_name = NULL, contact_phone = NULL WHERE provider_id = $1`, userID)
	return err
}

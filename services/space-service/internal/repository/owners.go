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
	concat_ws(', ', s.address, s.location_city), COALESCE(s.contact_phone, ''), s.is_active AND s.paused_at IS NOT NULL FROM spaces s `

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

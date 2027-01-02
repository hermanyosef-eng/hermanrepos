package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"lockinspace/inbox-service/internal/models"
)

const threadColumns = `id::text, community_id::text, title, type, created_at`

// ensureThread membuat thread komunitas kalau belum ada. Satu komunitas punya satu thread per jenis.
const ensureThread = `INSERT INTO inbox_threads (community_id, title, type) VALUES ($1, $2, $3)
	ON CONFLICT (community_id, type) DO UPDATE SET type = EXCLUDED.type RETURNING id::text`

func (r *Inbox) CommunityThreads(ctx context.Context, communityID, name string) ([]models.Thread, error) {
	for _, kind := range []string{models.ThreadAnnouncement, models.ThreadGroup} {
		if _, err := r.pool.Exec(ctx, ensureThread, communityID, name, kind); err != nil {
			return nil, err
		}
	}
	rows, err := r.pool.Query(ctx, `SELECT `+threadColumns+` FROM inbox_threads WHERE community_id = $1 ORDER BY type, created_at`, communityID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.Thread])
}

func (r *Inbox) Thread(ctx context.Context, id string) (models.Thread, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+threadColumns+` FROM inbox_threads WHERE id = $1`, id)
	if err != nil {
		return models.Thread{}, err
	}
	out, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[models.Thread])
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return out, err
}

// ThreadMessages mengembalikan 100 pesan terbaru, urut dari yang terlama.
func (r *Inbox) ThreadMessages(ctx context.Context, threadID string) ([]models.ThreadMessage, error) {
	rows, err := r.pool.Query(ctx, `SELECT * FROM (SELECT id::text, sender_id::text, body, created_at FROM inbox_messages
		WHERE thread_id = $1 ORDER BY created_at DESC, id LIMIT 100) m ORDER BY created_at, id`, threadID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.ThreadMessage])
}

func (r *Inbox) AddThreadMessage(ctx context.Context, threadID, senderID, body string) (out models.ThreadMessage, err error) {
	err = r.pool.QueryRow(ctx, `INSERT INTO inbox_messages (thread_id, sender_id, body) VALUES ($1, $2, $3) RETURNING id::text, sender_id::text, body, created_at`,
		threadID, senderID, body).Scan(&out.ID, &out.SenderID, &out.Body, &out.CreatedAt)
	return out, err
}

// AddJoinRequest mencatat permintaan di thread khusus leader. false berarti event ini sudah pernah diproses.
func (r *Inbox) AddJoinRequest(ctx context.Context, eventID, communityID, name, userID, body string) (added bool, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var thread string
		if err := tx.QueryRow(ctx, ensureThread, communityID, name, models.ThreadJoinRequest).Scan(&thread); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `INSERT INTO inbox_messages (thread_id, sender_id, body, event_id) VALUES ($1, $2, $3, $4) ON CONFLICT (event_id) DO NOTHING`, thread, userID, body, eventID)
		added = tag.RowsAffected() == 1
		return err
	})
	return added, err
}

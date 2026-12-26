package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"lockinspace/space-service/internal/models"
)

// Nama room hanya ditampilkan kalau space-nya punya lebih dari satu room.
const selectReview = `SELECT v.id::text, v.user_id::text, v.rating, v.comment, v.photo_urls, v.owner_reply, v.owner_replied_at, v.created_at,
	COALESCE((SELECT r.name FROM rooms r WHERE r.id = v.room_id AND (SELECT count(*) FROM rooms x WHERE x.space_id = v.space_id) > 1), ''),
	s.title, s.slug
	FROM space_reviews v JOIN spaces s ON s.id = v.space_id `

func scanReview(row pgx.CollectableRow) (v models.Review, err error) {
	err = row.Scan(&v.ID, &v.UserID, &v.Rating, &v.Comment, &v.PhotoURLs, &v.OwnerReply, &v.OwnerRepliedAt, &v.CreatedAt, &v.RoomName, &v.SpaceTitle, &v.SpaceSlug)
	return v, err
}

func (r *Repo) reviewPage(ctx context.Context, where, arg string, page int) (out models.ReviewPage, err error) {
	if err = r.pool.QueryRow(ctx, `SELECT count(*) FROM space_reviews v JOIN spaces s ON s.id = v.space_id `+where, arg).Scan(&out.Total); err != nil {
		return out, err
	}
	rows, err := r.pool.Query(ctx, selectReview+where+` ORDER BY v.created_at DESC, v.id LIMIT $2 OFFSET $3`,
		arg, models.ReviewPageSize, (page-1)*models.ReviewPageSize)
	if err != nil {
		return out, err
	}
	out.Reviews, err = pgx.CollectRows(rows, scanReview)
	out.HasMore = page*models.ReviewPageSize < out.Total
	return out, err
}

// SpaceReviews hanya untuk space yang tayang di country, sama seperti halaman detailnya.
func (r *Repo) SpaceReviews(ctx context.Context, spaceID, country string, page int) (models.ReviewPage, error) {
	var visible bool
	if err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM spaces s WHERE s.id = $1 AND s.country = $2 AND s.is_active)`, spaceID, country).Scan(&visible); err != nil {
		return models.ReviewPage{}, err
	}
	if !visible {
		return models.ReviewPage{}, ErrNotFound
	}
	return r.reviewPage(ctx, `WHERE v.space_id = $1`, spaceID, page)
}

func (r *Repo) OwnerReviews(ctx context.Context, ownerID string, page int) (models.ReviewPage, error) {
	return r.reviewPage(ctx, `WHERE s.provider_id = $1`, ownerID, page)
}

// CreateReview menyimpan ulasan dan menghitung ulang rating space dalam satu transaksi. Baris space dikunci dulu, jadi dua ulasan yang
// datang bersamaan tidak saling menimpa hasil hitungannya. ErrDuplicate berarti bookingnya sudah diulas.
func (r *Repo) CreateReview(ctx context.Context, b models.BookingRef, in models.ReviewInput) (v models.Review, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `SELECT 1 FROM spaces WHERE id = $1 FOR UPDATE`, b.SpaceID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		var id string
		if err := tx.QueryRow(ctx, `INSERT INTO space_reviews (booking_id, space_id, room_id, user_id, rating, comment, photo_urls)
			VALUES ($1, $2, (SELECT id FROM rooms WHERE id = $3 AND space_id = $2), $4, $5, $6, $7) RETURNING id::text`,
			b.ID, b.SpaceID, b.RoomID, b.RenterID, in.Rating, in.Comment, in.PhotoURLs).Scan(&id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE spaces SET (avg_rating, review_count) =
			(SELECT COALESCE(round(avg(rating), 2), 0), count(*) FROM space_reviews WHERE space_id = $1) WHERE id = $1`, b.SpaceID); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, selectReview+`WHERE v.id = $1`, id)
		if err != nil {
			return err
		}
		v, err = pgx.CollectExactlyOneRow(rows, scanReview)
		return err
	})
	return v, translate(err)
}

func (r *Repo) HasReview(ctx context.Context, bookingID string) (found bool, err error) {
	err = r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM space_reviews WHERE booking_id = $1)`, bookingID).Scan(&found)
	return found, err
}

// ReplyReview menambah atau mengganti balasan. Ulasan di space milik owner lain dijawab ErrNotFound.
func (r *Repo) ReplyReview(ctx context.Context, id, ownerID, text string) (models.Review, error) {
	tag, err := r.pool.Exec(ctx, `UPDATE space_reviews SET owner_reply = $3, owner_replied_at = now(), updated_at = now()
		WHERE id = $1 AND space_id IN (SELECT id FROM spaces WHERE provider_id = $2)`, id, ownerID, text)
	if err != nil {
		return models.Review{}, err
	}
	if tag.RowsAffected() == 0 {
		return models.Review{}, ErrNotFound
	}
	rows, err := r.pool.Query(ctx, selectReview+`WHERE v.id = $1`, id)
	if err != nil {
		return models.Review{}, err
	}
	v, err := pgx.CollectExactlyOneRow(rows, scanReview)
	return v, translate(err)
}

// ReviewedBookings berisi booking yang sudah diulas userID.
func (r *Repo) ReviewedBookings(ctx context.Context, userID string) ([]string, error) {
	rows, err := r.pool.Query(ctx, `SELECT booking_id::text FROM space_reviews WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

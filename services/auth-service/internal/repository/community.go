package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"lockinspace/auth-service/internal/models"
)

var (
	ErrCommunityName  = errors.New("nama komunitas sudah dipakai")
	ErrCommunityLimit = errors.New("terlalu banyak komunitas")
	ErrCommunityFull  = errors.New("komunitas sudah penuh")
	ErrAlreadyMember  = errors.New("sudah menjadi anggota")
	ErrRequestPending = errors.New("permintaan masih menunggu")
	ErrRequestTooSoon = errors.New("baru saja ditolak")
)

const (
	maxCommunitiesPerUser = 5
	maxCommunityMembers   = 500
	maxInvitesPerDay      = 20
	maxPendingRequests    = 200
	communityPageSize     = 12

	communityColumns = `c.id::text, c.slug, c.name, c.description, c.city, c.category, c.cover_image_url, c.invite_url, c.platform,
		(SELECT count(*) FROM community_members n JOIN users u ON u.id = n.user_id AND u.is_active WHERE n.community_id = c.id AND n.status = 'APPROVED')::int,
		(SELECT COALESCE(jsonb_agg(jsonb_build_object('initials', left(f.full_name, 1) || COALESCE(' ' || left(NULLIF(split_part(f.full_name, ' ', 2), ''), 1), ''), 'avatar_url', f.avatar_url)), '[]')
			FROM (SELECT u.full_name, u.avatar_url FROM community_members n JOIN users u ON u.id = n.user_id AND u.is_active AND u.role = 'customer'
				WHERE n.community_id = c.id AND n.status = 'APPROVED' ORDER BY u.avatar_url IS NULL, n.joined_at, n.id LIMIT 5) f)`
)

type Community struct{ pool *pgxpool.Pool }

func NewCommunity(pool *pgxpool.Pool) *Community { return &Community{pool} }

func communityErr(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.ConstraintName == "communities_name_idx" {
		return ErrCommunityName
	}
	return err
}

// List hanya berisi komunitas yang disetujui.
func (r *Community) List(ctx context.Context, f models.CommunityFilter) (out models.CommunityPage, err error) {
	like := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(f.Query) + "%"
	const from = ` FROM communities c WHERE c.status = 'APPROVED' AND ($1 = '' OR lower(c.city) = lower($1)) AND ($2 = '' OR c.category = $2)
		AND (c.name ILIKE $3 OR c.description ILIKE $3)`
	args := []any{f.City, f.Category, like}
	var total int
	if err = r.pool.QueryRow(ctx, `SELECT count(*)`+from, args...).Scan(&total); err != nil {
		return out, err
	}
	out.TotalPages = max(1, (total+communityPageSize-1)/communityPageSize)
	rows, err := r.pool.Query(ctx, `SELECT `+communityColumns+from+` ORDER BY c.approved_at DESC, c.id LIMIT $4 OFFSET $5`,
		append(args, communityPageSize, (max(f.Page, 1)-1)*communityPageSize)...)
	if err != nil {
		return out, err
	}
	if out.Communities, err = pgx.CollectRows(rows, pgx.RowToStructByPos[models.Community]); err != nil {
		return out, err
	}
	rows, err = r.pool.Query(ctx, `SELECT DISTINCT city FROM communities WHERE status = 'APPROVED' ORDER BY city`)
	if err != nil {
		return out, err
	}
	out.Cities, err = pgx.CollectRows(rows, pgx.RowTo[string])
	return out, err
}

func (r *Community) Published(ctx context.Context, slug string) (models.Community, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+communityColumns+` FROM communities c WHERE c.slug = $1 AND c.status = 'APPROVED'`, slug)
	if err != nil {
		return models.Community{}, err
	}
	out, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[models.Community])
	if errors.Is(err, pgx.ErrNoRows) {
		return out, ErrNotFound
	}
	return out, err
}

// Create membuat komunitas DRAFT dengan pembuatnya sebagai leader.
func (r *Community) Create(ctx context.Context, userID, slug string, in models.CommunityInput) (id string, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		// Kunci per user, supaya dua permintaan bersamaan tidak melewati batas.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('community:' || $1))`, userID); err != nil {
			return err
		}
		var owned int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM communities WHERE created_by = $1`, userID).Scan(&owned); err != nil {
			return err
		}
		if owned >= maxCommunitiesPerUser {
			return ErrCommunityLimit
		}
		err := tx.QueryRow(ctx, `INSERT INTO communities (name, slug, description, city, category, invite_url, platform, created_by)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id::text`, in.Name, slug, in.Description, in.City, in.Category, in.InviteURL, in.Platform, userID).Scan(&id)
		if err != nil {
			return communityErr(err)
		}
		_, err = tx.Exec(ctx, `INSERT INTO community_members (community_id, user_id, role, status) VALUES ($1, $2, 'FOUNDER', 'APPROVED')`, id, userID)
		return err
	})
	return id, err
}

const myColumns = communityColumns + `, c.status, COALESCE(c.rejection_reason, ''), m.role, CASE WHEN m.role IN ('FOUNDER', 'LEADER') THEN c.invite_code ELSE '' END`

// Mine: komunitas yang dibuat atau diikuti user.
func (r *Community) Mine(ctx context.Context, userID string) ([]models.MyCommunity, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+myColumns+` FROM communities c JOIN community_members m ON m.community_id = c.id AND m.user_id = $1 AND m.status = 'APPROVED'
		ORDER BY c.created_at DESC, c.id`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.MyCommunity])
}

// Member mengembalikan komunitas dari sudut pandang salah satu anggotanya; bukan anggota berarti ErrNotFound.
func (r *Community) Member(ctx context.Context, id, userID string) (models.MyCommunity, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+myColumns+` FROM communities c JOIN community_members m ON m.community_id = c.id AND m.user_id = $2 AND m.status = 'APPROVED'
		WHERE c.id = $1`, id, userID)
	if err != nil {
		return models.MyCommunity{}, err
	}
	out, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[models.MyCommunity])
	if errors.Is(err, pgx.ErrNoRows) {
		return out, ErrNotFound
	}
	return out, err
}

func (r *Community) Members(ctx context.Context, id string) ([]models.CommunityMember, error) {
	rows, err := r.pool.Query(ctx, `SELECT m.id::text, u.id::text, u.full_name, u.avatar_url, m.role, m.joined_at FROM community_members m JOIN users u ON u.id = m.user_id
		WHERE m.community_id = $1 AND m.status = 'APPROVED' AND u.is_active ORDER BY array_position(ARRAY['FOUNDER', 'LEADER', 'MEMBER']::varchar[], m.role), m.joined_at, m.id`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.CommunityMember])
}

// Update mengubah isian dan cover selama statusnya ada di from.
func (r *Community) Update(ctx context.Context, id string, from []string, in models.CommunityInput) error {
	tag, err := r.pool.Exec(ctx, `UPDATE communities SET name = $3, description = $4, city = $5, category = $6, invite_url = $7, platform = $8, updated_at = now()
		WHERE id = $1 AND status = ANY($2)`, id, from, in.Name, in.Description, in.City, in.Category, in.InviteURL, in.Platform)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return communityErr(err)
}

// SetCover mengembalikan URL cover lama supaya filenya bisa dihapus.
func (r *Community) SetCover(ctx context.Context, id string, from []string, url string) (old string, err error) {
	err = r.pool.QueryRow(ctx, `UPDATE communities c SET cover_image_url = $3, updated_at = now() FROM (SELECT id, cover_image_url FROM communities WHERE id = $1 FOR UPDATE) o
		WHERE c.id = o.id AND c.status = ANY($2) RETURNING o.cover_image_url`, id, from, url).Scan(&old)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return old, err
}

// Join menambahkan user lewat kode undangan. Bergabung dua kali tidak mengubah apa pun.
func (r *Community) Join(ctx context.Context, code, userID string) (id string, joined bool, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT id::text FROM communities WHERE invite_code = $1 FOR UPDATE`, code).Scan(&id); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		var count int
		var member bool
		if err := tx.QueryRow(ctx, `SELECT count(*), COALESCE(bool_or(user_id = $2), false) FROM community_members WHERE community_id = $1 AND status = 'APPROVED'`, id, userID).Scan(&count, &member); err != nil {
			return err
		}
		if member {
			return nil
		}
		if count >= maxCommunityMembers {
			return ErrCommunityFull
		}
		joined = true
		// Undangan dari leader: permintaan yang masih menunggu atau pernah ditolak langsung disetujui.
		_, err := tx.Exec(ctx, `INSERT INTO community_members (community_id, user_id, role, status) VALUES ($1, $2, 'MEMBER', 'APPROVED')
			ON CONFLICT (community_id, user_id) DO UPDATE SET status = 'APPROVED', role = 'MEMBER', joined_at = now()`, id, userID)
		return err
	})
	return id, joined, err
}

// RemoveMember tidak pernah mengeluarkan pendiri. onlyUser terisi berarti hanya boleh mengeluarkan dirinya sendiri;
// leader lain hanya bisa dikeluarkan pendiri atau keluar sendiri.
func (r *Community) RemoveMember(ctx context.Context, id, memberID, onlyUser, actorID string, founder bool) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var removed string
		err := tx.QueryRow(ctx, `DELETE FROM community_members WHERE community_id = $1 AND id = $2 AND role <> 'FOUNDER' AND ($3 = '' OR user_id::text = $3)
			AND (role <> 'LEADER' OR $5 OR user_id::text = $4) RETURNING user_id::text`, id, memberID, onlyUser, actorID, founder).Scan(&removed)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil || removed == actorID {
			return err
		}
		// Yang dikeluarkan masih memegang kode lamanya.
		_, err = tx.Exec(ctx, `UPDATE communities SET invite_code = replace(gen_random_uuid()::text, '-', '') WHERE id = $1`, id)
		return err
	})
}

// CountInvite memakai satu jatah email undangan hari ini; false berarti sudah habis.
func (r *Community) CountInvite(ctx context.Context, id string) (bool, error) {
	tag, err := r.pool.Exec(ctx, `UPDATE communities SET invites_sent = CASE WHEN invites_day = current_date THEN invites_sent + 1 ELSE 1 END, invites_day = current_date
		WHERE id = $1 AND (invites_day IS DISTINCT FROM current_date OR invites_sent < $2)`, id, maxInvitesPerDay)
	return tag.RowsAffected() == 1, err
}

// ByEmail mengembalikan akun customer aktif yang boleh diundang.
func (r *Community) ByEmail(ctx context.Context, email string) (name, address string, err error) {
	err = r.pool.QueryRow(ctx, `SELECT full_name, email FROM users WHERE lower(email) = lower($1) AND role = 'customer' AND is_active`, email).Scan(&name, &address)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", ErrNotFound
	}
	return name, address, err
}

// Submit mengajukan komunitas, hanya kalau anggotanya cukup. false berarti syaratnya belum terpenuhi.
func (r *Community) Submit(ctx context.Context, id string, from []string, min int) (bool, error) {
	tag, err := r.pool.Exec(ctx, `UPDATE communities c SET status = 'PENDING_APPROVAL', rejection_reason = NULL, updated_at = now()
		WHERE c.id = $1 AND c.status = ANY($2)
		AND (SELECT count(*) FROM community_members n JOIN users u ON u.id = n.user_id AND u.is_active WHERE n.community_id = c.id AND n.status = 'APPROVED') >= $3`, id, from, min)
	return tag.RowsAffected() == 1, err
}

func (r *Community) AdminList(ctx context.Context, status string) ([]models.AdminCommunity, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+communityColumns+`, c.status, COALESCE(c.rejection_reason, ''), l.full_name, l.email, c.created_at
		FROM communities c JOIN users l ON l.id = c.created_by WHERE $1 = '' OR c.status = $1 ORDER BY c.updated_at DESC, c.id LIMIT 200`, status)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.AdminCommunity])
}

// Decide mengubah status oleh admin dan mengembalikan leader serta nama komunitas untuk notifikasi.
func (r *Community) Decide(ctx context.Context, id, adminID string, from []string, to, reason string) (leader, name string, err error) {
	err = r.pool.QueryRow(ctx, `UPDATE communities SET status = $4::varchar, rejection_reason = NULLIF($5, ''), reviewed_by = $2, updated_at = now(),
		approved_at = CASE WHEN $4::varchar = 'APPROVED' THEN now() END WHERE id = $1 AND status = ANY($3) RETURNING created_by::text, name`,
		id, adminID, from, to, reason).Scan(&leader, &name)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", ErrNotFound
	}
	return leader, name, err
}

func (r *Community) Leaders(ctx context.Context, id string) ([]string, error) {
	rows, err := r.pool.Query(ctx, `SELECT m.user_id::text FROM community_members m JOIN users u ON u.id = m.user_id AND u.is_active
		WHERE m.community_id = $1 AND m.status = 'APPROVED' AND m.role IN ('FOUNDER', 'LEADER')`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// RequestJoin mencatat permintaan bergabung ke komunitas yang sudah tayang.
func (r *Community) RequestJoin(ctx context.Context, slug, userID, message string) (id, name string, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT id::text, name FROM communities WHERE slug = $1 AND status = 'APPROVED' FOR UPDATE`, slug).Scan(&id, &name)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		var status string
		var recent bool
		err = tx.QueryRow(ctx, `SELECT status, COALESCE(reviewed_at > now() - interval '24 hours', false) FROM community_members WHERE community_id = $1 AND user_id = $2`, id, userID).Scan(&status, &recent)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
		case err != nil:
			return err
		case status == models.MemberApproved:
			return ErrAlreadyMember
		case status == models.MemberPending:
			return ErrRequestPending
		case recent:
			return ErrRequestTooSoon
		}
		var pending int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM community_members WHERE community_id = $1 AND status = 'PENDING'`, id).Scan(&pending); err != nil {
			return err
		}
		if pending >= maxPendingRequests {
			return ErrCommunityFull
		}
		_, err = tx.Exec(ctx, `INSERT INTO community_members (community_id, user_id, role, status, join_message) VALUES ($1, $2, 'MEMBER', 'PENDING', NULLIF($3, ''))
			ON CONFLICT (community_id, user_id) DO UPDATE SET status = 'PENDING', join_message = EXCLUDED.join_message, reviewed_by = NULL, reviewed_at = NULL, joined_at = now()`, id, userID, message)
		return err
	})
	return id, name, err
}

func (r *Community) Membership(ctx context.Context, slug, userID string) (out models.Membership, err error) {
	err = r.pool.QueryRow(ctx, `SELECT c.id::text, COALESCE(m.status, ''), COALESCE(m.role, ''),
		CASE WHEN m.status = 'APPROVED' THEN c.invite_url ELSE '' END, c.platform FROM communities c
		LEFT JOIN community_members m ON m.community_id = c.id AND m.user_id = $2 WHERE c.slug = $1`, slug, userID).Scan(&out.CommunityID, &out.Status, &out.Role, &out.InviteURL, &out.Platform)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return out, err
}

func (r *Community) Requests(ctx context.Context, id string) ([]models.JoinRequest, error) {
	rows, err := r.pool.Query(ctx, `SELECT u.id::text, u.full_name, u.avatar_url, COALESCE(m.join_message, ''), m.joined_at FROM community_members m
		JOIN users u ON u.id = m.user_id AND u.is_active WHERE m.community_id = $1 AND m.status = 'PENDING' ORDER BY m.joined_at, m.id`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.JoinRequest])
}

// Review memutuskan satu permintaan yang masih menunggu.
func (r *Community) Review(ctx context.Context, id, userID, reviewerID, status string) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT 1 FROM communities WHERE id = $1 FOR UPDATE`, id); err != nil {
			return err
		}
		if status == models.MemberApproved {
			var count int
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM community_members WHERE community_id = $1 AND status = 'APPROVED'`, id).Scan(&count); err != nil {
				return err
			}
			if count >= maxCommunityMembers {
				return ErrCommunityFull
			}
		}
		tag, err := tx.Exec(ctx, `UPDATE community_members SET status = $4::varchar, reviewed_by = $3, reviewed_at = now(), joined_at = now()
			WHERE community_id = $1 AND user_id = $2 AND status = 'PENDING'`, id, userID, reviewerID, status)
		if err == nil && tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return err
	})
}

// Promote menjadikan anggota yang sudah disetujui sebagai leader.
func (r *Community) Promote(ctx context.Context, id, userID string) error {
	tag, err := r.pool.Exec(ctx, `UPDATE community_members SET role = 'LEADER' WHERE community_id = $1 AND user_id = $2 AND status = 'APPROVED' AND role = 'MEMBER'`, id, userID)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// Demote mengembalikan leader menjadi anggota. Hanya pendiri yang bisa; untuk orang lain barisnya tidak ditemukan.
// memberID adalah ID keanggotaan yang tampil di daftar anggota.
func (r *Community) Demote(ctx context.Context, id, founderID, memberID string) error {
	tag, err := r.pool.Exec(ctx, `UPDATE community_members SET role = 'MEMBER' WHERE community_id = $1 AND id::text = $3 AND role = 'LEADER'
		AND EXISTS (SELECT 1 FROM community_members WHERE community_id = $1 AND user_id = $2 AND role = 'FOUNDER' AND status = 'APPROVED')`, id, founderID, memberID)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// Webhook mengembalikan alamat webhook lengkap beserta pengaturan grupnya.
func (r *Community) Webhook(ctx context.Context, id string) (hook models.Webhook, platform, channel string, err error) {
	err = r.pool.QueryRow(ctx, `SELECT webhook_platform, COALESCE(external_webhook_url, ''), platform, invite_url FROM communities WHERE id = $1`, id).
		Scan(&hook.Platform, &hook.URL, &platform, &channel)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return hook, platform, channel, err
}

// SetIntegrations: url nil berarti webhook tidak diubah, channel nil berarti link grup tidak diubah.
func (r *Community) SetIntegrations(ctx context.Context, id, platform string, url, channelPlatform, channel *string) error {
	_, err := r.pool.Exec(ctx, `UPDATE communities SET webhook_platform = $2::varchar,
		external_webhook_url = CASE WHEN $2::varchar = 'NONE' THEN NULL ELSE COALESCE($3, external_webhook_url) END,
		platform = COALESCE($4, platform), invite_url = COALESCE($5, invite_url), updated_at = now() WHERE id = $1`, id, platform, url, channelPlatform, channel)
	return err
}

// SeedSample membuat satu komunitas contoh dari akun yang emailnya terdaftar; email pertama menjadi leader.
// Komunitas dengan nama yang sama tidak dibuat dua kali.
func (r *Community) SeedSample(ctx context.Context, slug string, in models.CommunityInput, status string, emails []string) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var id string
		err := tx.QueryRow(ctx, `INSERT INTO communities (name, slug, description, city, category, platform, created_by, status, approved_at)
			SELECT $1, $2, $3, $4, $5, $6, id, $7::varchar, CASE WHEN $7::varchar = 'APPROVED' THEN now() END FROM users WHERE email = $8
			ON CONFLICT DO NOTHING RETURNING id::text`, in.Name, slug, in.Description, in.City, in.Category, in.Platform, status, emails[0]).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO community_members (community_id, user_id, role, status)
			SELECT $1, id, CASE WHEN email = $2 THEN 'FOUNDER' ELSE 'MEMBER' END, 'APPROVED' FROM users WHERE email = ANY($3)`, id, emails[0], emails)
		return err
	})
}

// Reference menjawab nama komunitas, apakah tayang, dan apakah userID anggotanya.
func (r *Community) Reference(ctx context.Context, id, userID string) (out models.CommunityRef, err error) {
	err = r.pool.QueryRow(ctx, `SELECT c.id::text, c.name, c.slug, c.status = 'APPROVED',
		EXISTS (SELECT 1 FROM community_members m WHERE m.community_id = c.id AND m.user_id::text = $2 AND m.status = 'APPROVED'),
		EXISTS (SELECT 1 FROM community_members m WHERE m.community_id = c.id AND m.user_id::text = $2 AND m.status = 'APPROVED' AND m.role IN ('FOUNDER', 'LEADER'))
		FROM communities c WHERE c.id = $1`, id, userID).
		Scan(&out.ID, &out.Name, &out.Slug, &out.Approved, &out.Member, &out.Leader)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return out, err
}

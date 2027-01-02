// Package repository berisi akses data tabel users.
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
	ErrNotFound      = errors.New("user tidak ditemukan")
	ErrEmailTaken    = errors.New("email sudah terdaftar")
	ErrUsernameTaken = errors.New("username sudah dipakai")
)

type Users struct{ pool *pgxpool.Pool }

func NewUsers(pool *pgxpool.Pool) *Users { return &Users{pool} }

// latestKYC hanya bisa dipakai di query yang memuat tabel users tanpa alias.
const (
	latestKYC        = `(SELECT k.status FROM kyc_verifications k WHERE k.user_id = users.id ORDER BY k.submitted_at DESC LIMIT 1)`
	latestKYCCountry = `(SELECT k.country FROM kyc_verifications k WHERE k.user_id = users.id ORDER BY k.submitted_at DESC LIMIT 1)`
	capabilities     = `(SELECT array_remove(ARRAY[CASE WHEN p.can_list_spaces THEN 'spaces' END, CASE WHEN p.can_host_events THEN 'events' END,
		CASE WHEN p.can_host_experiences THEN 'experiences' END], NULL) FROM partner_capabilities p WHERE p.user_id = users.id)`
)

const columns = `id::text, full_name, username, email, password_hash, role, is_verified, created_at,
	phone, location, residential_address, password_changed_at, is_active, is_spaceowner, display_name, owner_display_name, owner_contact_phone, owner_contact_email, avatar_url,
	phone_verified_at IS NOT NULL, profile_completed, must_change_password, password_expires_at, coalesce(active_session, ''), session_seen_at, registered_country, ` + latestKYC + `, ` + latestKYCCountry + `, ` + capabilities

func scan(row pgx.Row) (models.User, error) {
	var u models.User
	err := row.Scan(&u.ID, &u.FullName, &u.Username, &u.Email, &u.PasswordHash, &u.Role, &u.IsVerified, &u.CreatedAt,
		&u.Phone, &u.Location, &u.ResidentialAddress, &u.PasswordChangedAt, &u.IsActive, &u.IsSpaceowner, &u.DisplayName, &u.OwnerDisplayName, &u.OwnerContactPhone, &u.OwnerContactEmail, &u.AvatarURL,
		&u.PhoneVerified, &u.ProfileCompleted, &u.MustChangePassword, &u.PasswordExpiresAt, &u.ActiveSession, &u.SessionSeenAt, &u.RegisteredCountry, &u.KYCStatus, &u.KYCCountry, &u.GrantedCapabilities)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, ErrNotFound
	}
	return u, err
}

// Create menyimpan pendaftaran yang sudah dirapikan. Negara kosong berarti belum dipilih.
func (r *Users) Create(ctx context.Context, in models.RegisterInput, hash string) (models.User, error) {
	u, err := scan(r.pool.QueryRow(ctx,
		`INSERT INTO users (full_name, username, email, password_hash, role, is_spaceowner, profile_completed, registered_country, owner_display_name)
		 VALUES ($1, NULLIF($2, ''), $3, $4, $5, $6, true, NULLIF($7, ''), NULLIF($8, '')) RETURNING `+columns,
		in.FullName, in.Username, in.Email, hash, in.Role, in.IsSpaceowner, in.RegisteredCountry, in.OwnerDisplayName))
	return u, uniqueErr(err)
}

// uniqueErr menerjemahkan pelanggaran UNIQUE menjadi error domain.
func uniqueErr(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		if pgErr.ConstraintName == "users_username_key" {
			return ErrUsernameTaken
		}
		return ErrEmailTaken
	}
	return err
}

// ByLogin mencari berdasarkan email atau username.
func (r *Users) ByLogin(ctx context.Context, login string) (models.User, error) {
	return scan(r.pool.QueryRow(ctx, `SELECT `+columns+` FROM users WHERE email = $1 OR username = $1`, login))
}

func (r *Users) ByID(ctx context.Context, id string) (models.User, error) {
	return scan(r.pool.QueryRow(ctx, `SELECT `+columns+` FROM users WHERE id = $1`, id))
}

// MarkVerified hanya berlaku jika email user masih sama dengan yang dikirimi link.
func (r *Users) MarkVerified(ctx context.Context, id, email string) error {
	_, err := r.pool.Exec(ctx, `UPDATE users SET is_verified = true, email_verified_at = COALESCE(email_verified_at, now()) WHERE id = $1 AND email = $2`, id, email)
	return err
}

// SeedAccount membuat akun jika ID, email, dan username-nya belum ada.
func (r *Users) SeedAccount(ctx context.Context, a models.SeedAccount, hash string) (bool, error) {
	tag, err := r.pool.Exec(ctx,
		`INSERT INTO users (id, full_name, username, email, password_hash, role, is_verified, email_verified_at, profile_completed,
		   is_spaceowner, registered_country, owner_display_name, display_name)
		 VALUES (COALESCE(NULLIF($1, '')::uuid, gen_random_uuid()), $2, NULLIF($3, ''), $4, $5, $6, true, now(), true,
		   $7, CASE WHEN $7 THEN $8 END, NULLIF($9, ''), NULLIF($10, '')) ON CONFLICT DO NOTHING`,
		a.ID, a.FullName, a.Username, a.Email, hash, a.Role, a.OwnerDisplayName != "" || models.IsAdmin(a.Role), models.HomeCountry(),
		a.OwnerDisplayName, a.DisplayName)
	return tag.RowsAffected() == 1, err
}

// RenameSeed memperbarui akun bawaan yang masih memakai nama dari seed lama. Nama yang sudah diganti pemiliknya,
// alias yang sudah terisi, dan nama yang sudah terverifikasi tidak disentuh.
func (r *Users) RenameSeed(ctx context.Context, a models.SeedAccount) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE users SET full_name = $2, owner_display_name = COALESCE(owner_display_name, NULLIF($3, '')),
		   display_name = COALESCE(display_name, NULLIF($4, ''))
		 WHERE email = $1 AND full_name = $5 AND `+latestKYC+` IS DISTINCT FROM 'VERIFIED'`,
		a.Email, a.FullName, a.OwnerDisplayName, a.DisplayName, a.OldFullName)
	return err
}

// List mencari di nama, username, email, dan lokasi. Filter spaceowner memuat customer yang juga space owner. strpos membuat % dan _ dicari apa adanya.
func (r *Users) List(ctx context.Context, search, role string) ([]models.User, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+columns+` FROM users
		 WHERE deleted_at IS NULL AND ($1 = '' OR strpos(lower(concat_ws(E'\n', full_name, username, email, location)), lower($1)) > 0)
		   AND ($2 = '' OR role = $2 OR ($2 = 'spaceowner' AND role = 'customer' AND is_spaceowner))
		 ORDER BY created_at DESC, id`, search, role)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.User, error) { return scan(row) })
}

// Update hanya mengubah field yang tidak nil. Email dan telepon yang berganti menjadi belum terverifikasi.
// Role spaceowner mengaktifkan mode space owner dan role customer mencabutnya; keduanya tersimpan sebagai customer.
// Admin yang turun menjadi user biasa kehilangan alias, nama toko, dan kontak brand-nya, karena isinya boleh memuat nama atau kontak LockinSpace.
func (r *Users) Update(ctx context.Context, id string, in models.AdminUserInput) (models.User, error) {
	u, err := scan(r.pool.QueryRow(ctx,
		`UPDATE users SET
		   full_name   = COALESCE($2, full_name),
		   is_verified = is_verified AND email = COALESCE($3, email),
		   email_verified_at = CASE WHEN email = COALESCE($3, email) THEN email_verified_at END,
		   email       = COALESCE($3, email),
		   phone_verified_at = CASE WHEN phone = COALESCE($4, phone) THEN phone_verified_at END,
		   phone       = CASE WHEN $4::text IS NULL THEN phone ELSE NULLIF($4, '') END,
		   location    = CASE WHEN $5::text IS NULL THEN location ELSE NULLIF($5, '') END,
		   username    = CASE WHEN $6::text IS NULL THEN username ELSE NULLIF($6, '') END,
		   is_spaceowner = CASE $7::text WHEN 'spaceowner' THEN true WHEN 'customer' THEN false ELSE is_spaceowner END,
		   role        = CASE $7::text WHEN 'spaceowner' THEN 'customer' ELSE COALESCE($7, role) END,
		   owner_display_name    = CASE WHEN role IN ('superadmin', 'co_admin') AND $7::text IN ('customer', 'spaceowner') THEN NULL
		                              WHEN $8::text IS NULL THEN owner_display_name ELSE NULLIF($8, '') END,
		   display_name = CASE WHEN role IN ('superadmin', 'co_admin') AND $7::text IN ('customer', 'spaceowner') THEN NULL
		                       WHEN $10::text IS NULL THEN display_name ELSE NULLIF($10, '') END,
		   owner_contact_phone = CASE WHEN role IN ('superadmin', 'co_admin') AND $7::text IN ('customer', 'spaceowner') THEN NULL ELSE owner_contact_phone END,
		   owner_contact_email = CASE WHEN role IN ('superadmin', 'co_admin') AND $7::text IN ('customer', 'spaceowner') THEN NULL ELSE owner_contact_email END,
		   -- Spaceowner selalu punya negara; default-nya ID, sama dengan pendaftaran lewat API.
		   registered_country = COALESCE($9, registered_country, CASE WHEN $7 = 'spaceowner' THEN 'ID' END)
		 WHERE id = $1 AND deleted_at IS NULL RETURNING `+columns,
		id, in.Name, in.Email, in.Phone, in.Location, in.Username, in.Role, in.OwnerDisplayName, in.RegisteredCountry, in.DisplayName))
	return u, uniqueErr(err)
}

// UpdateBrand mengubah nama toko dan kontak brand-nya saja. Field nil tidak diubah.
func (r *Users) UpdateBrand(ctx context.Context, id string, in models.BrandInput) (models.User, error) {
	return scan(r.pool.QueryRow(ctx,
		`UPDATE users SET
		   owner_display_name  = CASE WHEN $2::text IS NULL THEN owner_display_name ELSE NULLIF($2, '') END,
		   owner_contact_phone = CASE WHEN $3::text IS NULL THEN owner_contact_phone ELSE NULLIF($3, '') END,
		   owner_contact_email = CASE WHEN $4::text IS NULL THEN owner_contact_email ELSE NULLIF($4, '') END
		 WHERE id = $1 AND is_active RETURNING `+columns, id, in.OwnerDisplayName, in.OwnerContactPhone, in.OwnerContactEmail))
}

// BecomeSpaceowner mengaktifkan mode space owner. Location dan phone kosong berarti tetap memakai isi profil.
// AddCapabilities menambah kemampuan mitra dan menyimpan data mitranya. Yang sudah aktif tidak pernah dimatikan di sini.
// Mode space owner hanya menyala kalau "spaces" diminta.
func (r *Users) AddCapabilities(ctx context.Context, id string, caps []string, in models.SpaceownerInput) (out models.User, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO partner_capabilities AS p (user_id, can_list_spaces, can_host_events, can_host_experiences)
			VALUES ($1, 'spaces' = ANY($2), 'events' = ANY($2), 'experiences' = ANY($2))
			ON CONFLICT (user_id) DO UPDATE SET can_list_spaces = p.can_list_spaces OR EXCLUDED.can_list_spaces,
			  can_host_events = p.can_host_events OR EXCLUDED.can_host_events,
			  can_host_experiences = p.can_host_experiences OR EXCLUDED.can_host_experiences, updated_at = now()`, id, caps); err != nil {
			return err
		}
		out, err = scan(tx.QueryRow(ctx,
			`UPDATE users SET is_spaceowner = is_spaceowner OR 'spaces' = ANY($6), owner_display_name = $2,
			   phone_verified_at = CASE WHEN $5 THEN phone_verified_at END,
			   registered_country = COALESCE(registered_country, `+latestKYCCountry+`),
			   location = COALESCE(NULLIF($3, ''), location), phone = COALESCE(NULLIF($4, ''), phone)
			 WHERE id = $1 AND is_active RETURNING `+columns, id, in.OwnerDisplayName, in.Location, in.Phone, in.PhoneUnchanged, caps))
		return err
	})
	return out, err
}

// SetAvatar mengganti foto profil (nil berarti dihapus) dan mengembalikan URL yang lama.
func (r *Users) SetAvatar(ctx context.Context, id string, url *string) (old *string, err error) {
	err = r.pool.QueryRow(ctx,
		`UPDATE users u SET avatar_url = $2 FROM (SELECT id, avatar_url FROM users WHERE id = $1 FOR UPDATE) o
		 WHERE u.id = o.id RETURNING o.avatar_url`, id, url).Scan(&old)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return old, err
}

const setPassword = `UPDATE users SET password_hash = $2, password_changed_at = now(), must_change_password = false,
	password_expires_at = CASE WHEN role = 'co_admin' THEN now() + interval '30 days' END WHERE id = $1`

func (r *Users) SetPassword(ctx context.Context, id, hash string) error {
	_, err := r.pool.Exec(ctx, setPassword, id, hash)
	return err
}

// SetActive mengganti status akun. Perubahan baru disimpan jika sync berhasil, jadi status di service lain
// tidak pernah tertinggal dari database ini.
func (r *Users) SetActive(ctx context.Context, id string, active bool, sync func() error) (u models.User, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		u, err = scan(tx.QueryRow(ctx, `UPDATE users SET is_active = $2 WHERE id = $1 AND deleted_at IS NULL RETURNING `+columns, id, active))
		if err != nil {
			return err
		}
		return sync()
	})
	return u, err
}

// Lookup mengembalikan data ringkas untuk service lain. ID yang tidak ada dilewati.
// Accounts mengembalikan akun lengkap untuk daftar ID.
func (r *Users) Accounts(ctx context.Context, ids []string) ([]models.User, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+columns+` FROM users WHERE id = ANY($1::uuid[])`, ids)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.User, error) { return scan(row) })
}

func (r *Users) Lookup(ctx context.Context, ids []string) ([]models.UserSummary, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+columns+` FROM users WHERE id = ANY($1::uuid[])`, ids)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.UserSummary, error) {
		u, err := scan(row)
		return u.Summary(), err
	})
}

// ActiveAdmins mengembalikan semua admin yang bisa login.
func (r *Users) ActiveAdmins(ctx context.Context) ([]models.User, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+columns+` FROM users WHERE is_active AND role IN ('superadmin', 'co_admin')`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.User, error) { return scan(row) })
}

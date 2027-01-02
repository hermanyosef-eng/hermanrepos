package repository

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"lockinspace/auth-service/internal/models"
)

var (
	ErrOTPTooSoon  = errors.New("kode baru saja dikirim")
	ErrKYCActive   = errors.New("masih ada pengajuan yang menunggu atau sudah disetujui")
	ErrKYCReviewed = errors.New("pengajuan sudah diputuskan")
	ErrKYCDuplicate = errors.New("nomor identitas sudah dipakai akun lain")
	ErrBankLinked  = errors.New("rekening sudah terhubung")
	// ErrCountryChanged: negara akun berbeda dari negara dokumen.
	ErrCountryChanged = errors.New("negara akun berbeda dari negara dokumen")
)

const (
	OTPCooldown   = time.Minute
	otpMaxPerHour = 5
)

func isUnique(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// CompleteProfile hanya berlaku sekali, untuk akun OAuth yang profilnya belum lengkap.
func (r *Users) CompleteProfile(ctx context.Context, id string, in models.ProfileCompletion) (models.User, error) {
	u, err := scan(r.pool.QueryRow(ctx,
		`UPDATE users SET username = $2, phone = $3::text, location = $4, profile_completed = true,
		   phone_verified_at = CASE WHEN phone = $3::text THEN phone_verified_at END
		 WHERE id = $1 AND NOT profile_completed RETURNING `+columns, id, in.Username, in.Phone, in.Location))
	return u, uniqueErr(err)
}

func (r *Users) ByOAuth(ctx context.Context, provider, subject string) (models.User, error) {
	return scan(r.pool.QueryRow(ctx, `SELECT `+columns+` FROM users WHERE oauth_provider = $1 AND oauth_subject = $2`, provider, subject))
}

// CreateOAuth membuat customer tanpa password. Email-nya sudah dibuktikan provider.
func (r *Users) CreateOAuth(ctx context.Context, name, email, provider, subject string) (models.User, error) {
	u, err := scan(r.pool.QueryRow(ctx,
		`INSERT INTO users (full_name, email, password_hash, role, is_verified, email_verified_at, oauth_provider, oauth_subject)
		 VALUES ($1, $2, '', 'customer', true, now(), $3, $4) RETURNING `+columns, name, email, provider, subject))
	return u, uniqueErr(err)
}

// LinkOAuth mengingat akun provider. Akun yang sudah terhubung ke provider lain tidak diubah.
func (r *Users) LinkOAuth(ctx context.Context, id, provider, subject string) error {
	_, err := r.pool.Exec(ctx, `UPDATE users SET oauth_provider = $2, oauth_subject = $3 WHERE id = $1 AND oauth_provider IS NULL`, id, provider, subject)
	return err
}

// ConsumeToken mencabut token sekali pakai. false berarti sudah pernah dipakai.
func (r *Users) ConsumeToken(ctx context.Context, hash string, expires time.Time) (bool, error) {
	tag, err := r.pool.Exec(ctx, `INSERT INTO revoked_tokens (token_hash, expires_at) VALUES ($1, $2) ON CONFLICT DO NOTHING`, hash, expires)
	return tag.RowsAffected() == 1, err
}

// CreateOTP menyimpan kode baru. Baris user dikunci supaya dua permintaan bersamaan tidak melewati jeda.
func (r *Users) CreateOTP(ctx context.Context, o models.OTP) (id string, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT 1 FROM users WHERE id = $1 FOR UPDATE`, o.UserID); err != nil {
			return err
		}
		var tooSoon bool
		if err := tx.QueryRow(ctx,
			`SELECT count(*) FILTER (WHERE created_at > now() - $3::interval) > 0 OR count(*) >= $4
			 FROM otp_verifications WHERE user_id = $1 AND channel = $2 AND created_at > now() - interval '1 hour'`,
			o.UserID, o.Channel, OTPCooldown, otpMaxPerHour).Scan(&tooSoon); err != nil {
			return err
		}
		if tooSoon {
			return ErrOTPTooSoon
		}
		return tx.QueryRow(ctx,
			`INSERT INTO otp_verifications (user_id, channel, target, code_hash, expires_at) VALUES ($1, $2, $3, $4, $5) RETURNING id::text`,
			o.UserID, o.Channel, o.Target, o.CodeHash, o.ExpiresAt).Scan(&id)
	})
	return id, err
}

// DeleteOTP membuang kode yang gagal dikirim, supaya user bisa langsung mencoba lagi.
func (r *Users) DeleteOTP(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM otp_verifications WHERE id = $1`, id)
	return err
}

func (r *Users) LatestOTP(ctx context.Context, userID, channel string) (o models.OTP, err error) {
	err = r.pool.QueryRow(ctx,
		`SELECT id::text, user_id::text, channel, target, code_hash, expires_at, verified_at FROM otp_verifications
		 WHERE user_id = $1 AND channel = $2 ORDER BY created_at DESC LIMIT 1`, userID, channel).
		Scan(&o.ID, &o.UserID, &o.Channel, &o.Target, &o.CodeHash, &o.ExpiresAt, &o.VerifiedAt)
	return o, notFound(err)
}

// AttemptOTP menaikkan hitungan sebelum kode dibandingkan, jadi tebakan paralel tetap terhitung.
func (r *Users) AttemptOTP(ctx context.Context, id string) (attempts int, err error) {
	err = r.pool.QueryRow(ctx, `UPDATE otp_verifications SET attempts = attempts + 1 WHERE id = $1 RETURNING attempts`, id).Scan(&attempts)
	return attempts, notFound(err)
}

// ConfirmOTP menandai kode terpakai sekaligus email atau telepon user terverifikasi.
func (r *Users) ConfirmOTP(ctx context.Context, o models.OTP) (u models.User, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE otp_verifications SET verified_at = now() WHERE id = $1 AND verified_at IS NULL`, o.ID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		// Hanya berlaku kalau email atau nomornya belum diganti sejak kode dikirim.
		query := `UPDATE users SET is_verified = true, email_verified_at = now() WHERE id = $1 AND email = $2 RETURNING ` + columns
		if o.Channel == models.ChannelWhatsApp {
			query = `UPDATE users SET phone_verified_at = now() WHERE id = $1 AND phone = $2 RETURNING ` + columns
		}
		u, err = scan(tx.QueryRow(ctx, query, o.UserID, o.Target))
		return err
	})
	return u, err
}

const kycColumns = `k.id::text, k.user_id::text, k.country, k.document_type, k.id_number, k.id_document_url,
	k.selfie_with_id_url, k.photo_360_url, k.status,
	k.rejection_reason, k.reviewed_by::text, k.submitted_at, k.reviewed_at, k.full_name, k.address, k.details,
	k.file_deleted_at, k.id_number_hash, k.id_number_encrypted`

func scanKYC(row pgx.Row, extra ...any) (k models.KYC, err error) {
	var angles string
	dest := []any{&k.ID, &k.UserID, &k.Country, &k.DocumentType, &k.IDNumber, &k.IDDocumentURL,
		&k.SelfieWithIDURL, &angles, &k.Status,
		&k.RejectionReason, &k.ReviewedBy, &k.SubmittedAt, &k.ReviewedAt, &k.FullName, &k.Address, &k.Details,
		&k.FileDeletedAt, &k.IDNumberHash, &k.IDNumberEncrypted}
	if err := row.Scan(append(dest, extra...)...); err != nil {
		return k, notFound(err)
	}
	return k, json.Unmarshal([]byte(angles), &k.Photo360URL)
}

// CreateKYC menyimpan pengajuan sekaligus mengunci akun ke negara dokumennya. phone sudah dalam format internasional.
func (r *Users) CreateKYC(ctx context.Context, k models.KYC, phone string, phoneUnchanged bool) (models.KYC, error) {
	angles, err := json.Marshal(k.Photo360URL)
	if err != nil {
		return k, err
	}
	var saved models.KYC
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		// Dicek ulang di sini karena negara akun bisa diganti dari perangkat lain sejak service membacanya.
		tag, err := tx.Exec(ctx,
			`UPDATE users SET registered_country = $2, phone = $3::text, phone_verified_at = CASE WHEN $4 THEN phone_verified_at END,
			        full_name = COALESCE(NULLIF($5, ''), full_name)
			 WHERE id = $1 AND COALESCE(registered_country, $2) = $2`, k.UserID, k.Country, phone, phoneUnchanged, k.FullName)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrCountryChanged
		}
		// Dikunci per nomor, supaya dua akun tidak bisa mendaftarkan nomor yang sama secara bersamaan.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, k.IDNumberHash); err != nil {
			return err
		}
		var taken bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM kyc_verifications WHERE id_number_hash = $1 AND user_id <> $2 AND status <> 'REJECTED'
			AND user_id NOT IN (SELECT id FROM users WHERE deleted_at IS NOT NULL))`,
			k.IDNumberHash, k.UserID).Scan(&taken); err != nil {
			return err
		}
		if taken {
			return ErrKYCDuplicate
		}
		saved, err = scanKYC(tx.QueryRow(ctx,
			`INSERT INTO kyc_verifications AS k (user_id, country, document_type, id_number, id_document_url, selfie_with_id_url, photo_360_url, full_name, address, details, id_number_hash, id_number_encrypted)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) RETURNING `+kycColumns,
			k.UserID, k.Country, k.DocumentType, k.IDNumber, k.IDDocumentURL, k.SelfieWithIDURL, string(angles), k.FullName, k.Address, k.Details, k.IDNumberHash, k.IDNumberEncrypted))
		return err
	})
	if isUnique(err) {
		return saved, ErrKYCActive
	}
	return saved, err
}

// KYCByUser mengembalikan semua pengajuan user, terbaru lebih dulu.
func (r *Users) KYCByUser(ctx context.Context, userID string) ([]models.KYC, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+kycColumns+` FROM kyc_verifications k WHERE k.user_id = $1 ORDER BY k.submitted_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.KYC, error) { return scanKYC(row) })
}

func (r *Users) KYC(ctx context.Context, id string) (models.KYC, error) {
	return scanKYC(r.pool.QueryRow(ctx, `SELECT `+kycColumns+` FROM kyc_verifications k WHERE k.id = $1`, id))
}

// KYCQueue: status kosong berarti semua. Yang menunggu paling lama tampil paling atas.
func (r *Users) KYCQueue(ctx context.Context, status string) ([]models.KYCReview, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+kycColumns+`, u.full_name, u.email, u.role, u.is_active FROM kyc_verifications k JOIN users u ON u.id = k.user_id
		 WHERE $1 = '' OR k.status = $1
		 ORDER BY k.status <> 'PENDING', CASE WHEN k.status = 'PENDING' THEN k.submitted_at END, k.reviewed_at DESC LIMIT 200`, status)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (v models.KYCReview, err error) {
		v.KYC, err = scanKYC(row, &v.UserName, &v.UserEmail, &v.UserRole, &v.UserActive)
		return v, err
	})
}

// ReviewKYC hanya memutuskan pengajuan yang masih menunggu, jadi dua admin tidak bisa saling menimpa.
// Keputusan dan jejak auditnya disimpan dalam satu transaksi.
func (r *Users) ReviewKYC(ctx context.Context, id, reviewerID string, d models.KYCDecision) (k models.KYC, err error) {
	action := models.KTPApprove
	if d.Status == models.KYCRejected {
		action = models.KTPReject
	}
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		k, err = scanKYC(tx.QueryRow(ctx,
			`UPDATE kyc_verifications k SET status = $3, rejection_reason = NULLIF($4, ''), reviewed_by = NULLIF($2, '')::uuid, reviewed_at = now(),
			        files_purge_requested_at = CASE WHEN $5 THEN now() END
			 WHERE k.id = $1 AND k.status = 'PENDING' RETURNING `+kycColumns, id, reviewerID, d.Status, d.Reason, d.PurgeFiles))
		if err != nil {
			return err
		}
		return logKTP(ctx, tx, id, reviewerID, action, d.IP)
	})
	if errors.Is(err, ErrNotFound) {
		return k, ErrKYCReviewed
	}
	return k, err
}

type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

func logKTP(ctx context.Context, db execer, id, adminID, action, ip string) error {
	_, err := db.Exec(ctx, `INSERT INTO ktp_access_logs (verification_id, admin_user_id, action, ip_address) VALUES ($1, NULLIF($2, '')::uuid, $3, left($4, 64))`,
		id, adminID, action, ip)
	return err
}

// LogKTPArchive mencatat pembukaan arsip beserta dasar hukumnya.
func (r *Users) LogKTPArchive(ctx context.Context, id, adminID, ip, caseNumber, reason string) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO ktp_access_logs (verification_id, admin_user_id, action, ip_address, case_number, reason)
		VALUES ($1, $2, 'VIEW_ARCHIVE', left($3, 64), left($4, 100), left($5, 500))`, id, adminID, ip, caseNumber, reason)
	return err
}

// LogKTPAccess mencatat siapa membuka identitas. adminID kosong berarti sistem.
func (r *Users) LogKTPAccess(ctx context.Context, id, adminID, action, ip string) error {
	return logKTP(ctx, r.pool, id, adminID, action, ip)
}

// KYCToPurge adalah pengajuan disetujui yang fotonya belum terhapus.
func (r *Users) KYCToPurge(ctx context.Context) ([]models.KYC, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+kycColumns+` FROM kyc_verifications k WHERE k.files_purge_requested_at IS NOT NULL AND k.file_deleted_at IS NULL LIMIT 100`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.KYC, error) { return scanKYC(row) })
}

// MarkKYCPurged mengosongkan alamat foto dan nomor terenkripsi sesudah filenya terhapus.
func (r *Users) MarkKYCPurged(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `UPDATE kyc_verifications SET file_deleted_at = now(), id_number_encrypted = '',
		id_document_url = '', selfie_with_id_url = '', photo_360_url = '[]' WHERE id = $1`, id)
	return err
}

// UnprotectedKYC adalah pengajuan lama yang nomornya masih polos.
func (r *Users) UnprotectedKYC(ctx context.Context) ([]models.KYC, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+kycColumns+` FROM kyc_verifications k WHERE k.id_number_hash = ''`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.KYC, error) { return scanKYC(row) })
}

func (r *Users) ProtectKYC(ctx context.Context, k models.KYC) error {
	_, err := r.pool.Exec(ctx, `UPDATE kyc_verifications SET id_number = $2, id_number_hash = $3, id_number_encrypted = $4 WHERE id = $1 AND id_number_hash = ''`,
		k.ID, k.IDNumber, k.IDNumberHash, k.IDNumberEncrypted)
	return err
}

func (r *Users) Banks(ctx context.Context, country string) ([]models.Bank, error) {
	rows, err := r.pool.Query(ctx, `SELECT code, name, country FROM banks WHERE country = $1 ORDER BY lower(name)`, country)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.Bank])
}

func (r *Users) Bank(ctx context.Context, code string) (b models.Bank, err error) {
	err = r.pool.QueryRow(ctx, `SELECT code, name, country FROM banks WHERE code = $1`, code).Scan(&b.Code, &b.Name, &b.Country)
	return b, notFound(err)
}

// LinkBankAccount menjadikan rekening baru sebagai rekening utama.
func (r *Users) LinkBankAccount(ctx context.Context, userID string, b models.BankAccount) (models.BankAccount, error) {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		// Mengunci baris user, supaya dua rekening yang dihubungkan bersamaan tidak sama-sama menjadi utama.
		if _, err := tx.Exec(ctx, `SELECT 1 FROM users WHERE id = $1 FOR UPDATE`, userID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE user_bank_accounts SET is_primary = false WHERE user_id = $1`, userID); err != nil {
			return err
		}
		return tx.QueryRow(ctx,
			`INSERT INTO user_bank_accounts (user_id, bank_code, account_number, account_holder_name, is_verified, is_primary, provider_ref)
			 VALUES ($1, $2, $3, $4, $5, true, $6) RETURNING id::text, is_primary, created_at`,
			userID, b.BankCode, b.AccountNumber, b.HolderName, b.IsVerified, b.ProviderRef).Scan(&b.ID, &b.IsPrimary, &b.CreatedAt)
	})
	if isUnique(err) {
		return b, ErrBankLinked
	}
	return b, err
}

func (r *Users) BankAccounts(ctx context.Context, userID string) ([]models.BankAccount, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT a.id::text, a.bank_code, b.name, a.account_number, a.account_holder_name, a.is_verified, a.is_primary, a.created_at
		 FROM user_bank_accounts a JOIN banks b ON b.code = a.bank_code WHERE a.user_id = $1 ORDER BY a.is_primary DESC, a.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (a models.BankAccount, err error) {
		err = row.Scan(&a.ID, &a.BankCode, &a.BankName, &a.AccountNumber, &a.HolderName, &a.IsVerified, &a.IsPrimary, &a.CreatedAt)
		return a, err
	})
}

// DeleteBankAccount memutus rekening. Kalau itu rekening utama, rekening terbaru yang tersisa menggantikannya.
func (r *Users) DeleteBankAccount(ctx context.Context, userID, id string) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT 1 FROM users WHERE id = $1 FOR UPDATE`, userID); err != nil {
			return err
		}
		var primary bool
		if err := tx.QueryRow(ctx, `DELETE FROM user_bank_accounts WHERE id = $1 AND user_id = $2 RETURNING is_primary`, id, userID).Scan(&primary); err != nil {
			return notFound(err)
		}
		if !primary {
			return nil
		}
		_, err := tx.Exec(ctx,
			`UPDATE user_bank_accounts SET is_primary = true
			 WHERE id = (SELECT id FROM user_bank_accounts WHERE user_id = $1 ORDER BY created_at DESC LIMIT 1)`, userID)
		return err
	})
}

package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"lockinspace/auth-service/internal/models"
)

// DeleteAccount mengosongkan data pribadi satu akun. Barisnya tetap ada, karena booking, invoice, dan percakapan merujuk ke ID-nya.
// Perubahan baru disimpan jika sync berhasil. avatar adalah foto profil lama yang filenya masih harus dihapus.
func (r *Users) DeleteAccount(ctx context.Context, id, hash string, sync func() error) (avatar *string, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT avatar_url FROM users WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, id).Scan(&avatar)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE users SET full_name = $2, email = $3, password_hash = $4, username = NULL, phone = NULL, location = NULL, residential_address = NULL,
			   display_name = NULL, owner_display_name = NULL, owner_contact_phone = NULL, owner_contact_email = NULL, avatar_url = NULL, oauth_provider = NULL, oauth_subject = NULL,
			   is_verified = false, email_verified_at = NULL, phone_verified_at = NULL,
			   is_active = false, password_changed_at = now(), deleted_at = now()
			 WHERE id = $1`, id, models.DeletedName, models.DeletedEmail(id), hash); err != nil {
			return err
		}
		for _, sql := range []string{
			`DELETE FROM user_bank_accounts WHERE user_id = $1`,
			// Data identitas tetap disimpan sebagai arsip (hanya untuk penyidikan polisi); yang belum diperiksa ikut diarsipkan.
			`UPDATE kyc_verifications SET status = 'REJECTED', rejection_reason = 'Akun dihapus sebelum diperiksa', reviewed_at = now()
			   WHERE user_id = $1 AND status = 'PENDING'`,
			`DELETE FROM otp_verifications WHERE user_id = $1`,
			`DELETE FROM partner_capabilities WHERE user_id = $1`,
		// Komunitas yang didirikannya pindah ke leader atau anggota paling lama. Tanpa penerus, komunitasnya turun.
		`UPDATE community_members m SET role = 'FOUNDER' WHERE m.id IN (SELECT DISTINCT ON (n.community_id) n.id FROM community_members n
		   JOIN users u ON u.id = n.user_id AND u.is_active
		   JOIN community_members f ON f.community_id = n.community_id AND f.user_id = $1 AND f.role = 'FOUNDER'
		   WHERE n.user_id <> $1 AND n.status = 'APPROVED' ORDER BY n.community_id, n.role <> 'LEADER', n.joined_at, n.id)`,
		`UPDATE community_members f SET role = 'MEMBER' WHERE f.user_id = $1 AND f.role = 'FOUNDER'
		   AND EXISTS (SELECT 1 FROM community_members n WHERE n.community_id = f.community_id AND n.user_id <> $1 AND n.role = 'FOUNDER')`,
		`UPDATE communities c SET status = 'REJECTED', rejection_reason = 'Pengelola komunitas menghapus akunnya' WHERE c.status IN ('APPROVED', 'PENDING_APPROVAL')
		   AND EXISTS (SELECT 1 FROM community_members f WHERE f.community_id = c.id AND f.user_id = $1 AND f.role = 'FOUNDER')`,
		// Keanggotaan dan pesan perkenalannya ikut dihapus.
		`UPDATE community_members SET join_message = NULL WHERE user_id = $1`,
		`DELETE FROM community_members WHERE user_id = $1 AND role <> 'FOUNDER'`,
			// Profil talent turun dan dikosongkan; job yang masih berjalan dibatalkan, riwayatnya tetap ada.
			`UPDATE talent_jobs SET status = 'CANCELLED' WHERE status IN ('REQUESTED', 'CONFIRMED')
			   AND (customer_id = $1 OR profile_id IN (SELECT id FROM talent_profiles WHERE user_id = $1))`,
			// Bintangnya tetap dihitung, tulisannya dihapus.
			`UPDATE talent_reviews SET comment = '' WHERE customer_id = $1`,
			`DELETE FROM talent_certificates WHERE profile_id IN (SELECT id FROM talent_profiles WHERE user_id = $1)`,
			`DELETE FROM talent_portfolio WHERE profile_id IN (SELECT id FROM talent_profiles WHERE user_id = $1)`,
			`UPDATE talent_packages SET is_active = false WHERE profile_id IN (SELECT id FROM talent_profiles WHERE user_id = $1)`,
			`UPDATE talent_profiles SET status = 'HIDDEN', name = 'Akun dihapus', headline = '', bio = '', photo_url = '', cities = '{}' WHERE user_id = $1`,
		} {
			if _, err := tx.Exec(ctx, sql, id); err != nil {
				return err
			}
		}
		return sync()
	})
	return avatar, err
}

// PublicFiles mengembalikan URL foto profil talent dan portofolio milik akun, untuk dihapus dari penyimpanan.
func (r *Users) PublicFiles(ctx context.Context, id string) ([]string, error) {
	rows, err := r.pool.Query(ctx, `SELECT photo_url FROM talent_profiles WHERE user_id = $1 AND photo_url <> ''
		UNION ALL SELECT o.media_url FROM talent_portfolio o JOIN talent_profiles p ON p.id = o.profile_id WHERE p.user_id = $1 AND o.media_type = 'IMAGE'`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

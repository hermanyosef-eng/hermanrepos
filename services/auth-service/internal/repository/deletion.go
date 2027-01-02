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
			UPDATE users SET full_name = $2, email = $3, password_hash = $4, username = NULL, phone = NULL, location = NULL,
			   display_name = NULL, owner_display_name = NULL, owner_contact_phone = NULL, owner_contact_email = NULL, avatar_url = NULL, oauth_provider = NULL, oauth_subject = NULL,
			   is_verified = false, email_verified_at = NULL, phone_verified_at = NULL,
			   is_active = false, password_changed_at = now(), deleted_at = now()
			 WHERE id = $1`, id, models.DeletedName, models.DeletedEmail(id), hash); err != nil {
			return err
		}
		for _, sql := range []string{
			`DELETE FROM user_bank_accounts WHERE user_id = $1`,
			`DELETE FROM kyc_verifications WHERE user_id = $1`,
			`DELETE FROM otp_verifications WHERE user_id = $1`,
			`DELETE FROM partner_capabilities WHERE user_id = $1`,
		// Keanggotaan komunitas dan pesan perkenalannya ikut dihapus; pendiri tetap tercatat supaya komunitasnya punya pemilik.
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

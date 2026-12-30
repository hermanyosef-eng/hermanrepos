package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"

	"lockinspace/auth-service/internal/models"
)

// defaultNames adalah nama akun dari ADMIN_USERNAME, SPACEOWNER_USERNAME, dan CUSTOMER_USERNAME yang belum pernah diubah.
var defaultNames = []string{"Admin", "Raka Pratama", "Customer"}

// SeedSimulation membuat satu akun simulasi beserta KYC dan rekeningnya dalam satu transaksi. Akun yang sudah ada tidak disentuh,
// kecuali akun default dari .env yang belum pernah diisi: akun itu mendapat identitas dan password simulasi, sekali saja.
// files menyimpan foto dokumen setelah ID akunnya diketahui, dan hanya dipanggil kalau a.KYC terisi.
func (r *Users) SeedSimulation(ctx context.Context, a models.SimulationAccount, hash string, files func(userID string, k *models.KYC) error) (created bool, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var id string
		owner := a.OwnerDisplayName != ""
		err := tx.QueryRow(ctx, `
			INSERT INTO users (full_name, email, password_hash, role, is_verified, email_verified_at, profile_completed, phone, phone_verified_at,
			                   is_spaceowner, registered_country, owner_display_name, display_name, username)
			VALUES ($1, $2, $3, $4, true, now(), true, $5, now(), $6, CASE WHEN $6 THEN $7 END, NULLIF($8, ''), NULLIF($9, ''), $10)
			ON CONFLICT (email) DO UPDATE SET full_name = $1, password_hash = $3, password_changed_at = now(), must_change_password = false,
			    phone = $5, phone_verified_at = now(), is_spaceowner = $6, registered_country = CASE WHEN $6 THEN $7 END,
			    owner_display_name = NULLIF($8, ''), display_name = NULLIF($9, '')
			WHERE users.username = $10 AND users.role = $4 AND users.phone IS NULL AND users.full_name = ANY($11)
			  AND NOT EXISTS (SELECT 1 FROM kyc_verifications k WHERE k.user_id = users.id)
			RETURNING id::text`,
			a.FullName, a.Email, hash, a.Role, a.Phone, owner, models.HomeCountry(), a.OwnerDisplayName, a.DisplayName, a.Username, defaultNames).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			// Akun simulasi dari sebelum ada username.
			_, err = tx.Exec(ctx, `UPDATE users SET username = $2 WHERE email = $1 AND phone = $3 AND username IS NULL
				AND NOT EXISTS (SELECT 1 FROM users WHERE username = $2)`, a.Email, a.Username, a.Phone)
			if err != nil || a.KYC == nil {
				return err
			}
			// Akun simulasi yang identitasnya baru ditambahkan ke file seed.
			err = tx.QueryRow(ctx, `SELECT id::text FROM users u WHERE email = $1 AND phone = $2 AND deleted_at IS NULL
				AND NOT EXISTS (SELECT 1 FROM kyc_verifications k WHERE k.user_id = u.id)`, a.Email, a.Phone).Scan(&id)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
		} else if err != nil {
			return err
		} else {
			created = true
		}
		if a.KYC == nil {
			return nil
		}
		k := *a.KYC
		if err := files(id, &k); err != nil {
			return err
		}
		angles, err := json.Marshal(k.Photo360URL)
		if err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `
			INSERT INTO kyc_verifications (user_id, country, document_type, id_number, id_document_url, selfie_with_id_url, photo_360_url, status, reviewed_at, reviewed_by)
			VALUES ($1, $2, $3, $4, $5, $6, $7, 'VERIFIED', now(), (SELECT id FROM users WHERE email = $8))`,
			id, k.Country, k.DocumentType, k.IDNumber, k.IDDocumentURL, k.SelfieWithIDURL, string(angles), a.Reviewer); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO user_bank_accounts (user_id, bank_code, account_number, account_holder_name, is_verified, is_primary)
			SELECT $1::uuid, $2, $3, upper($4), true, true WHERE NOT EXISTS (SELECT 1 FROM user_bank_accounts WHERE user_id = $1::uuid)`, id, a.BankCode, a.AccountNumber, a.FullName)
		return err
	})
	return created, err
}

// IDsByEmail dipakai seed service lain untuk menautkan datanya ke akun. Email yang tidak ada dilewati.
func (r *Users) IDsByEmail(ctx context.Context, emails []string) (map[string]string, error) {
	rows, err := r.pool.Query(ctx, `SELECT email, id::text FROM users WHERE email = ANY($1) AND deleted_at IS NULL`, emails)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	var email, id string
	_, err = pgx.ForEachRow(rows, []any{&email, &id}, func() error {
		out[email] = id
		return nil
	})
	return out, err
}

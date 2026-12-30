package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"lockinspace/auth-service/internal/models"
)

var (
	ErrInsufficient = errors.New("saldo tidak cukup")
	ErrExpired      = errors.New("batas waktu bayar deposit sudah lewat")
	ErrKeyReused    = errors.New("kunci permintaan sudah dipakai untuk penarikan lain")
	ErrVoided       = errors.New("pembayaran booking ini sudah dibatalkan")
	ErrLimit        = errors.New("melewati batas saldo")
	ErrMove         = errors.New("status penarikan tidak bisa diubah ke situ")
)

// takeBalance memotong saldo. Syarat balance >= jumlah ada di UPDATE-nya sendiri, jadi dua pemotongan bersamaan tidak bisa
// memakai uang yang sama.
func takeBalance(ctx context.Context, tx pgx.Tx, userID, currency string, amount int64) (after int64, err error) {
	err = tx.QueryRow(ctx, `UPDATE customer_balances SET balance = balance - $3 WHERE user_id = $1 AND currency = $2 AND balance >= $3
		RETURNING balance`, userID, currency, amount).Scan(&after)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrInsufficient
	}
	return after, err
}

func addBalance(ctx context.Context, tx pgx.Tx, userID, currency string, amount int64) (after int64, err error) {
	err = tx.QueryRow(ctx, `INSERT INTO customer_balances (user_id, currency, balance) VALUES ($1, $2, $3)
		ON CONFLICT (user_id, currency) DO UPDATE SET balance = customer_balances.balance + EXCLUDED.balance RETURNING balance`,
		userID, currency, amount).Scan(&after)
	return after, err
}

func record(ctx context.Context, tx pgx.Tx, userID, kind, currency string, amount, after int64, bookingID *string, description string) error {
	_, err := tx.Exec(ctx, `INSERT INTO balance_transactions (user_id, type, amount, booking_id, description, balance_after, currency)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`, userID, kind, amount, bookingID, description, after, currency)
	return err
}

// lockBooking membuat pemotongan dan pembatalan untuk satu booking antre.
func lockBooking(ctx context.Context, tx pgx.Tx, bookingID string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, bookingID)
	return err
}

// Debit memotong saldo untuk satu booking. Aman diulang: pemotongan kedua untuk booking yang sama tidak terjadi.
func (r *Users) Debit(ctx context.Context, in models.Debit) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if err := lockBooking(ctx, tx, in.BookingID); err != nil {
			return err
		}
		var voided, done bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM balance_voids WHERE booking_id = $1),
			EXISTS (SELECT 1 FROM balance_transactions WHERE booking_id = $1 AND type = 'BOOKING_DEBIT')`, in.BookingID).Scan(&voided, &done); err != nil {
			return err
		}
		if voided {
			return ErrVoided
		}
		if done {
			return nil
		}
		after, err := takeBalance(ctx, tx, in.UserID, in.Currency, in.Amount)
		if err != nil {
			return err
		}
		return record(ctx, tx, in.UserID, "BOOKING_DEBIT", in.Currency, in.Amount, after, &in.BookingID, in.Description)
	})
}

// Reverse membatalkan pembayaran saldo booking yang tidak jadi: pemotongan yang sudah terjadi dikembalikan sekali, dan yang belum
// terjadi tidak akan pernah terjadi. returned true kalau ada uang yang kembali sekarang.
func (r *Users) Reverse(ctx context.Context, bookingID string) (returned bool, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if err := lockBooking(ctx, tx, bookingID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO balance_voids (booking_id) VALUES ($1) ON CONFLICT DO NOTHING`, bookingID); err != nil {
			return err
		}
		var userID, currency, description string
		var amount int64
		err := tx.QueryRow(ctx, `SELECT user_id::text, currency, amount, description FROM balance_transactions d
			WHERE d.booking_id = $1 AND d.type = 'BOOKING_DEBIT'
			  AND NOT EXISTS (SELECT 1 FROM balance_transactions c WHERE c.booking_id = $1 AND c.type = 'REFUND_CREDIT')`, bookingID).
			Scan(&userID, &currency, &amount, &description)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		after, err := addBalance(ctx, tx, userID, currency, amount)
		if err != nil {
			return err
		}
		returned = true
		return record(ctx, tx, userID, "REFUND_CREDIT", currency, amount, after, &bookingID, description)
	})
	return returned && err == nil, err
}

// CreateTopup menolak deposit yang membuat saldo, ditambah deposit yang belum dibayar hari ini, melewati limit.
func (r *Users) CreateTopup(ctx context.Context, userID, currency string, amount, limit int64) (t models.Topup, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT 1 FROM users WHERE id = $1 FOR UPDATE`, userID); err != nil {
			return err
		}
		var held int64
		if err := tx.QueryRow(ctx, `SELECT COALESCE((SELECT balance FROM customer_balances WHERE user_id = $1 AND currency = $2), 0)
			+ COALESCE((SELECT sum(amount) FROM balance_topups WHERE user_id = $1 AND currency = $2 AND status = 'PENDING'
			            AND created_at > $3), 0)`, userID, currency, time.Now().Add(-models.TopupWindow-models.TopupGrace)).Scan(&held); err != nil {
			return err
		}
		if amount > limit-held {
			return ErrLimit
		}
		return tx.QueryRow(ctx, `INSERT INTO balance_topups (user_id, currency, amount) VALUES ($1, $2, $3)
			RETURNING id::text, currency, amount, status, created_at`, userID, currency, amount).
			Scan(&t.ID, &t.Currency, &t.Amount, &t.Status, &t.CreatedAt)
	})
	return t, err
}

func (r *Users) SetTopupRef(ctx context.Context, id, ref string) error {
	_, err := r.pool.Exec(ctx, `UPDATE balance_topups SET payment_ref = $2 WHERE id = $1`, id, ref)
	return err
}

// SettleTopup menerapkan webhook deposit. Status hanya berpindah dari PENDING, jadi webhook yang datang berkali-kali menambah
// saldo satu kali. ref, amount, dan currency harus cocok dengan tagihannya.
func (r *Users) SettleTopup(ctx context.Context, id, ref, currency string, amount int64, paid bool) error {
	expired := false
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var userID, status, ownRef, ownCurrency string
		var ownAmount int64
		var created time.Time
		err := tx.QueryRow(ctx, `SELECT user_id::text, status, COALESCE(payment_ref, ''), currency, amount, created_at FROM balance_topups WHERE id = $1 FOR UPDATE`, id).
			Scan(&userID, &status, &ownRef, &ownCurrency, &ownAmount, &created)
		if errors.Is(err, pgx.ErrNoRows) || err == nil && (ownRef != ref || ownCurrency != currency || ownAmount != amount) {
			return ErrNotFound
		}
		expired = paid && status == models.TopupFailed && time.Since(created) > models.TopupWindow+models.TopupGrace
		if err != nil || status != models.TopupPending {
			return err
		}
		// Pembayaran yang lewat masa berlaku tidak menambah saldo; tagihannya ditutup.
		expired = paid && time.Since(created) > models.TopupWindow+models.TopupGrace
		next := models.TopupFailed
		if paid && !expired {
			next = models.TopupPaid
		}
		if _, err := tx.Exec(ctx, `UPDATE balance_topups SET status = $2, paid_at = CASE WHEN $2 = 'PAID' THEN now() END WHERE id = $1`, id, next); err != nil {
			return err
		}
		if !paid || expired {
			return nil
		}
		after, err := addBalance(ctx, tx, userID, currency, amount)
		if err != nil {
			return err
		}
		return record(ctx, tx, userID, "TOPUP", currency, amount, after, nil, "Virtual Account")
	})
	if err == nil && expired {
		err = ErrExpired
	}
	return err
}

const withdrawalColumns = `w.id::text, w.user_id::text, u.full_name, w.currency, w.amount, w.fee, w.bank_name, w.account_number,
	w.account_holder, w.status, w.note, w.created_at, w.decided_at`

// Withdrawals mengembalikan 100 pengajuan terbaru. userID kosong berarti semua orang, dengan yang belum selesai lebih dulu.
func (r *Users) Withdrawals(ctx context.Context, userID string) ([]models.Withdrawal, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+withdrawalColumns+` FROM withdrawals w JOIN users u ON u.id = w.user_id
		WHERE $1 = '' OR w.user_id = NULLIF($1, '')::uuid
		ORDER BY w.status IN ('PENDING', 'PROCESSING') DESC, w.created_at DESC LIMIT 200`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.Withdrawal])
}

// CreateWithdrawal memotong saldo dan mencatat pengajuan dalam satu transaksi. Idempotency key yang sama tidak memotong dua kali.
func (r *Users) CreateWithdrawal(ctx context.Context, w models.Withdrawal, key string) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `INSERT INTO withdrawals (user_id, currency, amount, fee, bank_name, account_number, account_holder, idempotency_key)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8) ON CONFLICT (user_id, idempotency_key) DO NOTHING`,
			w.UserID, w.Currency, w.Amount, w.Fee, w.BankName, w.AccountNumber, w.AccountHolder, key)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			// Permintaan ulang hanya dianggap berhasil kalau isinya sama.
			var same bool
			err = tx.QueryRow(ctx, `SELECT amount = $3 AND currency = $4 FROM withdrawals WHERE user_id = $1 AND idempotency_key = $2`,
				w.UserID, key, w.Amount, w.Currency).Scan(&same)
			if err == nil && !same {
				err = ErrKeyReused
			}
			return err
		}
		after, err := takeBalance(ctx, tx, w.UserID, w.Currency, w.Amount)
		if err != nil {
			return err
		}
		return record(ctx, tx, w.UserID, "WITHDRAWAL", w.Currency, w.Amount, after, nil, w.BankName)
	})
}

// DecideWithdrawal memindahkan status. Penolakan mengembalikan saldo, tepat sekali karena barisnya dikunci dan REJECTED adalah akhir.
func (r *Users) DecideWithdrawal(ctx context.Context, id, adminID, status, note string) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var userID, from, currency, bank string
		var amount int64
		err := tx.QueryRow(ctx, `SELECT user_id::text, status, currency, bank_name, amount FROM withdrawals WHERE id = $1 FOR UPDATE`, id).
			Scan(&userID, &from, &currency, &bank, &amount)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if !models.CanMove(from, status) || userID == adminID {
			return ErrMove
		}
		if _, err := tx.Exec(ctx, `UPDATE withdrawals SET status = $2, note = $3, decided_by = $4, decided_at = now() WHERE id = $1`,
			id, status, note, adminID); err != nil {
			return err
		}
		if status != models.WithdrawalRejected {
			return nil
		}
		after, err := addBalance(ctx, tx, userID, currency, amount)
		if err != nil {
			return err
		}
		return record(ctx, tx, userID, "WITHDRAWAL_RETURN", currency, amount, after, nil, bank)
	})
}

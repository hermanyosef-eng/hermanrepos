package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"lockinspace/auth-service/internal/models"
)

var errAlreadyRefunded = errors.New("booking ini sudah di-refund")

// CreditRefund menambah saldo dan mencatat mutasinya dalam satu transaksi. credited false berarti booking ini
// sudah pernah di-refund, dan saldonya tidak berubah.
func (r *Users) CreditRefund(ctx context.Context, in models.RefundInput) (credited bool, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		// UPDATE mengunci baris user, jadi dua refund yang datang bersamaan tidak saling menimpa saldo.
		var after int64
		err := tx.QueryRow(ctx, `UPDATE users SET customer_balance = customer_balance + $2 WHERE id = $1 RETURNING customer_balance`,
			in.UserID, in.Amount).Scan(&after)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `INSERT INTO balance_transactions (user_id, type, amount, booking_id, description, balance_after)
			VALUES ($1, 'REFUND_CREDIT', $2, $3, $4, $5)
			ON CONFLICT (booking_id) WHERE type = 'REFUND_CREDIT' DO NOTHING`, in.UserID, in.Amount, in.BookingID, in.Description, after)
		if err == nil && tag.RowsAffected() == 0 {
			err = errAlreadyRefunded // Membatalkan penambahan saldo di atas.
		}
		return err
	})
	if errors.Is(err, errAlreadyRefunded) {
		return false, nil
	}
	return err == nil, err
}

// Balance mengembalikan saldo dan 100 mutasi terbaru.
func (r *Users) Balance(ctx context.Context, userID string) (b models.Balance, err error) {
	// Satu snapshot, supaya saldo selalu cocok dengan mutasi teratas.
	err = pgx.BeginTxFunc(ctx, r.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT customer_balance FROM users WHERE id = $1`, userID).Scan(&b.Balance)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT id::text, type, amount, booking_id::text, description, balance_after, created_at
			FROM balance_transactions WHERE user_id = $1 ORDER BY created_at DESC, id LIMIT 100`, userID)
		if err != nil {
			return err
		}
		b.Transactions, err = pgx.CollectRows(rows, pgx.RowToStructByPos[models.BalanceTransaction])
		return err
	})
	return b, err
}

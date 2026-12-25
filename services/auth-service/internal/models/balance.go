package models

import (
	"strings"
	"time"
)

// BalanceTransaction adalah satu mutasi saldo customer. Amount selalu positif; arahnya ditentukan Type:
// REFUND_CREDIT dan TOPUP menambah, BOOKING_DEBIT dan WITHDRAWAL mengurangi.
type BalanceTransaction struct {
	ID           string    `json:"id"`
	Type         string    `json:"type"`
	Amount       int64     `json:"amount"`
	BookingID    *string   `json:"booking_id"`
	Description  string    `json:"description"`
	BalanceAfter int64     `json:"balance_after"`
	CreatedAt    time.Time `json:"created_at"`
}

// Balance adalah saldo customer. Tidak ada hubungannya dengan pendapatan space owner.
type Balance struct {
	Balance      int64                `json:"balance"`
	Transactions []BalanceTransaction `json:"transactions"` // terbaru lebih dulu
}

// RefundInput dikirim booking-service setelah pembatalan disetujui. Description berisi nama space.
type RefundInput struct {
	UserID      string `json:"user_id"`
	BookingID   string `json:"booking_id"`
	Amount      int64  `json:"amount"`
	Description string `json:"description"`
}

func (in RefundInput) Valid() bool {
	return in.UserID != "" && in.BookingID != "" && in.Amount > 0 && strings.TrimSpace(in.Description) != ""
}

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
	Currency     string    `json:"currency"`
	BookingID    *string   `json:"booking_id"`
	Description  string    `json:"description"`
	BalanceAfter int64     `json:"balance_after"`
	CreatedAt    time.Time `json:"created_at"`
}

// Balance adalah saldo customer. Tidak ada hubungannya dengan pendapatan space owner.
type Balance struct {
	Balances     []CurrencyBalance    `json:"balances"`     // satu per mata uang, kosong kalau belum pernah ada mutasi
	Transactions []BalanceTransaction `json:"transactions"` // terbaru lebih dulu
}

type CurrencyBalance struct {
	Currency string `json:"currency"`
	Balance  int64  `json:"balance"`
}

// Symbols adalah penulisan mata uang yang didukung.
var Symbols = map[string]string{"IDR": "Rp", "AUD": "A$", "JPY": "¥", "MYR": "RM", "SGD": "S$"}

// RefundInput dikirim booking-service setelah pembatalan disetujui. Description berisi nama space.
type RefundInput struct {
	UserID      string `json:"user_id"`
	BookingID   string `json:"booking_id"`
	Amount      int64  `json:"amount"`
	Currency    string `json:"currency"`
	Description string `json:"description"`
	RefundID    string `json:"refund_id"` // kosong berarti refund utama booking itu
}

func (in RefundInput) Valid() bool {
	return in.UserID != "" && in.BookingID != "" && in.Amount > 0 && Symbols[in.Currency] != "" && strings.TrimSpace(in.Description) != ""
}

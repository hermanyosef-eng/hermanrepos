package models

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	PayoutPending    = "PENDING"
	PayoutProcessing = "PROCESSING"
	PayoutPaid       = "PAID"
	PayoutRejected   = "REJECTED"

	maxPayoutNote = 500
)

var (
	ErrPayoutBalance = errors.New("nominal melebihi saldo")
	ErrPayoutFinal   = errors.New("status payout tidak bisa diubah lagi")
	ErrPayoutOwn     = errors.New("payout sendiri harus diputuskan admin lain")
)

// payoutMoves berisi perpindahan status yang diizinkan. PAID dan REJECTED sudah final.
var payoutMoves = map[string][]string{
	PayoutPending:    {PayoutProcessing, PayoutPaid, PayoutRejected},
	PayoutProcessing: {PayoutPaid, PayoutRejected},
}

// Wallet: Earned adalah pendapatan bersih yang sudah menjadi hak owner, Withdrawn yang sudah atau sedang ditarik.
type Wallet struct{ Earned, Withdrawn int64 }

// Available tidak pernah negatif, walau booking yang sudah selesai masih dibatalkan admin setelah uangnya ditarik.
func (w Wallet) Available() int64 { return max(0, w.Earned-w.Withdrawn) }

func (w Wallet) Withdraw(amount int64) (Wallet, error) {
	if amount <= 0 || amount > w.Available() {
		return w, ErrPayoutBalance
	}
	w.Withdrawn += amount
	return w, nil
}

type PayoutBalance struct {
	Currency  string `json:"currency"`
	Available int64  `json:"available"`
}

// BankAccount adalah rekening utama owner dari auth-service.
type BankAccount struct {
	BankName      string `json:"bank_name"`
	AccountNumber string `json:"account_number"`
	AccountHolder string `json:"account_holder_name"`
	IsVerified    bool   `json:"is_verified"`
}

type Payout struct {
	ID            string     `json:"id"`
	OwnerID       string     `json:"owner_id"`
	BankName      string     `json:"bank_name"`
	AccountNumber string     `json:"account_number"`
	AccountHolder string     `json:"account_holder"`
	Currency      string     `json:"currency"`
	Amount        int64      `json:"amount"`
	Status        string     `json:"status"`
	AdminNote     *string    `json:"admin_note"`
	ProcessedBy   *string    `json:"processed_by"`
	ProcessedAt   *time.Time `json:"processed_at"`
	CreatedAt     time.Time  `json:"created_at"`
	OwnerName     string     `json:"owner_name,omitempty"`
}

// ForOwner menyamarkan nomor rekening dan tidak menyebut admin mana yang memprosesnya.
func (p Payout) ForOwner() Payout {
	p.AccountNumber, p.ProcessedBy = MaskAccount(p.AccountNumber), nil
	return p
}

// MaskAccount hanya menyisakan empat angka terakhir.
func MaskAccount(s string) string {
	if len(s) <= 4 {
		return s
	}
	return strings.Repeat("•", len(s)-4) + s[len(s)-4:]
}

// OwnerPayouts adalah isi kartu Tarik Saldo.
type OwnerPayouts struct {
	Balances    []PayoutBalance `json:"balances"`
	KYCVerified bool            `json:"kyc_verified"`
	BankAccount *BankAccount    `json:"bank_account"` // nomornya disamarkan; nil berarti belum ada rekening
	Payouts     []Payout        `json:"payouts"`
}

type PayoutInput struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency" binding:"max=3"` // kosong berarti mata uang deployment ini
}

// PayoutDecision adalah keputusan admin.
type PayoutDecision struct {
	Status string `json:"status" binding:"required,max=20"`
	Note   string `json:"admin_note" binding:"max=4000"`
}

func (d *PayoutDecision) Normalize() []string {
	d.Note = strings.TrimSpace(d.Note)
	var errs []string
	if d.Status != PayoutProcessing && d.Status != PayoutPaid && d.Status != PayoutRejected {
		errs = append(errs, "Status harus PROCESSING, PAID, atau REJECTED")
	}
	if utf8.RuneCountInString(d.Note) > maxPayoutNote {
		errs = append(errs, "Catatan maksimal 500 karakter")
	}
	if d.Status == PayoutRejected && d.Note == "" {
		errs = append(errs, "Tulis alasan penolakan di catatan")
	}
	return errs
}

// Decide memindahkan status dan dompet sekaligus. Penolakan mengembalikan nominalnya ke saldo owner. Admin tidak bisa memutuskan
// penarikannya sendiri, termasuk superadmin.
func (p Payout) Decide(w Wallet, status, adminID string) (Wallet, error) {
	if strings.EqualFold(p.OwnerID, adminID) {
		return w, ErrPayoutOwn
	}
	for _, next := range payoutMoves[p.Status] {
		if next != status {
			continue
		}
		if status == PayoutRejected {
			w.Withdrawn -= p.Amount
		}
		return w, nil
	}
	return w, ErrPayoutFinal
}

// Obligations adalah tanggungan yang menahan penghapusan akun.
type Obligations struct {
	ActiveBookings int64 `json:"active_bookings"`
	OpenPayouts    int64 `json:"open_payouts"`
}

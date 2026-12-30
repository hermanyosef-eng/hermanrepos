package models

import "time"

// WalletRules adalah batas uang elektronik per mata uang, dalam satuan utuh. Batas saldo mengikuti ketentuan e-money Bank Indonesia
// (Rp2 juta tanpa identitas, Rp20 juta terverifikasi); mata uang lain disetarakan. Perlu dicek legal sebelum dipakai sungguhan.
type WalletRules struct {
	Currency        string `json:"currency"`
	MinTopup        int64  `json:"min_topup"`
	MinWithdrawal   int64  `json:"min_withdrawal"`
	WithdrawalFee   int64  `json:"withdrawal_fee"`
	MaxBalance      int64  `json:"max_balance"` // tergantung status KYC
	LimitUnverified int64  `json:"-"`
	LimitVerified   int64  `json:"-"`
}

var walletRules = map[string]WalletRules{
	"IDR": {Currency: "IDR", MinTopup: 10_000, MinWithdrawal: 50_000, LimitUnverified: 2_000_000, LimitVerified: 20_000_000},
	"AUD": {Currency: "AUD", MinTopup: 1, MinWithdrawal: 10, LimitUnverified: 200, LimitVerified: 2_000},
	"JPY": {Currency: "JPY", MinTopup: 100, MinWithdrawal: 1_000, LimitUnverified: 20_000, LimitVerified: 200_000},
	"MYR": {Currency: "MYR", MinTopup: 5, MinWithdrawal: 20, LimitUnverified: 500, LimitVerified: 5_000},
	"SGD": {Currency: "SGD", MinTopup: 1, MinWithdrawal: 10, LimitUnverified: 200, LimitVerified: 2_000},
}

func RulesFor(currency string, verified bool) (WalletRules, bool) {
	r, ok := walletRules[currency]
	r.MaxBalance = r.LimitUnverified
	if verified {
		r.MaxBalance = r.LimitVerified
	}
	return r, ok
}

// TopupWindow adalah masa berlaku tagihan Virtual Account; TopupGrace toleransi untuk webhook yang tiba sedikit terlambat.
const (
	TopupWindow = 24 * time.Hour
	TopupGrace  = 5 * time.Minute
)

const (
	TopupPending = "PENDING"
	TopupPaid    = "PAID"
	TopupFailed  = "FAILED"

	WithdrawalPending    = "PENDING"
	WithdrawalProcessing = "PROCESSING"
	WithdrawalPaid       = "PAID"
	WithdrawalRejected   = "REJECTED"
)

var withdrawalMoves = map[string][]string{
	WithdrawalPending:    {WithdrawalProcessing, WithdrawalPaid, WithdrawalRejected},
	WithdrawalProcessing: {WithdrawalPaid, WithdrawalRejected},
}

// CanMove: PAID dan REJECTED adalah akhir.
func CanMove(from, to string) bool {
	for _, s := range withdrawalMoves[from] {
		if s == to {
			return true
		}
	}
	return false
}

type Topup struct {
	ID        string    `json:"id"`
	Currency  string    `json:"currency"`
	Amount    int64     `json:"amount"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type Withdrawal struct {
	ID            string     `json:"id"`
	UserID        string     `json:"user_id"`
	UserName      string     `json:"user_name"`
	Currency      string     `json:"currency"`
	Amount        int64      `json:"amount"`
	Fee           int64      `json:"fee"`
	BankName      string     `json:"bank_name"`
	AccountNumber string     `json:"account_number"`
	AccountHolder string     `json:"account_holder_name"`
	Status        string     `json:"status"`
	Note          string     `json:"note"`
	CreatedAt     time.Time  `json:"created_at"`
	DecidedAt     *time.Time `json:"decided_at"`
}

// MaskedForOwner menyamarkan nomor rekening; hanya admin yang mentransfer butuh nomor lengkap.
func (w Withdrawal) MaskedForOwner() Withdrawal {
	w.AccountNumber = maskNumber(w.AccountNumber)
	return w
}

// Debit adalah pembayaran booking dari saldo, dikirim booking-service.
type Debit struct {
	UserID      string `json:"user_id"`
	BookingID   string `json:"booking_id"`
	Amount      int64  `json:"amount"`
	Currency    string `json:"currency"`
	Description string `json:"description"`
}

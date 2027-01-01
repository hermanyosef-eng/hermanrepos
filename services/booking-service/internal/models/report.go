package models

import "time"

// ReportRow adalah satu booking lunas di laporan. Angkanya snapshot saat booking dibuat. Untuk booking yang batal, yang tersisa
// hanya uang yang tidak dikembalikan: biaya admin, pajak, dan denda.
type ReportRow struct {
	BookingID        string    `json:"booking_id"`
	InvoiceNumber    string    `json:"invoice_number"`
	PaidAt           time.Time `json:"paid_at"`
	SpaceTitle       string    `json:"space_title"`
	Currency         string    `json:"currency"`
	Timezone         string    `json:"timezone"`
	Subtotal         int64     `json:"subtotal_amount"`
	Addons           int64     `json:"addon_amount"`
	PlatformDiscount int64     `json:"platform_discount"` // disubsidi platform
	OwnerDiscount    int64     `json:"owner_discount"`    // memotong pendapatan owner
	AdminFee         int64     `json:"admin_fee_amount"`
	TaxRate          Rate      `json:"tax_rate"`
	Tax              int64     `json:"tax_amount"`
	TotalPaid        int64     `json:"total_paid_amount"`
	CommissionRate   Rate      `json:"commission_rate"`
	Commission       int64     `json:"commission_amount"`
	Penalty          int64     `json:"cancel_penalty_amount"` // bagian dari OwnerNet, tanpa komisi
	OwnerNet         int64     `json:"owner_net_amount"`
	Refunded         int64     `json:"refund_amount"`
	Cancelled        bool      `json:"cancelled"`
	PayoutStatus     string    `json:"payout_status"`
}

// ReportTotals menjumlahkan satu mata uang. Transactions tidak menghitung booking yang batal; Refunds menghitungnya.
type ReportTotals struct {
	Currency         string `json:"currency"`
	Transactions     int64  `json:"transactions"`
	Subtotal         int64  `json:"subtotal_amount"` // GMV sewa
	Addons           int64  `json:"addon_amount"`
	PlatformDiscount int64  `json:"platform_discount"`
	OwnerDiscount    int64  `json:"owner_discount"`
	AdminFee         int64  `json:"admin_fee_amount"`
	Tax              int64  `json:"tax_amount"`
	TotalPaid        int64  `json:"total_paid_amount"`
	Commission       int64  `json:"commission_amount"`
	Penalty          int64  `json:"cancel_penalty_amount"`
	OwnerNet         int64  `json:"owner_net_amount"`
	Refunds          int64  `json:"refunds"`
	Refunded         int64  `json:"refunded_amount"` // uang yang dikembalikan ke customer
}

// Report adalah laporan satu bulan. Rows di JSON dibatasi ReportPreview; file unduhan memuat semuanya.
type Report struct {
	Year   int            `json:"year"`
	Month  int            `json:"month"`
	Totals []ReportTotals `json:"totals"`
	Rows   []ReportRow    `json:"transactions"`
	// Tiers hanya diisi untuk owner: tier komisi yang berlaku sekarang.
	Tiers []TierStatus `json:"tiers,omitempty"`
	// Tickets hanya diisi untuk admin: penjualan tiket event yang dibayar di bulan itu.
	Tickets []TicketRevenue `json:"tickets,omitempty"`
}

const ReportPreview = 200

// Receipt adalah booking lunas beserta nama untuk E-Receipt.
type Receipt struct {
	Booking
	CustomerName string
	HostContact  *HostContact // nil kalau tidak boleh dilihat atau tidak diisi
	AccessNote   string       // hanya untuk penyewanya sendiri
	Billing      Billing
}

// TicketRevenue adalah penjualan tiket satu event dalam sebulan. Yang sudah di-refund tidak ikut.
type TicketRevenue struct {
	EventTitle   string `json:"event_title"`
	Currency     string `json:"currency"`
	Tickets      int64  `json:"tickets"`
	Gross        int64  `json:"gross_amount"`
	Commission   int64  `json:"commission_amount"` // pendapatan platform; event buatan admin seluruhnya
	OrganizerNet int64  `json:"organizer_net_amount"`
}

package models

import "time"

const (
	ChargeAddon      = "ADDON"
	ChargeReschedule = "RESCHEDULE"
	ChargeExtend     = "EXTEND"

	ChargePending   = "PENDING"
	ChargePaid      = "PAID"
	ChargeCancelled = "CANCELLED"
	ChargeRefunded  = "REFUNDED"

	// OrderCutoff: pesanan ditutup 30 menit sebelum sesi berakhir.
	OrderCutoff = 30 * time.Minute
)

// Charge adalah tagihan tambahan sesudah booking lunas: pesanan item, atau selisih harga pindah jadwal.
type Charge struct {
	ID            string      `json:"id"`
	BookingID     string      `json:"booking_id"`
	Kind          string      `json:"kind"`
	Lines         []AddonLine `json:"lines"`
	RentAmount    int64       `json:"rent_amount"`
	AddonAmount   int64       `json:"addon_amount"`
	TaxAmount     int64       `json:"tax_amount"`
	CardFeeAmount int64       `json:"card_fee_amount"`
	Total         int64       `json:"total"`
	Commission    int64       `json:"-"`
	OwnerNet      int64       `json:"-"`
	Currency      string      `json:"currency"`
	Method        string      `json:"payment_method"`
	PaymentRef    string      `json:"-"`
	PaymentURL    string      `json:"payment_url,omitempty"`
	Status        string      `json:"status"`
	NewStart      *time.Time  `json:"new_start,omitempty"`
	NewEnd        *time.Time  `json:"new_end,omitempty"`
	Key           string      `json:"-"`
	ServedAt      *time.Time  `json:"served_at"`
	CreatedAt     time.Time   `json:"created_at"`
}

// NewCharge memakai tarif pajak dan komisi booking-nya. Biaya admin tidak ditarik dua kali.
func NewCharge(b Booking, kind string, rent int64, lines []AddonLine, method string) Charge {
	c := Charge{BookingID: b.ID, Kind: kind, Lines: lines, RentAmount: rent, AddonAmount: AddonTotal(lines), Currency: b.Currency, Method: method}
	base := c.RentAmount + c.AddonAmount
	c.TaxAmount = b.TaxRate.Of(base)
	c.Total = base + c.TaxAmount
	if method == MethodCard {
		c.CardFeeAmount = CardFee.Of(c.Total)
		c.Total += c.CardFeeAmount
	}
	c.Commission = b.CommissionRate.Of(base)
	c.OwnerNet = base - c.Commission
	return c
}

// CanOrder: booking lunas yang sesinya masih lebih dari 30 menit lagi berakhir.
func (b Booking) CanOrder(now time.Time) bool {
	return (b.Status == StatusConfirmed || b.Status == StatusCheckedIn) && !now.After(b.EndTime.Add(-OrderCutoff))
}

// Order di antrean owner.
type OwnerOrder struct {
	Charge
	SpaceTitle string    `json:"space_title"`
	StartTime  time.Time `json:"start_time"`
	EndTime    time.Time `json:"end_time"`
	Timezone   string    `json:"timezone"`
	Invoice    string    `json:"invoice_number"`
}

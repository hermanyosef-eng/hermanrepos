package models

import (
	"errors"
	"time"
)

var (
	// ErrTooSoon: jadwal paling cepat besok, menurut tanggal di kota space.
	ErrTooSoon = errors.New("jadwal harus mulai besok atau setelahnya")
	// ErrRescheduleLate: batas reschedule sudah lewat.
	ErrRescheduleLate = errors.New("batas reschedule sudah lewat")
)

// Policy adalah aturan reschedule dan pembatalan. Harinya dihitung menurut tanggal di kota space.
type Policy struct {
	RescheduleDeadlineDays   int  `json:"reschedule_deadline_days"`
	CancelFreeDaysBefore     int  `json:"cancel_free_days_before"`
	LateCancelPenaltyPercent Rate `json:"late_cancel_penalty_percent"`
}

// DaysUntil menghitung selisih tanggal: besok berarti 1, walaupun tinggal beberapa jam lagi.
func DaysUntil(start, now time.Time, loc *time.Location) int {
	day := func(t time.Time) time.Time {
		y, m, d := t.In(loc).Date()
		return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	}
	return int(day(start).Sub(day(now)) / (24 * time.Hour))
}

// CheckLead menolak jadwal yang mulai hari ini atau sudah lewat.
func CheckLead(start, now time.Time, loc *time.Location) error {
	if DaysUntil(start, now, loc) < 1 {
		return ErrTooSoon
	}
	return nil
}

func (b Booking) daysLeft(now time.Time) (int, error) {
	loc, err := time.LoadLocation(b.Timezone)
	if err != nil {
		return 0, err
	}
	return DaysUntil(b.StartTime, now, loc), nil
}

// CheckReschedule memeriksa batas waktu mengajukan reschedule. Jadwal barunya diperiksa terpisah dengan CheckLead.
func (b Booking) CheckReschedule(now time.Time) error {
	days, err := b.daysLeft(now)
	if err == nil && days < b.RescheduleDeadlineDays {
		err = ErrRescheduleLate
	}
	return err
}

// Settlement membagi uang satu booking lunas yang dibatalkan customer.
// PenaltyAmount + RefundAmount + AdminFeeAmount + TaxAmount selalu sama dengan total yang dibayar.
type Settlement struct {
	DaysBefore     int   `json:"days_before"`
	IsLate         bool  `json:"is_late"`
	PenaltyAmount  int64 `json:"cancel_penalty_amount"` // seluruhnya untuk pemilik space
	RefundAmount   int64 `json:"refund_amount"`         // ke saldo customer
	AdminFeeAmount int64 `json:"admin_fee_amount"`      // tidak dikembalikan
	TaxAmount      int64 `json:"tax_amount"`            // tidak dikembalikan
}

// Settle menghitung pembatalan oleh customer pada saat now. Denda dihitung dari harga sewa setelah diskon.
func (b Booking) Settle(now time.Time) (Settlement, error) {
	days, err := b.daysLeft(now)
	if err != nil {
		return Settlement{}, err
	}
	s := Settlement{DaysBefore: days, IsLate: days < b.CancelFreeDaysBefore, AdminFeeAmount: b.AdminFeeAmount, TaxAmount: b.TaxAmount}
	rent := b.SubtotalAmount - b.DiscountAmount
	if s.IsLate {
		s.PenaltyAmount = b.LateCancelPenaltyPercent.Of(rent)
	}
	s.RefundAmount = rent - s.PenaltyAmount
	return s, nil
}

// AgreedRefund adalah refund untuk pembatalan yang disetujui kedua pihak atau diputuskan admin: tanpa denda, dan hanya
// biaya admin yang tidak kembali.
func (b Booking) AgreedRefund() int64 { return b.TotalPrice - b.AdminFeeAmount }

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
	// ErrRescheduleLimit: jatah reschedule sudah dipakai.
	ErrRescheduleLimit = errors.New("jatah reschedule sudah habis")
)

// MaxReschedules adalah berapa kali satu booking boleh dipindah.
const MaxReschedules = 1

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

func (b Booking) daysLeft(start, now time.Time) (int, error) {
	loc, err := time.LoadLocation(b.Timezone)
	if err != nil {
		return 0, err
	}
	return DaysUntil(start, now, loc), nil
}

// penaltyStart adalah jadwal yang dipakai menghitung denda: yang lebih awal antara jadwal awal dan jadwal sekarang. Tanpa ini, customer
// bisa memindahkan booking ke tanggal jauh lalu membatalkannya tanpa denda.
func (b Booking) penaltyStart() time.Time {
	if !b.OriginalStartAt.IsZero() && b.OriginalStartAt.Before(b.StartTime) {
		return b.OriginalStartAt
	}
	return b.StartTime
}

// CheckReschedule memeriksa jatah dan batas waktu mengajukan reschedule. Jadwal barunya diperiksa terpisah dengan CheckLead.
func (b Booking) CheckReschedule(now time.Time) error {
	if b.RescheduleCount >= MaxReschedules {
		return ErrRescheduleLimit
	}
	days, err := b.daysLeft(b.StartTime, now)
	if err == nil && days < b.RescheduleDeadlineDays {
		err = ErrRescheduleLate
	}
	return err
}

// Settlement membagi uang satu booking lunas yang dibatalkan customer.
// PenaltyAmount + RefundAmount + AdminFeeAmount selalu sama dengan total yang dibayar.
type Settlement struct {
	DaysBefore     int   `json:"days_before"` // sampai penaltyStart
	IsLate         bool  `json:"is_late"`
	PenaltyAmount  int64 `json:"cancel_penalty_amount"` // seluruhnya untuk pemilik space
	RefundAmount   int64 `json:"refund_amount"`         // ke saldo customer, termasuk seluruh pajaknya
	AdminFeeAmount int64 `json:"admin_fee_amount"`      // tidak dikembalikan
	TaxAmount      int64 `json:"tax_amount"`            // bagian pajak di RefundAmount
}

// Settle menghitung pembatalan oleh customer pada saat now. Denda dihitung dari harga sewa setelah diskon ditambah item tambahan, karena misalnya makanan sudah disiapkan.
func (b Booking) Settle(now time.Time) (Settlement, error) {
	days, err := b.daysLeft(b.penaltyStart(), now)
	if err != nil {
		return Settlement{}, err
	}
	// Sewa yang dibayar dengan jam paket kembali sebagai jam, bukan uang, dan tidak didenda.
	b.SubtotalAmount, b.TaxAmount = b.SubtotalAmount-b.PackageRent, b.TaxAmount-b.PackageTax
	s := Settlement{DaysBefore: days, IsLate: days < b.CancelFreeDaysBefore, AdminFeeAmount: b.AdminFeeAmount + b.CardFeeAmount, TaxAmount: b.TaxAmount}
	rent := b.SubtotalAmount - b.DiscountAmount + b.AddonAmount
	if s.IsLate {
		s.PenaltyAmount = b.LateCancelPenaltyPercent.Of(rent)
	}
	s.RefundAmount = rent - s.PenaltyAmount + b.TaxAmount
	return s, nil
}

// AgreedRefund adalah refund untuk pembatalan yang disetujui kedua pihak atau diputuskan admin: tanpa denda, dan hanya
// biaya admin yang tidak kembali.
func (b Booking) AgreedRefund() int64 { return b.TotalPrice - b.AdminFeeAmount - b.CardFeeAmount - b.PackageRent - b.PackageTax }

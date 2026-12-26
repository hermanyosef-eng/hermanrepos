package models

import "math"

// Policy adalah aturan reschedule dan pembatalan satu space. Hari dihitung menurut tanggal di kota space.
type Policy struct {
	// Reschedule paling lambat sekian hari sebelum jadwal mulai.
	RescheduleDeadlineDays int `json:"reschedule_deadline_days"`
	// Pembatalan sampai sekian hari sebelum jadwal mulai bebas denda.
	CancelFreeDaysBefore int `json:"cancel_free_days_before"`
	// Persen dari harga sewa setelah diskon, seluruhnya untuk pemilik space.
	LateCancelPenaltyPercent float64 `json:"late_cancel_penalty_percent"`
}

const maxPolicyDays = 60

var defaultPolicy = Policy{1, 3, 50}

// PolicyInput: kolom yang tidak dikirim memakai aturan yang tersimpan, atau bawaannya untuk space baru.
type PolicyInput struct {
	RescheduleDeadlineDays   *int     `json:"reschedule_deadline_days"`
	CancelFreeDaysBefore     *int     `json:"cancel_free_days_before"`
	LateCancelPenaltyPercent *float64 `json:"late_cancel_penalty_percent"`
}

func (p Policy) Input() PolicyInput {
	return PolicyInput{&p.RescheduleDeadlineDays, &p.CancelFreeDaysBefore, &p.LateCancelPenaltyPercent}
}

// Fill mengisi kolom yang tidak dikirim dari base.
func (in *PolicyInput) Fill(base Policy) {
	if in.RescheduleDeadlineDays == nil {
		in.RescheduleDeadlineDays = &base.RescheduleDeadlineDays
	}
	if in.CancelFreeDaysBefore == nil {
		in.CancelFreeDaysBefore = &base.CancelFreeDaysBefore
	}
	if in.LateCancelPenaltyPercent == nil {
		in.LateCancelPenaltyPercent = &base.LateCancelPenaltyPercent
	}
}

func (in *PolicyInput) Validate() []string {
	in.Fill(defaultPolicy)
	var errs []string
	if d := *in.RescheduleDeadlineDays; d < 1 || d > maxPolicyDays {
		errs = append(errs, "Batas reschedule harus 1 sampai 60 hari sebelum jadwal")
	}
	if d := *in.CancelFreeDaysBefore; d < 0 || d > maxPolicyDays {
		errs = append(errs, "Batas bebas denda harus 0 sampai 60 hari sebelum jadwal")
	}
	p := *in.LateCancelPenaltyPercent
	if !(p >= 0 && p <= 100) || math.Abs(p*100-math.Round(p*100)) > 1e-6 {
		errs = append(errs, "Denda pembatalan harus 0 sampai 100 persen")
	}
	return errs
}

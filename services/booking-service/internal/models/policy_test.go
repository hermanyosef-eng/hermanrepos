package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func zone(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	require.NoError(t, err)
	return loc
}

func TestCheckLead(t *testing.T) {
	wib, sydney := zone(t, "Asia/Jakarta"), zone(t, "Australia/Sydney")
	now := time.Date(2026, 12, 26, 23, 30, 0, 0, wib) // di Sydney sudah 27 Desember 03.30
	for _, tc := range []struct {
		name  string
		start time.Time
		loc   *time.Location
		ok    bool
	}{
		{"kemarin", now.AddDate(0, 0, -1), wib, false},
		{"hari ini, jamnya belum lewat", now.Add(20 * time.Minute), wib, false},
		{"besok, tinggal 30 menit lagi", now.Add(30 * time.Minute), wib, true},
		{"lusa", now.AddDate(0, 0, 2), wib, true},
		{"besok di Jakarta, hari ini di Sydney", time.Date(2026, 12, 27, 18, 0, 0, 0, sydney), sydney, false},
		{"besok di Sydney", time.Date(2026, 12, 28, 0, 0, 0, 0, sydney), sydney, true},
	} {
		assert.Equal(t, tc.ok, CheckLead(tc.start.UTC(), now.UTC(), tc.loc) == nil, tc.name)
	}
	// Sydney maju satu jam pada 4 Oktober 2026, jadi harinya hanya 23 jam.
	assert.Equal(t, 1, DaysUntil(time.Date(2026, 10, 5, 0, 0, 0, 0, sydney), time.Date(2026, 10, 4, 0, 0, 0, 0, sydney), sydney))
}

// Sewa Rp400.000, voucher owner Rp100.000, biaya admin Rp5.000, PPN 11% dari Rp300.000.
func bookingWith(p Policy) Booking {
	v := Voucher{ID: "v", VoucherInput: VoucherInput{Code: "HEMAT", Percent: 2500}, CreatedByRole: VoucherByOwner}
	b := Booking{Status: StatusConfirmed, Timezone: "Asia/Jakarta", Policy: p, Price: Calculate(400_000, 0, Fees{Admin: 5000, Tax: 1100}, 2500, &v)}
	b.TotalPrice = b.TotalPaidAmount
	return b
}

func TestSettle(t *testing.T) {
	wib := zone(t, "Asia/Jakarta")
	now := time.Date(2026, 12, 26, 15, 0, 0, 0, wib)
	for _, tc := range []struct {
		name            string
		start           time.Time
		free            int
		percent         Rate
		penalty, refund int64
	}{
		{"tepat H-3", time.Date(2026, 12, 29, 9, 0, 0, 0, wib), 3, 5000, 0, 333_000},
		{"H-2 kena denda 50%", time.Date(2026, 12, 28, 20, 0, 0, 0, wib), 3, 5000, 150_000, 183_000},
		{"H-2 dengan batas H-1", time.Date(2026, 12, 28, 20, 0, 0, 0, wib), 1, 5000, 0, 333_000},
		{"hari-H denda 100%", time.Date(2026, 12, 26, 20, 0, 0, 0, wib), 1, 10000, 300_000, 33_000},
		{"denda 0%", time.Date(2026, 12, 27, 9, 0, 0, 0, wib), 3, 0, 0, 333_000},
		{"persen pecahan dibulatkan", time.Date(2026, 12, 27, 9, 0, 0, 0, wib), 3, 3333, 99_990, 233_010},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := bookingWith(Policy{1, tc.free, tc.percent})
			b.StartTime = tc.start.UTC()
			s, err := b.Settle(now.UTC())
			require.NoError(t, err)
			assert.Equal(t, tc.penalty, s.PenaltyAmount)
			assert.Equal(t, tc.refund, s.RefundAmount)
			assert.EqualValues(t, 33_000, s.TaxAmount, "pajak selalu kembali penuh")
			assert.EqualValues(t, 5000, s.AdminFeeAmount, "biaya admin tidak pernah kembali")
			assert.Equal(t, b.TotalPaidAmount, s.PenaltyAmount+s.RefundAmount+s.AdminFeeAmount, "tidak ada uang yang hilang atau muncul")
		})
	}
	assert.EqualValues(t, 333_000, bookingWith(Policy{}).AgreedRefund(), "pembatalan yang disetujui: semua kecuali biaya admin")
}

func TestCheckReschedule(t *testing.T) {
	wib := zone(t, "Asia/Jakarta")
	start := time.Date(2026, 12, 29, 9, 0, 0, 0, wib)
	for _, tc := range []struct {
		deadline int
		now      time.Time
		ok       bool
	}{
		{1, time.Date(2026, 12, 28, 23, 59, 0, 0, wib), true}, {1, time.Date(2026, 12, 29, 0, 0, 0, 0, wib), false},
		{3, time.Date(2026, 12, 26, 23, 0, 0, 0, wib), true}, {3, time.Date(2026, 12, 27, 0, 0, 0, 0, wib), false},
	} {
		b := Booking{StartTime: start, Timezone: "Asia/Jakarta", Policy: Policy{RescheduleDeadlineDays: tc.deadline}}
		assert.Equal(t, tc.ok, b.CheckReschedule(tc.now) == nil, "batas H-%d pada %s", tc.deadline, tc.now)
	}
}

// Reschedule tidak menghapus denda: yang dihitung adalah jadwal yang lebih awal.
func TestDendaDariJadwalPalingAwal(t *testing.T) {
	wib := zone(t, "Asia/Jakarta")
	now := time.Date(2026, 12, 26, 15, 0, 0, 0, wib)
	day := func(n int) time.Time { return time.Date(2026, 12, 26+n, 10, 0, 0, 0, wib) }
	for _, tc := range []struct {
		name            string
		original, start time.Time
		days            int
		penalty         int64
	}{
		{"H+2 dipindah ke H+30", day(2), day(30), 2, 150_000},
		{"jadwal awalnya sudah lewat", day(-5), day(30), -5, 150_000},
		{"H+10 dipindah ke H+30", day(10), day(30), 10, 0},
		{"H+30 dimajukan ke H+2", day(30), day(2), 2, 150_000},
		{"tanpa jadwal awal", time.Time{}, day(30), 30, 0},
	} {
		b := bookingWith(Policy{1, 3, 5000})
		b.OriginalStartAt, b.StartTime = tc.original, tc.start
		s, err := b.Settle(now)
		require.NoError(t, err)
		assert.Equal(t, tc.days, s.DaysBefore, tc.name)
		assert.Equal(t, tc.penalty, s.PenaltyAmount, tc.name)
	}
}

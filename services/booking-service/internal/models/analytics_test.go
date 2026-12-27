package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMonthKeysMelewatiTahun(t *testing.T) {
	assert.Equal(t, []string{"2026-12", "2027-01", "2027-02"}, MonthKeys(time.Date(2027, 2, 28, 0, 0, 0, 0, time.UTC), 3))
	assert.Equal(t, []string{"2026-02", "2026-03"}, MonthKeys(time.Date(2026, 3, 31, 0, 0, 0, 0, time.UTC), 2))
}

func TestOwnerRevenuesTidakMencampurMataUang(t *testing.T) {
	keys := []string{"2026-11", "2026-12"}
	got := OwnerRevenues([]CurrencyMonth{{"AUD", "2026-12", 90}, {"IDR", "2026-11", 100}, {"IDR", "2026-12", 250}}, keys, "IDR")
	assert.Equal(t, []OwnerRevenue{
		{"IDR", 250, []MonthRevenue{{"2026-11", 100}, {"2026-12", 250}}},
		{"AUD", 90, []MonthRevenue{{"2026-11", 0}, {"2026-12", 90}}},
	}, got)
	empty := OwnerRevenues(nil, keys, "JPY")
	assert.Equal(t, "JPY", empty[0].Currency)
	assert.Len(t, empty[0].Months, 2)
}

func TestOpenHours(t *testing.T) {
	now := time.Date(2026, 12, 26, 3, 0, 0, 0, time.UTC)
	r := RoomSchedule{Timezone: "Asia/Jakarta", OperatingHours: []OperatingHours{{1, "09:00", "17:00"}, {6, "12:00", "24:00"}}}
	hours, err := r.OpenHours(now) // Desember 2026: 4 Senin dan 4 Sabtu.
	require.NoError(t, err)
	assert.Equal(t, 4*8.0+4*12, hours)

	r.CreatedAt = time.Date(2026, 12, 20, 20, 0, 0, 0, time.UTC) // Senin 21 Desember di Jakarta
	hours, err = r.OpenHours(now)
	require.NoError(t, err)
	assert.Equal(t, 2*8.0+12, hours)
}

func TestPercent(t *testing.T) {
	assert.Equal(t, Rate(3333), Percent(1, 3))
	assert.Equal(t, Rate(0), Percent(5, 0))
	assert.Equal(t, Rate(10000), Percent(12, 10))
}

func TestWallet(t *testing.T) {
	w := Wallet{Earned: 100, Withdrawn: 130} // Booking selesai yang dibatalkan setelah uangnya ditarik.
	assert.Equal(t, int64(0), w.Available())
	_, err := w.Withdraw(1)
	assert.ErrorIs(t, err, ErrPayoutBalance)
	for status, ok := range map[string]bool{PayoutPending: true, PayoutProcessing: true, PayoutPaid: false, PayoutRejected: false} {
		got, err := Payout{Amount: 30, Status: status}.Decide(w, PayoutRejected, "admin")
		assert.Equal(t, ok, err == nil, status)
		if ok {
			assert.Equal(t, int64(100), got.Withdrawn)
		}
	}
	_, err = Payout{Status: PayoutProcessing}.Decide(w, PayoutPending, "admin")
	assert.ErrorIs(t, err, ErrPayoutFinal)
	for _, status := range []string{PayoutPaid, PayoutRejected} {
		_, err = Payout{Status: PayoutPending, OwnerID: "admin"}.Decide(w, status, "ADMIN")
		assert.ErrorIs(t, err, ErrPayoutOwn)
	}
}

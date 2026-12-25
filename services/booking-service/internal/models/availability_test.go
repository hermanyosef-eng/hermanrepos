package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Senin 2030-01-07, buka 09.00 sampai 17.00 WIB. Mengembalikan jam mulai yang masih kosong.
func openSlots(t *testing.T, buffer, hours int, busy ...[2]string) []string {
	t.Helper()
	wib, err := time.LoadLocation("Asia/Jakarta")
	require.NoError(t, err)
	day := time.Date(2030, 1, 7, 0, 0, 0, 0, wib)
	at := func(s string) time.Time {
		c, err := time.Parse("15:04", s)
		require.NoError(t, err)
		return day.Add(time.Duration(c.Hour())*time.Hour + time.Duration(c.Minute())*time.Minute).UTC() // database memakai UTC
	}
	rules := SpaceRules{Timezone: "Asia/Jakarta", BufferMinutes: buffer, OperatingHours: []OperatingHours{{1, "09:00", "17:00"}}}
	var slots []Slot
	for _, b := range busy {
		slots = append(slots, Slot{at(b[0]), at(b[1])})
	}
	free := []string{}
	for _, s := range rules.Slots(day, hours, slots, day.AddDate(0, 0, -1)) {
		assert.Equal(t, time.Duration(hours)*time.Hour, s.EndTime.Sub(s.StartTime))
		assert.Equal(t, s.Reason == "", s.Available)
		if s.Available {
			free = append(free, s.StartTime.Format("15:04"))
		}
	}
	return free
}

func TestSlotKosong(t *testing.T) {
	booked := [2]string{"12:00", "14:00"}
	for _, tc := range []struct {
		name          string
		buffer, hours int
		busy          [][2]string
		want          []string
	}{
		{"tanpa booking", 0, 1, nil, []string{"09:00", "10:00", "11:00", "12:00", "13:00", "14:00", "15:00", "16:00"}},
		{"durasi 3 jam berhenti sebelum tutup", 0, 3, nil, []string{"09:00", "10:00", "11:00", "12:00", "13:00", "14:00"}},
		{"durasi sepanjang jam buka", 0, 8, nil, []string{"09:00"}},
		{"durasi melebihi jam buka", 0, 9, nil, []string{}},
		{"booking menempel boleh tanpa buffer", 0, 1, [][2]string{booked}, []string{"09:00", "10:00", "11:00", "14:00", "15:00", "16:00"}},
		{"durasi 2 jam tidak menabrak booking", 0, 2, [][2]string{booked}, []string{"09:00", "10:00", "14:00", "15:00"}},
		{"buffer 30 menit di dua sisi", 30, 1, [][2]string{booked}, []string{"09:00", "10:00", "15:00", "16:00"}},
		{"buffer tepat 60 menit", 60, 1, [][2]string{booked}, []string{"09:00", "10:00", "15:00", "16:00"}},
		{"buffer 61 menit", 61, 1, [][2]string{booked}, []string{"09:00", "16:00"}},
		{"celah di antara dua booking tertutup buffer", 30, 1, [][2]string{{"09:00", "11:00"}, {"12:00", "17:00"}}, []string{}},
		{"buffer tidak memotong jam buka dan tutup", 60, 8, nil, []string{"09:00"}},
		{"penuh", 0, 1, [][2]string{{"09:00", "17:00"}}, []string{}},
	} {
		t.Run(tc.name, func(t *testing.T) { assert.Equal(t, tc.want, openSlots(t, tc.buffer, tc.hours, tc.busy...)) })
	}
}

func TestCheckDuration(t *testing.T) {
	rules := SpaceRules{MinDurationHours: 2, DurationStepHours: 2}
	for hours, ok := range map[int]bool{-1: false, 0: false, 1: false, 2: true, 3: false, 4: true, MaxDurationHours: true, MaxDurationHours + 2: false} {
		assert.Equal(t, ok, rules.CheckDuration(hours) == nil, "%d jam", hours)
	}
}

func TestCleanReason(t *testing.T) {
	got, ok := CleanReason("  Jadwal berubah ")
	assert.True(t, ok)
	assert.Equal(t, "Jadwal berubah", got)
	_, ok = CleanReason("   abc   ")
	assert.False(t, ok, "spasi tidak dihitung")
}

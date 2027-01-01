package services

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Hari dihitung menurut tanggal di kota space: pukul 18.00 UTC sudah tanggal berikutnya di Jakarta.
func TestJadwalSimulasi(t *testing.T) {
	jakarta, err := time.LoadLocation("Asia/Jakarta")
	require.NoError(t, err)
	now := time.Date(2030, 1, 30, 18, 0, 0, 0, time.UTC)
	start, end := simBooking{Day: 4, Hour: 13, Hours: 2}.times(now, jakarta)
	assert.True(t, start.Equal(time.Date(2030, 2, 4, 6, 0, 0, 0, time.UTC)))
	assert.Equal(t, 2*time.Hour, end.Sub(start))
	start, _ = simBooking{Day: -5, Hour: 9, Hours: 3}.times(now, jakarta)
	assert.True(t, start.Equal(time.Date(2030, 1, 26, 2, 0, 0, 0, time.UTC)))
}

// Event contoh harus lolos aturan yang sama dengan formulir penyelenggara.
func TestEventSimulasiValid(t *testing.T) {
	raw, err := os.ReadFile("../../../../docs/seed/simulation.json")
	require.NoError(t, err)
	var f simulation
	require.NoError(t, json.Unmarshal(raw, &f))
	require.NotEmpty(t, f.Events)
	for _, in := range f.Events {
		e, err := in.build(time.Now())
		require.NoError(t, err, in.Slug)
		assert.NotEmpty(t, e.Image, in.Slug)
		assert.NotEmpty(t, e.Tickets, in.Slug)
	}
}

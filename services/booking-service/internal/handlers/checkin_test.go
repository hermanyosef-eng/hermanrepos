package handlers

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
	"lockinspace/booking-service/internal/services"
)

// Token di store ini adalah ID booking tanpa tanda hubung. Pembuatan token yang sebenarnya diuji di tests/integration/reviews_test.go.
func tokenOf(id string) string { return strings.ReplaceAll(id, "-", "") }

func (s *store) CheckinToken(_ context.Context, id string) (string, error) {
	if st := s.bookings[id].Status; st != models.StatusConfirmed && st != models.StatusCheckedIn {
		return "", repository.ErrState
	}
	return tokenOf(id), nil
}

func (s *store) ByCheckinToken(_ context.Context, token string) (models.Booking, error) {
	for id, b := range s.bookings {
		if tokenOf(id) == token {
			return b, nil
		}
	}
	return models.Booking{}, repository.ErrNotFound
}

func (s *store) CheckIn(_ context.Context, id, _ string) (models.Booking, bool, error) {
	b := s.bookings[id]
	if b.Status != models.StatusConfirmed {
		return b, false, nil
	}
	now := time.Now()
	b.Status, b.CheckedInAt = models.StatusCheckedIn, &now
	s.bookings[id] = b
	return b, true, nil
}

func checkinClient(t *testing.T, status string) (client, *store) {
	c, s := newClient(t)
	b := confirmed(paidID, inDays(t, 1, 10))
	b.Status = status
	s.bookings = map[string]models.Booking{paidID: b}
	return c, s
}

const verifyPath = "/owner/checkin/verify"

func scanBody(token string) string { return `{"token":"` + token + `"}` }

func TestScanTiketMencatatKedatanganSekali(t *testing.T) {
	c, s := checkinClient(t, models.StatusConfirmed)
	verify := func(token string) services.CheckinResult {
		t.Helper()
		w := c.do("spaceowner:owner", "POST", verifyPath, scanBody(token))
		require.Equal(t, 200, w.Code, w.Body.String())
		assert.NotContains(t, w.Body.String(), "total_price", "pemilik space tidak perlu melihat rincian bayar di sini")
		var e struct{ Data services.CheckinResult }
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &e))
		return e.Data
	}
	first := verify(tokenOf(paidID))
	assert.Equal(t, models.StatusCheckedIn, first.Status)
	assert.Equal(t, "Sari", first.CustomerName)
	assert.Equal(t, 2, first.DurationHours)
	assert.False(t, first.AlreadyCheckedIn)
	require.NotNil(t, first.CheckedInAt)
	assert.Equal(t, models.StatusCheckedIn, s.bookings[paidID].Status)

	// Kode cadangan boleh diketik dengan huruf besar dan spasi.
	again := verify(strings.ToUpper(tokenOf(paidID)[:8] + " " + tokenOf(paidID)[8:]))
	assert.True(t, again.AlreadyCheckedIn)
	assert.True(t, first.CheckedInAt.Equal(*again.CheckedInAt), "scan kedua tidak boleh menimpa jam kedatangan")
}

func TestScanTiketDitolak(t *testing.T) {
	for _, tc := range []struct {
		name, status, who, token string
		want                     int
		code                     string
	}{
		{"space milik owner lain", models.StatusConfirmed, "spaceowner:payee", tokenOf(paidID), 404, "TICKET_NOT_FOUND"},
		{"admin yang bukan pemiliknya", models.StatusConfirmed, "superadmin:admin", tokenOf(paidID), 404, "TICKET_NOT_FOUND"},
		{"token tidak dikenal", models.StatusConfirmed, "spaceowner:owner", tokenOf(otherID), 404, "TICKET_NOT_FOUND"},
		{"customer", models.StatusConfirmed, "customer:customer", tokenOf(paidID), 403, "FORBIDDEN"},
		{"tanpa login", models.StatusConfirmed, "", tokenOf(paidID), 401, "UNAUTHORIZED"},
		{"dibatalkan", models.StatusCancelled, "spaceowner:owner", tokenOf(paidID), 400, "CHECKIN_CANCELLED"},
		{"belum dibayar", models.StatusPending, "spaceowner:owner", tokenOf(paidID), 400, "CHECKIN_UNAVAILABLE"},
		{"sudah selesai", models.StatusCompleted, "spaceowner:owner", tokenOf(paidID), 400, "CHECKIN_UNAVAILABLE"},
		{"token kosong", models.StatusConfirmed, "spaceowner:owner", "", 400, "INVALID_JSON"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, s := checkinClient(t, tc.status)
			w := c.do(tc.who, "POST", verifyPath, scanBody(tc.token))
			assert.Equal(t, tc.want, w.Code, w.Body.String())
			assert.Equal(t, tc.code, code(t, w.Body.Bytes()))
			assert.Equal(t, tc.status, s.bookings[paidID].Status)
			assert.Nil(t, s.bookings[paidID].CheckedInAt)
		})
	}
}

func TestQRCheckinHanyaUntukPenyewa(t *testing.T) {
	const path = "/bookings/" + paidID + "/checkin-qr"
	for _, tc := range []struct {
		status, who string
		want        int
	}{
		{models.StatusConfirmed, "customer:customer", 200},
		{models.StatusConfirmed, "customer:orang-lain", 404},
		{models.StatusConfirmed, "spaceowner:owner", 403},
		{models.StatusPending, "customer:customer", 400},
		{models.StatusCancelled, "customer:customer", 400},
		{models.StatusCompleted, "customer:customer", 400},
	} {
		c, _ := checkinClient(t, tc.status)
		w := c.do(tc.who, "GET", path, "")
		assert.Equal(t, tc.want, w.Code, tc.status+" "+tc.who+" "+w.Body.String())
		assert.Equal(t, tc.want == 200, strings.Contains(w.Body.String(), tokenOf(paidID)))
	}
}

func TestTokenCheckinTidakIkutDiDaftarBooking(t *testing.T) {
	b, err := json.Marshal(models.Booking{})
	require.NoError(t, err)
	assert.NotContains(t, string(b), "checkin_token")
}

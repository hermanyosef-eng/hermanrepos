//go:build integration

package integration

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Sesi event: pembeli wajib memilih, kuota per sesi berlaku lintas jenis tiket, dan kursinya kembali kalau pembayaran gagal.
func TestSesiEvent(t *testing.T) {
	admin, owner := superadmin(t), verifiedOwner(t)
	buyer, other := register(t, "RENTER"), register(t, "RENTER")
	jakarta, err := time.LoadLocation("Asia/Jakarta")
	require.NoError(t, err)
	day := time.Now().In(jakarta).AddDate(0, 0, 10).Format(time.DateOnly)
	status, sent := sendEvent(t, owner.Token, map[string]any{
		"title": "Kelas Bersesi", "description": strings.Repeat("Kelas untuk uji sesi. ", 3), "city": "Jakarta", "venue": "Gedung Serbaguna",
		"start": day + "T08:00", "end": day + "T18:00",
		"tickets":  []map[string]any{{"name": "Reguler", "price": 50_000, "quota": 30}, {"name": "Pelajar", "price": 25_000, "quota": 30}},
		"sessions": []map[string]any{{"day": day, "start": "09:00", "end": "12:00", "capacity": 3}, {"name": "Siang", "day": day, "start": "13:00", "end": "16:00", "capacity": 5}},
	}, "%PDF-1.4 izin")
	require.Equal(t, http.StatusCreated, status)
	type session struct {
		ID, Name, Start string
		Capacity, Sold  int
	}
	e := decode[struct {
		ID, Slug string
		Tickets  []struct{ ID string }
		Sessions []session
	}](t, sent)
	require.Len(t, e.Sessions, 2)
	assert.Equal(t, "Sesi 1", e.Sessions[0].Name)
	call(t, http.StatusOK, http.MethodPost, "/admin/events/"+e.ID+"/approve", admin.Token, map[string]any{})

	sold := func() []int {
		got := get[struct{ Sessions []session }](t, "/events/"+e.Slug, "").Sessions
		return []int{got[0].Sold, got[1].Sold}
	}
	buy := func(want int, token string, ticket, quantity int, sessionID string) envelope {
		body := map[string]any{"quantity": quantity, "payment_method": "qris"}
		if sessionID != "" {
			body["session_id"] = sessionID
		}
		return call(t, want, http.MethodPost, "/admissions/"+e.Tickets[ticket].ID+"/buy", token, body)
	}
	assert.Equal(t, "SESSION_REQUIRED", buy(http.StatusUnprocessableEntity, buyer.Token, 0, 1, "").code())
	first := decode[ticketOrder](t, buy(http.StatusCreated, buyer.Token, 0, 2, e.Sessions[0].ID))
	assert.Equal(t, "SOLD_OUT", buy(http.StatusConflict, other.Token, 1, 2, e.Sessions[0].ID).code(), "sisa satu kursi, lintas jenis tiket")
	failed := decode[ticketOrder](t, buy(http.StatusCreated, other.Token, 1, 1, e.Sessions[0].ID))
	assert.Equal(t, []int{3, 0}, sold())
	pay(t, failed.URL, "failure")
	require.Eventually(t, func() bool { return sold()[0] == 2 }, 10*time.Second, 200*time.Millisecond, "kursi kembali")
	pay(t, first.URL, "success")
	mine := get[[]struct {
		Session string `json:"session_name"`
		Start   string `json:"session_start"`
	}](t, "/admissions/mine", buyer.Token)
	assert.Equal(t, "Sesi 1", mine[0].Session)
	assert.Equal(t, "09:00", mine[0].Start)
	buy(http.StatusCreated, other.Token, 0, 1, e.Sessions[1].ID)
	assert.Equal(t, []int{2, 1}, sold())
}

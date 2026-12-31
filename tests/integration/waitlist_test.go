//go:build integration

package integration

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type waiting struct {
	ID        string     `json:"id"`
	OfferedAt *time.Time `json:"offered_at"`
}

func TestAntreanJadwal(t *testing.T) {
	owner, first, waiter := register(t, "PROVIDER"), register(t, "RENTER"), register(t, "RENTER")
	s := newSpace(t, owner, 0, map[string]any{"cancel_free_days_before": 1})
	b := decode[created](t, call(t, http.StatusCreated, http.MethodPost, "/bookings", first.Token, bookingBody(s, 9, 11)))
	pay(t, b.PaymentURL, "success")

	slot := bookingBody(s, 9, 11)
	body := map[string]any{"space_id": slot["space_id"], "room_id": slot["room_id"], "start_time": slot["start_time"], "hours": 2}
	call(t, 422, http.MethodPost, "/bookings/waitlist", first.Token, body) // jam booking sendiri
	call(t, http.StatusCreated, http.MethodPost, "/bookings/waitlist", waiter.Token, body)
	free := map[string]any{"space_id": slot["space_id"], "room_id": slot["room_id"], "start_time": bookingBody(s, 14, 16)["start_time"], "hours": 2}
	call(t, 422, http.MethodPost, "/bookings/waitlist", waiter.Token, free)

	list := get[[]waiting](t, "/bookings/waitlist", waiter.Token)
	require.Len(t, list, 1)
	assert.Nil(t, list[0].OfferedAt, "masih terisi")
	call(t, http.StatusNotFound, http.MethodDelete, "/bookings/waitlist/"+list[0].ID, first.Token, nil)

	call(t, http.StatusOK, http.MethodPost, "/bookings/"+b.Booking.ID+"/cancel", first.Token, map[string]any{"reason": "batal"})
	// Pemeriksaan antrean berjalan tiap menit.
	require.Eventually(t, func() bool {
		now := get[[]waiting](t, "/bookings/waitlist", waiter.Token)
		return len(now) == 1 && now[0].OfferedAt != nil
	}, 90*time.Second, 3*time.Second)
	mailbox.wait(t, waiter.User.Email, "sekarang bisa dibooking")
}

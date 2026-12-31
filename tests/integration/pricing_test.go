//go:build integration

package integration

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHargaDinamis(t *testing.T) {
	owner, other, customer := register(t, "PROVIDER"), register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, owner, 0, map[string]any{})
	rooms := get[[]struct{ ID string }](t, "/provider/spaces/"+s.ID+"/rooms", owner.Token)
	require.NotEmpty(t, rooms)
	// Semua hari, jam 13 ke atas, naik 50%.
	pricing := map[string]any{"price_rules": []map[string]any{{"days": []int{0, 1, 2, 3, 4, 5, 6}, "from": 13, "to": 24, "percent": 50}}, "last_minute_percent": 0}
	path := "/provider/rooms/" + rooms[0].ID + "/pricing"
	call(t, http.StatusNotFound, http.MethodPut, path, other.Token, pricing)
	call(t, http.StatusOK, http.MethodPut, path, owner.Token, pricing)

	type made struct {
		Booking struct {
			ID       string `json:"id"`
			Subtotal int64  `json:"subtotal_amount"`
			Total    int64  `json:"total_paid_amount"`
		} `json:"booking"`
		PaymentURL string `json:"payment_url"`
	}
	b := decode[made](t, call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, bookingBody(s, 9, 11)))
	pay(t, b.PaymentURL, "success")
	before := mine(t, customer, b.Booking.ID)

	// Pindah ke jam ramai: jadwal baru pindah sesudah selisihnya lunas.
	moved := decode[struct {
		Start  string `json:"start_time"`
		Charge *struct {
			Rent int64  `json:"rent_amount"`
			URL  string `json:"payment_url"`
		} `json:"charge"`
	}](t, call(t, http.StatusOK, http.MethodPost, "/bookings/"+b.Booking.ID+"/reschedule", customer.Token, map[string]any{"start_time": bookingBody(s, 14, 16)["start_time"]}))
	require.NotNil(t, moved.Charge)
	assert.Equal(t, b.Booking.Subtotal/2, moved.Charge.Rent)
	assert.Equal(t, before.Start, mine(t, customer, b.Booking.ID).Start, "belum pindah")
	pay(t, moved.Charge.URL, "success")
	after := mine(t, customer, b.Booking.ID)
	assert.NotEqual(t, before.Start, after.Start)
	assert.Greater(t, after.Total, before.Total)
}

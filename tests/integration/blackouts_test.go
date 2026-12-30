//go:build integration

package integration

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBlokirJadwal(t *testing.T) {
	owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, owner, 0)
	const local = "2006-01-02T15:04"
	block := func(from, to int) map[string]string {
		return map[string]string{"space_id": s.ID, "from": at(from).Format(local), "to": at(to).Format(local), "reason": "servis AC"}
	}

	call(t, http.StatusNotFound, http.MethodPost, "/owner/blackouts", register(t, "PROVIDER").Token, block(10, 12))
	id := decode[struct {
		ID string `json:"id"`
	}](t, call(t, http.StatusCreated, http.MethodPost, "/owner/blackouts", owner.Token, block(10, 12))).ID

	status, code, _, _, err := book(customer.Token, "", bookingBody(s, 11, 13))
	require.NoError(t, err)
	assert.Equal(t, http.StatusConflict, status)
	assert.Equal(t, "SLOT_TAKEN", code)

	// Booking yang sudah ada tidak bisa ditimpa.
	confirmedBooking(t, customer, s, 14, 16)
	call(t, http.StatusConflict, http.MethodPost, "/owner/blackouts", owner.Token, block(15, 17))

	call(t, http.StatusNotFound, http.MethodDelete, "/owner/blackouts/"+id, register(t, "PROVIDER").Token, nil)
	call(t, http.StatusOK, http.MethodDelete, "/owner/blackouts/"+id, owner.Token, nil)
	confirmedBooking(t, customer, s, 10, 12)
}

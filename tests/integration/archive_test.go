//go:build integration

package integration

import (
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestArsipHanyaUntukAdmin(t *testing.T) {
	owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, owner, 0)
	call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, bookingBody(s, 10, 11))

	// Job arsip jalan berkala, jadi di sini ditandai langsung seperti yang dilakukannya.
	conn, err := pgx.Connect(t.Context(), schemaDSN("booking"))
	require.NoError(t, err)
	defer conn.Close(t.Context())
	_, err = conn.Exec(t.Context(), `UPDATE bookings SET archived_at = now() WHERE renter_id = $1`, customer.User.ID)
	require.NoError(t, err)

	assert.Empty(t, get[[]changeable](t, "/bookings/me", customer.Token), "hilang dari daftar customer")
	admin := superadmin(t).Token
	assert.NotEmpty(t, get[[]changeable](t, "/admin/archive?kind=bookings", admin), "tetap bisa diambil admin")
	get[[]changeable](t, "/admin/archive?kind=payouts&page=1", admin)
	call(t, http.StatusNotFound, http.MethodGet, "/admin/archive", customer.Token, nil)
}

//go:build integration

package integration

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// total membaca X-Total-Count satu halaman.
func total(t *testing.T, path, token string) string {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, gatewayURL+"/api/v1"+path, nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode, path)
	return res.Header.Get("X-Total-Count")
}

func TestDaftarPerHalaman(t *testing.T) {
	owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, owner, 0)
	call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, bookingBody(s, 10, 11))

	n := total(t, "/bookings/me?page=1", customer.Token)
	assert.Equal(t, "1", n)
	assert.Empty(t, get[[]changeable](t, "/bookings/me?page=2", customer.Token))
	n = total(t, "/provider/spaces?page=1", owner.Token)
	assert.Equal(t, "1", n)
	n = total(t, "/owner/finance?page=1", owner.Token)
	assert.Equal(t, "0", n, "belum dibayar, jadi belum ada transaksi")
	n = total(t, "/owner/payouts?page=1", owner.Token)
	assert.Equal(t, "0", n)
	call(t, http.StatusBadRequest, http.MethodGet, "/bookings/me?page=0", customer.Token, nil)
}

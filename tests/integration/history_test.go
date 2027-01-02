//go:build integration

package integration

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type historyRow struct {
	Entity  string                     `json:"entity"`
	Action  string                     `json:"action"`
	ActorID string                     `json:"actor_id"`
	Changes map[string]json.RawMessage `json:"changes"`
}

func history(t *testing.T, source, token string) []historyRow {
	return get[[]historyRow](t, "/history/"+source, token)
}

// find mencari baris terbaru untuk satu tabel yang memuat kolom itu.
func find(rows []historyRow, entity, column string) (historyRow, bool) {
	for _, r := range rows {
		if _, ok := r.Changes[column]; ok && r.Entity == entity {
			return r, true
		}
	}
	return historyRow{}, false
}

func TestRiwayatPerubahan(t *testing.T) {
	owner, customer, other := register(t, "PROVIDER"), register(t, "RENTER"), register(t, "RENTER")
	s := newSpace(t, owner, 0)
	call(t, http.StatusOK, http.MethodPatch, "/users/me", customer.Token, map[string]string{"name": "Nama Sesudah"})

	row, ok := find(history(t, "account", customer.Token), "users", "full_name")
	require.True(t, ok)
	assert.Equal(t, customer.User.ID, row.ActorID)
	assert.Equal(t, "null", string(row.Changes["full_name"]), "nilai data pribadi tidak disimpan")

	// Rahasia hanya dicatat bahwa ia berubah.
	row, ok = find(history(t, "account", customer.Token), "users", "password_hash")
	require.True(t, ok)
	assert.Equal(t, "null", string(row.Changes["password_hash"]))

	_, ok = find(history(t, "space", owner.Token), "spaces", "title")
	assert.True(t, ok, "pembuatan space tercatat untuk pemiliknya")
	assert.Empty(t, history(t, "space", other.Token), "user lain tidak melihatnya")

	call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, bookingBody(s, 10, 11))
	_, ok = find(history(t, "booking", customer.Token), "bookings", "status")
	assert.True(t, ok)
	_, ok = find(history(t, "booking", owner.Token), "bookings", "status")
	assert.True(t, ok, "spaceowner melihat booking di space-nya")
	assert.Empty(t, history(t, "booking", other.Token))

	admin := superadmin(t).Token
	_, ok = find(history(t, "account", admin), "users", "role")
	assert.True(t, ok, "admin melihat semua")
	call(t, http.StatusUnauthorized, http.MethodGet, "/history/account", "", nil)
}

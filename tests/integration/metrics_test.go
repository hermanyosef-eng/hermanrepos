//go:build integration

package integration

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMetrikSistem(t *testing.T) {
	admin, user := superadmin(t), register(t, "customer")
	const path = "/admin/metrics"
	for _, token := range []string{"", user.Token, register(t, "spaceowner").Token} {
		call(t, http.StatusNotFound, http.MethodGet, path, token, nil)
		call(t, http.StatusNotFound, http.MethodGet, path+"/prometheus", token, nil)
	}
	call(t, http.StatusMethodNotAllowed, http.MethodDelete, path, admin.Token, nil)

	for _, id := range []string{"00000000-0000-4000-8000-00000000aaaa", "00000000-0000-4000-8000-00000000bbbb"} {
		call(t, http.StatusNotFound, http.MethodGet, "/bookings/"+id, user.Token, nil)
	}
	got := get[struct {
		HTTP struct {
			Total uint64 `json:"total_requests"`
		} `json:"http_summary"`
		DB       struct{ Status string } `json:"db_health"`
		Services []struct {
			Name, Status string
			DB           *struct{ Open int }
		}
		Failing []struct {
			Path         string
			ClientErrors int `json:"client_errors"`
		} `json:"failing_endpoints"`
	}](t, path, admin.Token)
	assert.Positive(t, got.HTTP.Total)
	assert.Equal(t, "OK", got.DB.Status)
	require.Len(t, got.Services, 5)
	for _, s := range got.Services {
		assert.Equal(t, "OK", s.Status, s.Name)
		if s.Name != "api-gateway" {
			require.NotNil(t, s.DB, s.Name)
			assert.Positive(t, s.DB.Open, s.Name)
		}
	}
	for _, e := range got.Failing {
		assert.NotContains(t, e.Path, "00000000-0000", "yang dicatat pola rutenya, bukan ID")
	}
}

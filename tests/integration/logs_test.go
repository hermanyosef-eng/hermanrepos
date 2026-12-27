//go:build integration

package integration

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type logEntry struct {
	Level, Msg, Service, Path, Method, Error string
	RequestID                                string `json:"request_id"`
	UserID                                   string `json:"user_id"`
	Status                                   int
}

func TestLogSistem(t *testing.T) {
	admin, user := superadmin(t), register(t, "customer")
	const path = "/admin/logs"
	for _, token := range []string{"", user.Token, register(t, "spaceowner").Token} {
		call(t, http.StatusNotFound, http.MethodGet, path, token, nil)
		call(t, http.StatusNotFound, http.MethodDelete, path, token, nil)
	}
	for _, method := range []string{http.MethodDelete, http.MethodPut, http.MethodPatch, http.MethodPost} {
		call(t, http.StatusMethodNotAllowed, method, path, admin.Token, nil)
	}

	find := func(q url.Values) []logEntry { return get[[]logEntry](t, path+"?"+q.Encode(), admin.Token) }
	// Ditolak service: satu baris, dari service itu, dengan user-nya.
	missing := "/bookings/00000000-0000-4000-8000-00000000dead"
	call(t, http.StatusNotFound, http.MethodGet, missing, user.Token, nil)
	got := find(url.Values{"level": {"WARN"}, "q": {missing}})
	require.Len(t, got, 1, "gateway dan service tidak boleh mencatat request yang sama dua kali")
	e := got[0]
	assert.Equal(t, "booking-service", e.Service)
	assert.Equal(t, http.StatusNotFound, e.Status)
	assert.Equal(t, user.User.ID, e.UserID)
	assert.NotEmpty(t, e.Error)
	assert.Len(t, find(url.Values{"level": {"ALL"}, "q": {e.RequestID}}), 1)
	assert.Empty(t, find(url.Values{"level": {"ERROR"}, "q": {missing}}))
	assert.Len(t, find(url.Values{"service": {"booking-service"}, "level": {"WARN"}, "q": {missing}}), 1)
	assert.Empty(t, find(url.Values{"service": {"space-service"}, "level": {"WARN"}, "q": {missing}}))
	for _, service := range []string{"api-gateway", "auth-service", "space-service", "booking-service"} {
		own := find(url.Values{"service": {service}, "level": {"ALL"}})
		require.NotEmpty(t, own, service)
		for _, e := range own {
			assert.Equal(t, service, e.Service)
		}
	}

	// Ditolak gateway sendiri, dan query-nya tidak ikut tercatat.
	call(t, http.StatusUnauthorized, http.MethodGet, "/bookings/me?token=rahasia-sekali", "", nil)
	got = find(url.Values{"level": {"WARN"}, "q": {"/bookings/me"}})
	require.NotEmpty(t, got)
	assert.Equal(t, "api-gateway", got[0].Service)
	assert.Empty(t, find(url.Values{"level": {"ALL"}, "q": {"rahasia-sekali"}}))
}

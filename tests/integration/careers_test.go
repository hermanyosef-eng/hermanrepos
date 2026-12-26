//go:build integration

package integration

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type career struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Status    string     `json:"status"`
	ExpiresAt *time.Time `json:"expires_at"`
	CreatedBy *string    `json:"created_by"`
}

func TestLowonganKerja(t *testing.T) {
	admin := superadmin(t)
	const path = "/admin/careers"
	for _, token := range []string{"", register(t, "customer").Token, register(t, "spaceowner").Token} {
		call(t, http.StatusNotFound, http.MethodGet, path, token, nil)
		call(t, http.StatusNotFound, http.MethodPost, path, token, map[string]string{})
	}
	add := func(title string, fields map[string]any) career {
		t.Helper()
		body := map[string]any{"title": title, "requirements": "Golang 100%_paham\nSQL"}
		for k, v := range fields {
			body[k] = v
		}
		return decode[career](t, call(t, http.StatusCreated, http.MethodPost, path, admin.Token, body))
	}
	find := func(q, department string) []string {
		t.Helper()
		out := []string{}
		for _, j := range get[[]career](t, "/careers?"+url.Values{"q": {q}, "department": {department}}.Encode(), "") {
			assert.Nil(t, j.CreatedBy)
			out = append(out, j.Title)
		}
		return out
	}
	in := func(d time.Duration) string { return time.Now().Add(d).UTC().Format(time.RFC3339) }

	require.Empty(t, find("", ""))
	open := add("Tanpa batas", map[string]any{"location": "Remote"})
	assert.Equal(t, admin.User.ID, *open.CreatedBy)
	add("Minggu depan", map[string]any{"expires_at": in(7 * 24 * time.Hour), "department": "Engineering"})
	add("Besok", map[string]any{"expires_at": in(24 * time.Hour), "department": "Marketing", "requirements": "Menulis"})
	old := add("Lama", map[string]any{"expires_at": in(-time.Minute)})
	add("Mati", map[string]any{"is_active": false})

	assert.Equal(t, []string{"Besok", "Minggu depan", "Tanpa batas"}, find("", ""), "yang paling dekat batasnya lebih dulu")
	assert.Equal(t, []string{"Besok"}, find("MENULIS", ""))
	assert.Equal(t, []string{"Tanpa batas"}, find("golang remote", ""), "requirements dan lokasi")
	assert.Equal(t, []string{"Minggu depan", "Tanpa batas"}, find("0%_p", ""), "% dan _ bukan wildcard")
	assert.Empty(t, find("' OR 1=1 --", ""))
	assert.Equal(t, []string{"Minggu depan"}, find("", "engineering"))

	assert.Len(t, get[[]career](t, path, admin.Token), 5)
	expired := get[[]career](t, path+"?status=expired", admin.Token)
	require.Len(t, expired, 1)
	assert.Equal(t, old.ID, expired[0].ID)

	got := decode[career](t, call(t, http.StatusOK, http.MethodPatch, path+"/"+old.ID, admin.Token, map[string]string{"expires_at": in(time.Hour)}))
	assert.Equal(t, "active", got.Status)
	assert.Equal(t, "Lama", find("", "")[0], "tayang lagi")
	call(t, http.StatusOK, http.MethodDelete, path+"/"+old.ID, admin.Token, nil)
	assert.NotContains(t, find("", ""), "Lama")
}

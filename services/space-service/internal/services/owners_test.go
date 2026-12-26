package services

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOwners(t *testing.T) {
	status, body := http.StatusOK, ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/internal/users?ids=u1", r.URL.String())
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	defer srv.Close()
	owners := NewOwners(srv.URL, "")

	body = `{"data":[{"id":"u1","name":"Raka Wijaya","public_name":"Raka W.","host_name":"Studio Raka","public_avatar_url":"http://api/media/avatarx.jpg"}]}`
	got := owners.Get(t.Context(), "u1", "")
	require.NotNil(t, got)
	assert.Equal(t, "Studio Raka", got.Name)
	assert.Equal(t, "http://api/media/avatarx.jpg", *got.AvatarURL)
	assert.Equal(t, "Rooftop Kemang", owners.Get(t.Context(), "u1", "Rooftop Kemang").Name, "nama khusus space didahulukan")
	assert.Equal(t, map[string]string{"u1": "Raka W."}, owners.PublicNames(t.Context(), []string{"u1"}))
	assert.Equal(t, map[string]string{"u1": "Raka Wijaya"}, owners.Names(t.Context(), []string{"u1"}))

	body = `{"data":[]}`
	assert.Nil(t, owners.Get(t.Context(), "u1", ""))
	status = http.StatusInternalServerError
	assert.Nil(t, owners.Get(t.Context(), "u1", ""))
}

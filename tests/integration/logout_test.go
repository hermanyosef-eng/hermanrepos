//go:build integration

package integration

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLogoutMencabutToken(t *testing.T) {
	u := register(t, "customer")
	call(t, http.StatusOK, http.MethodGet, "/users/me", u.Token, nil)
	call(t, http.StatusUnauthorized, http.MethodPost, "/auth/logout", "", nil)
	call(t, http.StatusOK, http.MethodPost, "/auth/logout", u.Token, map[string]string{"refresh_token": u.Refresh})
	assert.Equal(t, "INVALID_TOKEN", call(t, http.StatusUnauthorized, http.MethodGet, "/users/me", u.Token, nil).code())
	call(t, http.StatusUnauthorized, http.MethodPost, "/auth/refresh", "", map[string]string{"refresh_token": u.Refresh})
}

func TestGantiMediaSpace(t *testing.T) {
	owner, other := register(t, "PROVIDER"), register(t, "PROVIDER")
	s := newSpace(t, owner, 0)
	media := []map[string]string{{"media_type": "VIDEO", "url": "/seed/baru.mp4"}}
	for i := range 5 {
		media = append(media, map[string]string{"media_type": "IMAGE", "url": fmt.Sprintf("/seed/baru-%d.jpg", i)})
	}
	path := "/provider/spaces/" + s.ID + "/media"
	call(t, http.StatusNotFound, http.MethodPut, path, other.Token, map[string]any{"media": media})
	call(t, http.StatusUnprocessableEntity, http.MethodPut, path, owner.Token, map[string]any{"media": media[:5]})
	call(t, http.StatusOK, http.MethodPut, path, owner.Token, map[string]any{"media": media})

	type detail struct {
		Media []struct{ URL string } `json:"media"`
	}
	d := get[detail](t, "/spaces/"+s.Slug, "")
	assert.Len(t, d.Media, 6)
	assert.Equal(t, "/seed/baru.mp4", d.Media[0].URL)

	call(t, http.StatusForbidden, http.MethodPut, "/admin/spaces/"+s.ID+"/media", owner.Token, map[string]any{"media": media})
	call(t, http.StatusOK, http.MethodPut, "/admin/spaces/"+s.ID+"/media", superadmin(t).Token, map[string]any{"media": media})
}

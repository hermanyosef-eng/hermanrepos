//go:build integration

package integration

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type category struct {
	ID            string `json:"id"`
	Slug          string `json:"slug"`
	Name          string `json:"name"`
	Icon          string `json:"icon"`
	IsHighlighted bool   `json:"is_highlighted"`
	DisplayOrder  int    `json:"display_order"`
}

func TestKategoriSpace(t *testing.T) {
	admin, owner := superadmin(t), register(t, "spaceowner")
	const path = "/admin/categories"
	for _, token := range []string{"", owner.Token, register(t, "customer").Token} {
		call(t, http.StatusNotFound, http.MethodGet, path, token, nil)
		call(t, http.StatusNotFound, http.MethodPost, path, token, map[string]string{"name": "Diretas", "slug": "diretas"})
	}
	list := func(url, token string) (out []string) {
		for _, k := range get[[]category](t, url, token) {
			out = append(out, k.Slug)
		}
		return out
	}
	builtin := []string{"music-studio", "photo-studio", "podcast", "meeting-room", "stage-performance", "dance-studio", "workshop-space", "rooftop"}
	assert.Equal(t, append(builtin[:8:8], "other"), list("/categories", ""))
	assert.Equal(t, builtin, list("/categories?highlighted=true", ""))

	k := decode[category](t, call(t, http.StatusCreated, http.MethodPost, path, admin.Token, map[string]any{"name": "Dapur Studio", "slug": "dapur-studio", "icon": "chef-hat"}))
	assert.Equal(t, 9, k.DisplayOrder)
	assert.Equal(t, []string{"dapur-studio", "other"}, list("/categories", "")[8:], "Lainnya tetap terakhir")
	assert.Equal(t, "CATEGORY_SLUG_TAKEN", call(t, http.StatusConflict, http.MethodPost, path, admin.Token, map[string]string{"name": "Dapur", "slug": "dapur-studio"}).code())

	s := newSpace(t, owner, 0, map[string]any{"category_id": k.ID})
	room := roomBody("Dapur B", 50_000)
	room["category"] = k.Slug
	call(t, http.StatusCreated, http.MethodPost, "/spaces/"+s.ID+"/rooms", owner.Token, room)
	rooms := get[[]struct {
		CategoryName string `json:"category_name"`
		CategoryIcon string `json:"category_icon"`
	}](t, "/spaces/"+s.ID+"/rooms", "")
	require.Len(t, rooms, 2)
	assert.Equal(t, "Dapur Studio", rooms[1].CategoryName)
	assert.Equal(t, "chef-hat", rooms[1].CategoryIcon)

	assert.Equal(t, "CATEGORY_IN_USE", call(t, http.StatusConflict, http.MethodDelete, path+"/"+k.ID, admin.Token, nil).code())
	call(t, http.StatusOK, http.MethodPatch, path+"/"+k.ID, admin.Token, map[string]any{"is_active": false})
	assert.NotContains(t, list("/categories", ""), k.Slug)
	assert.Contains(t, list(path, admin.Token), k.Slug)
	assert.Equal(t, "CATEGORY_UNAVAILABLE", call(t, http.StatusUnprocessableEntity, http.MethodPost, "/spaces/"+s.ID+"/rooms", owner.Token, room).code())
	call(t, http.StatusOK, http.MethodPatch, "/spaces/"+s.ID, owner.Token, map[string]string{"title": "Dapur Lama"})

	unused := decode[category](t, call(t, http.StatusCreated, http.MethodPost, path, admin.Token, map[string]any{"name": "Sementara", "slug": "sementara", "is_highlighted": true, "display_order": 0}))
	assert.Equal(t, "sementara", list("/categories?highlighted=true", "")[0])
	call(t, http.StatusOK, http.MethodDelete, path+"/"+unused.ID, admin.Token, nil)
	for _, k := range get[[]category](t, path, admin.Token) {
		if k.Slug == "other" {
			assert.Equal(t, "CATEGORY_REQUIRED", call(t, http.StatusConflict, http.MethodDelete, path+"/"+k.ID, admin.Token, nil).code())
		}
	}
}

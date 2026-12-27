//go:build integration

package integration

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPemilikEditSpace(t *testing.T) {
	owner, other := register(t, "PROVIDER"), register(t, "PROVIDER")
	s := newSpace(t, owner, 0)
	path := "/provider/spaces/" + s.ID

	type mySpace struct {
		ID         string  `json:"id"`
		Title      string  `json:"title"`
		Slug       string  `json:"slug"`
		Price      int64   `json:"price_per_hour"`
		IsActive   bool    `json:"is_active"`
		ApprovedAt *string `json:"approved_at"`
		Media      []any   `json:"media"`
		Hours      []any   `json:"operating_hours"`
	}
	mine := func() mySpace { return get[[]mySpace](t, "/provider/spaces", owner.Token)[0] }

	media := []map[string]string{{"media_type": "VIDEO", "url": "/seed/edit.mp4"}}
	for i := range 6 {
		media = append(media, map[string]string{"media_type": "IMAGE", "url": fmt.Sprintf("/seed/edit-%d.jpg", i)})
	}
	body := map[string]any{
		"category_id": get[[]struct{ ID string }](t, "/categories", "")[1].ID, "title": "Nama Baru", "description": "Diubah",
		"area_sqm": 25, "max_capacity": 9, "price_per_hour": 99000, "min_duration_hours": 2, "duration_step_hours": 1,
		"location_city": "Bandung", "address": "Jl. Uji 2", "media": media,
		"operating_hours": []map[string]any{{"day_of_week": 1, "open_time": "10:00", "close_time": "18:00"}},
	}
	call(t, http.StatusUnauthorized, http.MethodPut, path, "", body)
	call(t, http.StatusForbidden, http.MethodPut, path, register(t, "customer").Token, body)
	call(t, http.StatusNotFound, http.MethodPut, path, other.Token, body)
	assert.Equal(t, "Ruang Uji", mine().Title)

	call(t, http.StatusOK, http.MethodPut, path, owner.Token, body)
	got := mine()
	assert.Equal(t, "Nama Baru", got.Title)
	assert.Equal(t, s.Slug, got.Slug, "tautan lama harus tetap bisa dibuka")
	assert.EqualValues(t, 99000, got.Price)
	assert.True(t, got.IsActive)
	assert.Len(t, got.Media, 7)
	assert.Len(t, got.Hours, 1)

	body["media"] = media[:3]
	call(t, http.StatusUnprocessableEntity, http.MethodPut, path, owner.Token, body)
	assert.Len(t, mine().Media, 7)
	body["media"] = media

	// Diturunkan admin: approved_at tetap terisi, dan mengedit tidak menayangkannya lagi.
	call(t, http.StatusOK, http.MethodPatch, "/admin/spaces/"+s.ID, superadmin(t).Token, map[string]any{"is_active": false, "reason": "Uji diturunkan"})
	call(t, http.StatusOK, http.MethodPut, path, owner.Token, body)
	got = mine()
	assert.False(t, got.IsActive)
	assert.NotNil(t, got.ApprovedAt)

	delete(body, "is_active")
	call(t, http.StatusCreated, http.MethodPost, "/spaces", owner.Token, body)
	assert.Nil(t, mine().ApprovedAt, "space baru belum pernah disetujui")
}

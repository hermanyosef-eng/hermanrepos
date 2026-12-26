package handlers

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/repository"
)

// memCategories meniru repository.Repo di memori.
type memCategories struct {
	list []models.Category
	used string // ID kategori yang masih dirujuk
}

func (m *memCategories) Categories(_ context.Context, f models.CategoryFilter) ([]models.Category, error) {
	out := []models.Category{}
	for _, k := range m.list {
		if (k.IsActive || !f.Active) && (k.IsHighlighted || !f.Highlighted) {
			out = append(out, k)
		}
	}
	last := func(k models.Category) int {
		if k.Slug == models.OtherCategory {
			return 1
		}
		return 0
	}
	slices.SortFunc(out, func(a, b models.Category) int {
		return cmp.Or(last(a)-last(b), a.DisplayOrder-b.DisplayOrder, cmp.Compare(a.Name, b.Name))
	})
	return out, nil
}

func (m *memCategories) at(id string) int {
	return slices.IndexFunc(m.list, func(k models.Category) bool { return k.ID == id })
}

func (m *memCategories) Category(_ context.Context, id string) (models.Category, error) {
	if i := m.at(id); i >= 0 {
		return m.list[i], nil
	}
	return models.Category{}, repository.ErrNotFound
}

func (m *memCategories) CreateCategory(_ context.Context, k models.Category, order *int) (models.Category, error) {
	if slices.ContainsFunc(m.list, func(x models.Category) bool { return x.Slug == k.Slug }) {
		return k, repository.ErrDuplicate
	}
	k.ID = fmt.Sprintf("33333333-0000-4000-8000-%012d", len(m.list)+1)
	if order == nil {
		k.DisplayOrder = len(m.list)
	}
	m.list = append(m.list, k)
	return k, nil
}

func (m *memCategories) UpdateCategory(_ context.Context, id string, change func(*models.Category) error) (models.Category, error) {
	i := m.at(id)
	if i < 0 {
		return models.Category{}, repository.ErrNotFound
	}
	k := m.list[i]
	if err := change(&k); err != nil {
		return k, err
	}
	m.list[i] = k
	return k, nil
}

func (m *memCategories) DeleteCategory(_ context.Context, id string) error {
	if id == m.used {
		return repository.ErrReference
	}
	m.list = slices.Delete(m.list, m.at(id), m.at(id)+1)
	return nil
}

const (
	musicID = "33333333-0000-4000-8000-000000000001"
	otherID = "33333333-0000-4000-8000-000000000002"
)

func newCategoryApp(t *testing.T) (*bannerApp, *memCategories, *memSpaces) {
	a, spaces := newSpaceApp(t, countries{"u-spaceowner": "ID"})
	store := &memCategories{list: []models.Category{
		{ID: musicID, Slug: "music-studio", Name: "Studio Musik", Icon: "music", IsActive: true, IsHighlighted: true, DisplayOrder: 1},
		// Urutannya lebih kecil dari yang lain, tetapi tetap harus tampil paling akhir.
		{ID: otherID, Slug: models.OtherCategory, Name: "Lainnya", IsActive: true},
	}}
	spaces.categories = store
	CategoryRoutes(a.r, store, pageSecret)
	return a, store, spaces
}

func slugs(t *testing.T, w *httptest.ResponseRecorder) (out []string) {
	t.Helper()
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var body struct{ Data []models.Category }
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	for _, k := range body.Data {
		out = append(out, k.Slug)
	}
	return out
}

func TestKategoriAdminTersembunyi(t *testing.T) {
	a, store, _ := newCategoryApp(t)
	for _, role := range []string{"", "customer", "spaceowner"} {
		for _, r := range [][2]string{{http.MethodGet, ""}, {http.MethodPost, ""}, {http.MethodPatch, "/" + musicID}, {http.MethodDelete, "/" + musicID}} {
			assert.Equal(t, http.StatusNotFound, a.call(r[0], "/admin/categories"+r[1], role, `{"name":"Diretas"}`).Code, "%s %s", role, r[0])
		}
	}
	assert.Len(t, store.list, 2)
	assert.Equal(t, "Studio Musik", store.list[0].Name)
}

func TestKategoriBaruLangsungDipakai(t *testing.T) {
	a, store, spaces := newCategoryApp(t)
	w := a.call(http.MethodPost, "/admin/categories", "co_admin", `{"name":" Dapur Studio ","slug":"dapur-studio","icon":"chef-hat"}`)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	kitchen := id(t, w)

	public := func(query string) []string { return slugs(t, a.call(http.MethodGet, "/categories"+query, "", "")) }
	assert.Equal(t, []string{"music-studio", "dapur-studio", "other"}, public(""), "Lainnya selalu terakhir")
	assert.Equal(t, []string{"music-studio"}, public("?highlighted=true"))
	assert.Equal(t, "Dapur Studio", store.list[2].Name)

	body := spaceBody(t, "ID", map[string]any{"category_id": kitchen, "rooms": []any{
		map[string]any{"name": "Room A", "category": "dapur-studio", "capacity": 4, "price_per_hour": 90}}})
	require.Equal(t, http.StatusCreated, a.call(http.MethodPost, "/spaces", "spaceowner", body).Code)
	space := "/spaces/" + spaces.spaces[0].ID
	const room = `{"name":"Room B","category":"dapur-studio","capacity":4,"price_per_hour":90}`
	roomID := id(t, a.call(http.MethodPost, space+"/rooms", "spaceowner", room))

	// Setelah dinonaktifkan: hilang dari publik dan tidak bisa dipilih lagi, tetapi yang sudah memakainya tetap bisa diedit.
	require.Equal(t, http.StatusOK, a.call(http.MethodPatch, "/admin/categories/"+kitchen, "superadmin", `{"is_active":false}`).Code)
	assert.Equal(t, []string{"music-studio", "other"}, public(""))
	assert.Equal(t, []string{"music-studio", "dapur-studio", "other"}, slugs(t, a.call(http.MethodGet, "/admin/categories", "superadmin", "")))
	for path, body := range map[string]string{"/spaces": body, space + "/rooms": room,
		"/provider/spaces": spaceBody(t, "ID", nil)} { // kategori bawaan spaceBody tidak ada di daftar
		w := a.call(http.MethodPost, path, "spaceowner", body)
		assert.Equal(t, http.StatusUnprocessableEntity, w.Code, path)
		assert.Contains(t, w.Body.String(), "CATEGORY_UNAVAILABLE", path)
	}
	assert.Equal(t, http.StatusOK, a.call(http.MethodPatch, space, "spaceowner", `{"title":"Nama Lain"}`).Code)
	assert.Equal(t, http.StatusOK, a.call(http.MethodPatch, "/rooms/"+roomID, "spaceowner", `{"price_per_hour":80}`).Code)
	assert.Equal(t, http.StatusUnprocessableEntity, a.call(http.MethodPatch, space, "spaceowner", `{"category_id":"44444444-0000-4000-8000-000000000001"}`).Code)
	assert.Equal(t, http.StatusUnprocessableEntity, a.call(http.MethodPatch, "/rooms/"+roomID, "spaceowner", `{"category":"tidak-ada"}`).Code)
	assert.Equal(t, http.StatusOK, a.call(http.MethodPatch, "/rooms/"+roomID, "spaceowner", `{"category":"other"}`).Code)
}

func TestValidasiKategori(t *testing.T) {
	a, store, _ := newCategoryApp(t)
	for _, bad := range []string{`{}`, `{"name":"Dapur","slug":"Dapur"}`, `{"name":"Dapur","slug":"dapur studio"}`, `{"name":"Dapur","slug":"-dapur"}`,
		`{"name":"D","slug":"dapur"}`, `{"name":"Dapur","slug":"dapur","icon":"<svg>"}`, `{"name":"Dapur","slug":"dapur","display_order":-1}`} {
		assert.Equal(t, http.StatusUnprocessableEntity, a.call(http.MethodPost, "/admin/categories", "superadmin", bad).Code, bad)
	}
	assert.Contains(t, a.call(http.MethodPost, "/admin/categories", "superadmin", `{"name":"Musik","slug":"music-studio"}`).Body.String(), "CATEGORY_SLUG_TAKEN")

	path := "/admin/categories/" + musicID
	require.Equal(t, http.StatusOK, a.call(http.MethodPatch, path, "superadmin", `{"name":"Studio Band","slug":"lain","is_highlighted":false}`).Code)
	assert.Equal(t, models.Category{ID: musicID, Slug: "music-studio", Name: "Studio Band", Icon: "music", IsActive: true, DisplayOrder: 1}, store.list[0],
		"slug tidak pernah berubah, dan kolom yang tidak dikirim tetap")
	assert.Equal(t, http.StatusUnprocessableEntity, a.call(http.MethodPatch, path, "superadmin", `{"name":""}`).Code)

	store.used = musicID
	w := a.call(http.MethodDelete, path, "superadmin", "")
	assert.Equal(t, http.StatusConflict, w.Code)
	assert.Contains(t, w.Body.String(), "CATEGORY_IN_USE")
	store.used = ""
	assert.Equal(t, http.StatusOK, a.call(http.MethodDelete, path, "superadmin", "").Code)
	assert.Equal(t, http.StatusNotFound, a.call(http.MethodDelete, path, "superadmin", "").Code)

	other := "/admin/categories/" + otherID
	assert.Contains(t, a.call(http.MethodDelete, other, "superadmin", "").Body.String(), "CATEGORY_REQUIRED")
	assert.Contains(t, a.call(http.MethodPatch, other, "superadmin", `{"is_active":false}`).Body.String(), "CATEGORY_REQUIRED")
	assert.Equal(t, http.StatusOK, a.call(http.MethodPatch, other, "superadmin", `{"is_highlighted":true}`).Code)
}

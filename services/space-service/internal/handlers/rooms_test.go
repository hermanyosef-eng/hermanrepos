package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/repository"
)

// memSpaces meniru repository.Repo di memori.
type memSpaces struct {
	spaces []models.Space
	rooms  []models.Room
	// categories nil berarti semua kategori dianggap aktif.
	categories *memCategories
}

func (m *memSpaces) CategoriesActive(_ context.Context, refs []string) (bool, error) {
	if m.categories == nil {
		return true, nil
	}
	return !slices.ContainsFunc(refs, func(ref string) bool {
		return !slices.ContainsFunc(m.categories.list, func(k models.Category) bool { return k.IsActive && (k.Slug == ref || k.ID == ref) })
	}), nil
}

func (m *memSpaces) CreateSpace(_ context.Context, owner, slug string, active bool, in models.SpaceInput) (models.Space, error) {
	s := models.Space{ID: fmt.Sprintf("00000000-0000-4000-8000-%012d", len(m.spaces)+1), ProviderID: owner, Slug: slug, Title: in.Title,
		IsActive: active, Region: in.Region, OperatingHours: in.OperatingHours, PricePerHour: in.PricePerHour, MaxCapacity: in.MaxCapacity,
		CategoryID: in.CategoryID, Description: in.Description, AreaSqm: in.AreaSqm, MinDurationHours: in.MinDurationHours,
		DurationStepHours: in.DurationStepHours, LocationCity: in.LocationCity, Address: in.Address, HostDisplayName: in.HostDisplayName, ContactPhone: in.ContactPhone, Media: in.Media, Timezone: in.Timezone,
		Policy: models.Policy{RescheduleDeadlineDays: *in.RescheduleDeadlineDays, CancelFreeDaysBefore: *in.CancelFreeDaysBefore, LateCancelPenaltyPercent: *in.LateCancelPenaltyPercent}}
	m.spaces = append(m.spaces, s)
	return s, nil
}

func (m *memSpaces) UpdateSpace(_ context.Context, id, _ string, in models.SpaceInput) (models.Space, error) {
	for i := range m.spaces {
		if m.spaces[i].ID == id {
			m.spaces[i].Title, m.spaces[i].Region, m.spaces[i].HostDisplayName, m.spaces[i].ContactPhone = in.Title, in.Region, in.HostDisplayName, in.ContactPhone
			return m.spaces[i], nil
		}
	}
	return models.Space{}, repository.ErrNotFound
}

func (m *memSpaces) OwnedBy(_ context.Context, id, owner string) (models.Space, error) {
	for _, s := range m.spaces {
		if s.ID == id && (owner == "" || s.ProviderID == owner) {
			return s, nil
		}
	}
	return models.Space{}, repository.ErrNotFound
}

func (m *memSpaces) ActiveByID(ctx context.Context, id string) (models.Space, error) {
	s, err := m.OwnedBy(ctx, id, "")
	for _, r := range m.rooms {
		if r.SpaceID == id && r.IsActive {
			s.Rooms = append(s.Rooms, r)
		}
	}
	return s, err
}

func (m *memSpaces) Rooms(context.Context, string) ([]models.Room, error) { return m.rooms, nil }

func (m *memSpaces) Room(_ context.Context, id string) (models.Room, error) {
	for _, r := range m.rooms {
		if r.ID == id {
			return r, nil
		}
	}
	return models.Room{}, repository.ErrNotFound
}

func (m *memSpaces) CreateRoom(_ context.Context, spaceID, _ string, in models.RoomInput) (models.Room, error) {
	r := models.Room{ID: fmt.Sprintf("11111111-0000-4000-8000-%012d", len(m.rooms)+1), SpaceID: spaceID, Name: in.Name, Category: in.Category,
		AreaSqm: in.AreaSqm, Capacity: in.Capacity, PricePerHour: in.PricePerHour, MinDurationHours: in.MinDurationHours,
		DurationStepHours: in.DurationStepHours, IsActive: *in.IsActive}
	m.rooms = append(m.rooms, r)
	return r, nil
}

func (m *memSpaces) UpdateRoom(_ context.Context, room models.Room, _ string, in models.RoomInput) (models.Room, error) {
	active := 0
	for _, r := range m.rooms {
		if r.IsActive && r.ID != room.ID {
			active++
		}
	}
	if !*in.IsActive && active == 0 {
		return room, repository.ErrLastRoom
	}
	for i := range m.rooms {
		if m.rooms[i].ID == room.ID {
			m.rooms[i].Name, m.rooms[i].PricePerHour, m.rooms[i].IsActive = in.Name, in.PricePerHour, *in.IsActive
			return m.rooms[i], nil
		}
	}
	return room, repository.ErrNotFound
}

// countries berisi negara akun per role di bannerApp.do.
type countries map[string]string

func (c countries) Country(_ context.Context, id string) (string, error) {
	if country, ok := c[id]; ok {
		return country, nil
	}
	return "", errors.New("auth-service tidak menjawab")
}

func newSpaceApp(t *testing.T, accounts countries) (*bannerApp, *memSpaces) {
	gin.SetMode(gin.TestMode)
	store := &memSpaces{}
	a := &bannerApp{t: t, r: gin.New()}
	a.r.Use(func(c *gin.Context) { c.Set("detected_country", "ID") })
	SpaceRoutes(a.r, store, accounts, pageSecret)
	return a, store
}

// Alamat yang sah di tiap negara.
var regions = map[string]map[string]any{
	"ID": {"country": "ID", "province_state": "Jawa Barat", "regency_district": "Kota Bandung", "subdistrict": "Coblong", "postal_code": "40132"},
	"AU": {"country": "AU", "province_state": "NSW", "regency_district": "Sydney", "postal_code": "2000"},
	"JP": {"country": "JP", "province_state": "東京都", "regency_district": "渋谷区", "postal_code": "150-0001"},
}

func spaceBody(t *testing.T, country string, extra map[string]any) string {
	t.Helper()
	media := []map[string]string{{"media_type": "VIDEO", "url": "/v.mp4"}}
	for i := range 5 {
		media = append(media, map[string]string{"media_type": "IMAGE", "url": fmt.Sprintf("/%d.jpg", i)})
	}
	body := map[string]any{"category_id": "22222222-2222-4222-8222-222222222222", "title": "Studio Raka", "description": "Studio", "area_sqm": 20,
		"max_capacity": 5, "price_per_hour": 100, "min_duration_hours": 1, "address": "Jl. Uji 1", "media": media,
		"operating_hours": []map[string]any{{"day_of_week": 1, "open_time": "09:00", "close_time": "21:00"}}}
	for _, m := range []map[string]any{regions[country], extra} {
		for k, v := range m {
			body[k] = v
		}
	}
	raw, err := json.Marshal(body)
	require.NoError(t, err)
	return string(raw)
}

func id(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var out struct{ Data struct{ ID string } }
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out))
	return out.Data.ID
}

func TestSpaceTerkunciKeNegaraAkun(t *testing.T) {
	a, store := newSpaceApp(t, countries{"u-spaceowner": "ID", "u-co_admin": ""})
	for i := range 2 {
		w := a.call(http.MethodPost, "/spaces", "spaceowner", spaceBody(t, "ID", nil))
		require.Equal(t, http.StatusCreated, w.Code, "space ke-%d: %s", i+1, w.Body)
	}
	require.Len(t, store.spaces, 2)
	for _, path := range []string{"/spaces", "/provider/spaces"} {
		for _, country := range []string{"AU", "JP"} {
			w := a.call(http.MethodPost, path, "spaceowner", spaceBody(t, country, nil))
			assert.Equal(t, http.StatusForbidden, w.Code, "%s %s", path, country)
			assert.Contains(t, w.Body.String(), "COUNTRY_LOCKED")
			assert.Contains(t, w.Body.String(), "Akun Space Owner Anda terdaftar di Indonesia. Untuk mendaftarkan space di luar negeri, silakan buat akun baru sesuai negara tersebut.")
		}
	}
	path := "/spaces/" + store.spaces[0].ID
	assert.Equal(t, http.StatusOK, a.call(http.MethodPatch, path, "spaceowner", `{"title":"Nama Lain"}`).Code)
	assert.Equal(t, http.StatusForbidden, a.call(http.MethodPatch, path, "spaceowner", `{"country":"JP"}`).Code)
	assert.Equal(t, http.StatusForbidden, a.call(http.MethodPut, "/provider"+path, "spaceowner", spaceBody(t, "AU", nil)).Code)
	assert.Equal(t, "ID", store.spaces[0].Country)

	assert.Contains(t, a.call(http.MethodPost, "/spaces", "co_admin", spaceBody(t, "ID", nil)).Body.String(), "COUNTRY_UNSET")
	assert.Equal(t, http.StatusBadGateway, a.call(http.MethodPost, "/spaces", "superadmin", spaceBody(t, "ID", nil)).Code, "tidak lolos saat auth-service mati")
	assert.Len(t, store.spaces, 2)
}

func TestSpaceLamaDiNegaraLainTetapBisaDiedit(t *testing.T) {
	a, store := newSpaceApp(t, countries{"u-spaceowner": "AU"})
	require.Equal(t, http.StatusCreated, a.call(http.MethodPost, "/spaces", "spaceowner", spaceBody(t, "AU", nil)).Code)
	a.r = gin.New()
	SpaceRoutes(a.r, store, countries{"u-spaceowner": "ID"}, pageSecret)
	assert.Equal(t, http.StatusOK, a.call(http.MethodPatch, "/spaces/"+store.spaces[0].ID, "spaceowner", `{"title":"Nama Lain"}`).Code)
}

func TestRoomDiSatuSpace(t *testing.T) {
	a, store := newSpaceApp(t, countries{"u-spaceowner": "ID"})
	s := id(t, a.call(http.MethodPost, "/spaces", "spaceowner", spaceBody(t, "ID", nil)))
	rooms := "/spaces/" + s + "/rooms"
	const roomA = `{"name":"Room A","category":"podcast","capacity":4,"price_per_hour":50000}`

	assert.Equal(t, http.StatusUnauthorized, a.call(http.MethodPost, rooms, "", roomA).Code)
	assert.Equal(t, http.StatusForbidden, a.call(http.MethodPost, rooms, "customer", roomA).Code)
	first := id(t, a.call(http.MethodPost, rooms, "spaceowner", roomA))
	second := id(t, a.call(http.MethodPost, rooms, "co_admin", strings.Replace(roomA, "Room A", "Room B", 1)))
	require.Len(t, store.rooms, 2, "admin boleh menambah room di space orang lain")
	assert.Equal(t, []int{1, 1}, []int{store.rooms[0].MinDurationHours, store.rooms[0].DurationStepHours})
	for _, bad := range []string{`{}`, `{"name":"A","category":"podcast","capacity":4,"price_per_hour":50000}`,
		`{"name":"Room C","category":"podcast","capacity":0,"price_per_hour":50000}`, `{"name":"Room C","category":"podcast","capacity":4,"price_per_hour":-1}`,
		`{"name":"Room C","category":"podcast","capacity":4,"price_per_hour":1,"min_duration_hours":13}`} {
		assert.Equal(t, http.StatusUnprocessableEntity, a.call(http.MethodPost, rooms, "spaceowner", bad).Code, bad)
	}

	// Pemilik lain tidak bisa menyentuh room ini.
	store.spaces[0].ProviderID = "orang-lain"
	assert.Equal(t, http.StatusNotFound, a.call(http.MethodPost, rooms, "spaceowner", roomA).Code)
	assert.Equal(t, http.StatusNotFound, a.call(http.MethodPatch, "/rooms/"+first, "spaceowner", `{"price_per_hour":1}`).Code)
	assert.Equal(t, http.StatusNotFound, a.call(http.MethodDelete, "/rooms/"+first, "spaceowner", "").Code)
	assert.Equal(t, http.StatusNotFound, a.call(http.MethodPost, "/rooms/"+first+"/calendar-token", "spaceowner", `{}`).Code)
	store.spaces[0].ProviderID = "u-spaceowner"

	// Kunci feed kalender hanya untuk pemilik space, dan tidak boleh tersimpan di cache.
	assert.Equal(t, http.StatusUnauthorized, a.call(http.MethodPost, "/rooms/"+first+"/calendar-token", "", `{}`).Code)
	assert.Equal(t, http.StatusForbidden, a.call(http.MethodPost, "/rooms/"+first+"/calendar-token", "customer", `{}`).Code)
	w := a.call(http.MethodPost, "/rooms/"+first+"/calendar-token", "spaceowner", `{"rotate":true}`)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "token-"+first+"-true")
	assert.Equal(t, "no-store", w.Header().Get("Cache-Control"))

	require.Equal(t, http.StatusOK, a.call(http.MethodPatch, "/rooms/"+first, "spaceowner", `{"price_per_hour":60000}`).Code)
	assert.Equal(t, int64(60000), store.rooms[0].PricePerHour)
	assert.Equal(t, "Room A", store.rooms[0].Name, "kolom lain tetap")
	require.Equal(t, http.StatusOK, a.call(http.MethodDelete, "/rooms/"+first, "spaceowner", "").Code)
	public := a.call(http.MethodGet, rooms, "", "").Body.String()
	assert.Contains(t, public, "Room B")
	assert.NotContains(t, public, "Room A", "room nonaktif tidak tampil untuk publik")
	assert.Contains(t, a.call(http.MethodGet, "/provider"+rooms, "spaceowner", "").Body.String(), "Room A")
	assert.Contains(t, a.call(http.MethodDelete, "/rooms/"+second, "spaceowner", "").Body.String(), "LAST_ROOM")
	assert.Equal(t, http.StatusOK, a.call(http.MethodPatch, "/rooms/"+first, "spaceowner", `{"is_active":true}`).Code)
	assert.Equal(t, http.StatusNotFound, a.call(http.MethodGet, "/spaces/bukan-uuid/rooms", "", "").Code)
}

func TestSpaceDenganBeberapaRoom(t *testing.T) {
	a, store := newSpaceApp(t, countries{"u-spaceowner": "ID"})
	room := func(name string, price, capacity int) map[string]any {
		return map[string]any{"name": name, "category": "podcast", "capacity": capacity, "price_per_hour": price}
	}
	w := a.call(http.MethodPost, "/spaces", "spaceowner", spaceBody(t, "ID", map[string]any{
		"max_capacity": 0, "price_per_hour": 0, "rooms": []any{room("Room A", 90, 4), room("Room B", 70, 12)}}))
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	assert.Equal(t, int64(70), store.spaces[0].PricePerHour, "kartu menampilkan harga termurah")
	assert.Equal(t, 12, store.spaces[0].MaxCapacity)
	w = a.call(http.MethodPost, "/spaces", "spaceowner", spaceBody(t, "ID", map[string]any{"rooms": []any{room("Room A", 0, 4)}}))
	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
}

func (m *memSpaces) CalendarToken(_ context.Context, id string, rotate bool) (string, error) {
	return fmt.Sprintf("token-%s-%v", id, rotate), nil
}

func (m *memSpaces) RoomCalendar(context.Context, string, string) (models.RoomCalendar, error) {
	return models.RoomCalendar{}, repository.ErrNotFound
}

func (m *memSpaces) SetPricing(context.Context, string, models.Pricing) error { return nil }

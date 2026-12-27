package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/space-service/internal/geoip"
	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/repository"
)

func (m *memSpaces) Search(_ context.Context, f repository.Filter) ([]models.Space, error) {
	out := []models.Space{}
	for _, s := range m.spaces {
		if s.Country == f.Country && s.AvgRating >= f.MinRating {
			out = append(out, s)
		}
	}
	return out, nil
}

func (m *memSpaces) Count(ctx context.Context, f repository.Filter) (int, error) {
	list, err := m.Search(ctx, f)
	return len(list) + 30, err
}

func (m *memSpaces) ActiveBySlug(_ context.Context, slug, country string) (models.Space, error) {
	for _, s := range m.spaces {
		if s.Slug == slug && s.Country == country {
			return s, nil
		}
	}
	return models.Space{}, repository.ErrNotFound
}

func (m *memSpaces) Cities(_ context.Context, country string) ([]models.City, error) {
	out := []models.City{}
	for _, s := range m.spaces {
		if s.Country == country {
			out = append(out, models.City{Name: s.LocationCity, Country: s.Country})
		}
	}
	return out, nil
}

type noOwners struct{}

func (noOwners) Get(context.Context, string, string) *models.Owner { return nil }

func visitorFrom(t *testing.T, o geoip.Options) gin.HandlerFunc {
	t.Helper()
	d, err := geoip.New(o)
	require.NoError(t, err)
	return geoip.GeoIPMiddleware(d)
}

type geoApp struct {
	t *testing.T
	r *gin.Engine
}

// newGeoApp berisi satu space per negara dengan slug studio-id, studio-au, dan studio-jp.
func newGeoApp(t *testing.T, o geoip.Options) *geoApp {
	gin.SetMode(gin.TestMode)
	store := &memSpaces{}
	for i, country := range []string{"ID", "AU", "JP"} {
		store.spaces = append(store.spaces, models.Space{ID: spaceIDs[country], Slug: map[string]string{"ID": "studio-id", "AU": "studio-au", "JP": "studio-jp"}[country],
			LocationCity: fmt.Sprintf("Kota %d", i), Region: models.Region{Country: country}, IsActive: true})
	}
	a := &geoApp{t, gin.New()}
	a.r.Use(visitorFrom(t, o))
	CatalogRoutes(a.r, store, nil, noOwners{})
	SpaceRoutes(a.r, store, countries{}, pageSecret)
	return a
}

var spaceIDs = map[string]string{
	"ID": "00000000-0000-4000-8000-000000000001", "AU": "00000000-0000-4000-8000-000000000002", "JP": "00000000-0000-4000-8000-000000000003",
}

// get memanggil dari localhost. country kosong berarti tanpa header CF-IPCountry.
func (a *geoApp) get(path, country string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/api/v1"+path, nil)
	req.RemoteAddr = "127.0.0.1:5000"
	if country != "" {
		req.Header.Set("CF-IPCountry", country)
	}
	w := httptest.NewRecorder()
	a.r.ServeHTTP(w, req)
	return w
}

// countriesIn mengembalikan negara dari semua data di jawaban.
func (a *geoApp) countriesIn(path, country string) []string {
	a.t.Helper()
	w := a.get(path, country)
	require.Equal(a.t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(a.t, "private, no-store", w.Header().Get("Cache-Control"))
	var body struct{ Data []struct{ Country string } }
	require.NoError(a.t, json.Unmarshal(w.Body.Bytes(), &body))
	out := []string{}
	for _, s := range body.Data {
		out = append(out, s.Country)
	}
	return out
}

var trusted = geoip.Options{TrustHeaders: true}

func TestSpaceHanyaDariNegaraPengunjung(t *testing.T) {
	a := newGeoApp(t, trusted)
	for _, path := range []string{"/spaces", "/cities"} {
		assert.Equal(t, []string{"ID"}, a.countriesIn(path, "ID"), path)
		assert.Equal(t, []string{"AU"}, a.countriesIn(path, "AU"), "%s dari VPN Australia", path)
		assert.Equal(t, []string{"JP"}, a.countriesIn(path, "JP"), path)
		assert.Empty(t, a.countriesIn(path, "US"), "%s dari negara yang belum dilayani", path)
	}
}

func TestQueryCountryTidakBisaMelewatiFilter(t *testing.T) {
	a := newGeoApp(t, trusted)
	for _, query := range []string{"?country=AU", "?country=au", "?country=ID&country=AU", "?country=", "?city=Sydney&country=AU"} {
		assert.Equal(t, []string{"ID"}, a.countriesIn("/spaces"+query, "ID"), query)
	}
}

func TestDetailSpaceNegaraLain404(t *testing.T) {
	a := newGeoApp(t, trusted)
	assert.Equal(t, http.StatusOK, a.get("/spaces/studio-id", "ID").Code)
	assert.Equal(t, http.StatusOK, a.get("/spaces/studio-au", "AU").Code)
	for _, path := range []string{"/spaces/studio-au", "/spaces/studio-jp", "/spaces/studio-au?country=AU", "/spaces/" + spaceIDs["AU"] + "/rooms"} {
		w := a.get(path, "ID")
		assert.Equal(t, http.StatusNotFound, w.Code, path)
		assert.NotContains(t, w.Body.String(), `"country"`, path)
	}
	assert.Equal(t, http.StatusOK, a.get("/spaces/"+spaceIDs["AU"]+"/rooms", "AU").Code)
}

func TestLocalhostMemakaiNegaraBawaan(t *testing.T) {
	assert.Equal(t, []string{"ID"}, newGeoApp(t, geoip.Options{}).countriesIn("/spaces", ""))
	assert.Equal(t, []string{"JP"}, newGeoApp(t, geoip.Options{DevCountry: "JP"}).countriesIn("/spaces", ""))
	assert.Equal(t, []string{"ID"}, newGeoApp(t, geoip.Options{}).countriesIn("/spaces", "AU"), "header klien diabaikan tanpa TRUST_PROXY_HEADERS")
}

func TestGeoMe(t *testing.T) {
	a := newGeoApp(t, trusted)
	for country, want := range map[string]string{
		"ID": `{"country":"ID","supported":true,"currency":"IDR"}`,
		"AU": `{"country":"AU","supported":true,"currency":"AUD"}`,
		"JP": `{"country":"JP","supported":true,"currency":"JPY"}`,
		"US": `{"country":"US","supported":false,"currency":""}`,
	} {
		w := a.get("/geo/me", country)
		require.Equal(t, http.StatusOK, w.Code)
		var body struct{ Data json.RawMessage }
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		assert.JSONEq(t, want, string(body.Data))
	}
}

func TestMinRatingMenyaringSpace(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(visitorFrom(t, geoip.Options{DevCountry: "ID", Fixed: "ID"}))
	CatalogRoutes(r, &memSpaces{spaces: []models.Space{
		{ID: "4.8", Country: "ID", AvgRating: 4.8, ReviewCount: 4},
		{ID: "3", Country: "ID", AvgRating: 3, ReviewCount: 4},
		{ID: "2.3", Country: "ID", AvgRating: 2.3, ReviewCount: 3},
		{ID: "baru", Country: "ID"},
	}}, nil, noOwners{})
	for query, want := range map[string][]string{"": {"4.8", "3", "2.3", "baru"}, "?min_rating=1": {"4.8", "3", "2.3"}, "?min_rating=3": {"4.8", "3"}, "?min_rating=5": {}} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/spaces"+query, nil))
		require.Equal(t, http.StatusOK, w.Code, w.Body)
		var body struct{ Data []models.Space }
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		got := []string{}
		for _, s := range body.Data {
			got = append(got, s.ID)
		}
		assert.Equal(t, want, got, query)
	}
}

// Space tanpa ulasan pun mengirim kedua field, supaya kartu di Explore bisa menampilkan "Baru".
func TestDaftarSpaceMemuatRating(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(visitorFrom(t, geoip.Options{DevCountry: "ID", Fixed: "ID"}))
	CatalogRoutes(r, &memSpaces{spaces: []models.Space{
		{ID: "a", Country: "ID", AvgRating: 4.8, ReviewCount: 12},
		{ID: "b", Country: "ID"},
	}}, nil, noOwners{})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/spaces?min_rating=0&sort=rating_desc", nil))
	require.Equal(t, http.StatusOK, w.Code, w.Body)
	var got struct{ Data []map[string]any }
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	require.Len(t, got.Data, 2)
	for i, want := range [][2]float64{{4.8, 12}, {0, 0}} {
		assert.Equal(t, want[0], got.Data[i]["avg_rating"])
		assert.Equal(t, want[1], got.Data[i]["review_count"])
	}
}

func TestJumlahSemuaHasilDiHeader(t *testing.T) {
	assert.Equal(t, "31", newGeoApp(t, trusted).get("/spaces", "ID").Header().Get("X-Total-Count"))
}

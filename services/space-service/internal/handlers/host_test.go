package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/services"
	"lockinspace/space-service/internal/storage"
)

// Jawaban auth-service sengaja memuat semua data pribadi, untuk memastikan tidak satu pun diteruskan ke publik.
const authUsers = `{"data":[
	{"id":"admin","name":"Budi Rahasia","full_name":"Budi Rahasia","email":"budi@rahasia.test","phone":"+628111","public_name":"LockinSpace Official","host_name":"LockinSpace Official","public_avatar_url":null},
	{"id":"u-owner","name":"Raka Pratama","full_name":"Raka Pratama","email":"raka@rahasia.test","phone":"+628333","public_name":"Raka P.","host_name":"Studio Ruang Kreatif","public_avatar_url":null,"contact_phone":"+62215550101","contact_email":"halo@kreatif.test"},
	{"id":"u-customer","name":"Andi Saputra","full_name":"Andi Saputra","email":"andi@rahasia.test","phone":"+628222","public_name":"Andi Drum","host_name":"Host LockinSpace"}]}`

func newPublicApp(t *testing.T, owner, host string, edit ...func(*models.Space)) *gin.Engine {
	gin.SetMode(gin.TestMode)
	var all struct{ Data []map[string]any }
	require.NoError(t, json.Unmarshal([]byte(authUsers), &all))
	auth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		ids := strings.Split(req.URL.Query().Get("ids"), ",")
		found := slices.DeleteFunc(slices.Clone(all.Data), func(u map[string]any) bool { return !slices.Contains(ids, u["id"].(string)) })
		_ = json.NewEncoder(w).Encode(map[string]any{"data": found})
	}))
	t.Cleanup(auth.Close)
	owners := services.NewOwners(auth.URL, "")
	files, err := storage.NewLocal(t.TempDir())
	require.NoError(t, err)

	s := models.Space{ID: ratedID, ProviderID: owner, Slug: "aula", Title: "Aula", HostDisplayName: host, Region: models.Region{Country: "ID"}, IsActive: true, IsAvailable: true}
	for _, f := range edit {
		f(&s)
	}
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("detected_country", "ID") })
	CatalogRoutes(r, &memSpaces{spaces: []models.Space{s}}, nil, owners)
	ReviewRoutes(r, &memReviews{taken: map[string]bool{}, space: s, list: []models.Review{{ID: doneID, UserID: "u-customer", Rating: 5, Comment: "Bagus", CreatedAt: time.Now()}}},
		memBookings{}, owners, services.NewUploads(files, bannerAPI), pageSecret)
	return r
}

func TestEndpointPublikTanpaDataPribadi(t *testing.T) {
	for name, tc := range map[string]struct{ owner, host, want string }{
		"admin tanpa nama host":  {"admin", "", "LockinSpace Official"},
		"admin dengan nama host": {"admin", "Aula Kota", "Aula Kota"},
		"space owner":            {"u-owner", "", "Studio Ruang Kreatif"},
	} {
		t.Run(name, func(t *testing.T) {
			r := newPublicApp(t, tc.owner, tc.host)
			for _, path := range []string{"/spaces", "/spaces/aula", "/spaces/" + ratedID + "/reviews"} {
				w := httptest.NewRecorder()
				r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1"+path, nil))
				require.Equal(t, http.StatusOK, w.Code, w.Body.String())
				for _, secret := range []string{"full_name", "Budi", "Raka", "Andi Saputra", "rahasia.test", "+628", `"email"`, `"phone"`} {
					assert.NotContains(t, w.Body.String(), secret, path)
				}
				switch path {
				case "/spaces/aula":
					var out struct{ Data models.Space }
					require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out))
					require.NotNil(t, out.Data.Owner)
					assert.Equal(t, tc.want, out.Data.Owner.Name)
				case "/spaces/" + ratedID + "/reviews":
					assert.Contains(t, w.Body.String(), `"reviewer_name":"Andi Drum"`)
				}
			}
		})
	}
}

func TestNamaHostPerSpace(t *testing.T) {
	errs := func(host string) []string {
		in := models.SpaceInput{HostDisplayName: host}
		return in.Validate()
	}
	const length, markup = "Nama host harus 2 sampai 100 karakter", "Nama alias tidak boleh berisi tanda < atau >"
	assert.NotContains(t, errs(""), length)
	assert.NotContains(t, errs("Rooftop Kemang"), length)
	assert.Contains(t, errs("A"), length)
	assert.Contains(t, errs("<img src=x>"), markup)
	assert.Empty(t, models.ReservedHost("Rooftop Kemang"))
	assert.NotEmpty(t, models.ReservedHost("LOCKIN SPACE official"))
}

func TestHanyaAdminBolehMemakaiNamaResmi(t *testing.T) {
	a, store := newSpaceApp(t, countries{"u-spaceowner": "ID", "u-superadmin": "ID"})
	official := spaceBody(t, "ID", map[string]any{"host_display_name": "LockinSpace Official"})
	assert.Equal(t, http.StatusUnprocessableEntity, a.call(http.MethodPost, "/spaces", "spaceowner", official).Code)
	w := a.call(http.MethodPost, "/spaces", "superadmin", official)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	require.Equal(t, http.StatusCreated, a.call(http.MethodPost, "/spaces", "spaceowner", spaceBody(t, "ID", map[string]any{"host_display_name": " Rooftop  Kemang "})).Code)
	assert.Equal(t, "Rooftop Kemang", store.spaces[1].HostDisplayName)

	// PATCH tanpa kolomnya tidak menghapus nama host.
	w = a.call(http.MethodPatch, "/spaces/"+store.spaces[1].ID, "spaceowner", `{"title":"Judul Baru"}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, "Rooftop Kemang", store.spaces[1].HostDisplayName)
}

// Kontak brand dan nomor lokasi hanya untuk customer yang sudah membayar, jadi kuncinya pun tidak ada di endpoint publik.
func TestKontakTidakAdaDiEndpointPublik(t *testing.T) {
	for _, available := range []bool{true, false} {
		r := newPublicApp(t, "u-owner", "", func(s *models.Space) { s.ContactPhone, s.IsAvailable = "+62225550202", available })
		for _, path := range []string{"/spaces", "/spaces/aula", "/spaces/" + ratedID + "/reviews"} {
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1"+path, nil))
			require.Equal(t, http.StatusOK, w.Code, w.Body.String())
			for _, secret := range []string{"contact", "phone", "+62", "kreatif.test"} {
				assert.NotContains(t, w.Body.String(), secret, path)
			}
		}
	}
}

func TestNomorTeleponLokasi(t *testing.T) {
	a, store := newSpaceApp(t, countries{"u-spaceowner": "ID"})
	w := a.call(http.MethodPost, "/spaces", "spaceowner", spaceBody(t, "ID", map[string]any{"contact_phone": "(022) 555-0202"}))
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	path := "/spaces/" + store.spaces[0].ID
	assert.Equal(t, "+62225550202", store.spaces[0].ContactPhone)
	require.Equal(t, http.StatusOK, a.call(http.MethodPatch, path, "spaceowner", `{"title":"Judul Baru"}`).Code)
	assert.Equal(t, "+62225550202", store.spaces[0].ContactPhone, "PATCH tanpa kolomnya tidak menghapus nomor")
	w = a.call(http.MethodPatch, path, "spaceowner", `{"contact_phone":"telepon saja"}`)
	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	assert.Contains(t, w.Body.String(), "Nomor kontak harus diawali 0")
	require.Equal(t, http.StatusOK, a.call(http.MethodPatch, path, "spaceowner", `{"contact_phone":""}`).Code)
	assert.Empty(t, store.spaces[0].ContactPhone)
}

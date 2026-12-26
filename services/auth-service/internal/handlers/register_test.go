package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/auth-service/internal/config"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/services"
)

// registerStore mencatat akun yang dibuat.
type registerStore struct {
	services.Store
	created []models.RegisterInput
}

func (s *registerStore) Create(_ context.Context, in models.RegisterInput, _ string) (models.User, error) {
	s.created = append(s.created, in)
	return models.User{ID: custID, FullName: in.FullName, Email: in.Email, Role: in.Role, IsSpaceowner: in.IsSpaceowner,
		OwnerDisplayName: &in.OwnerDisplayName, IsActive: true}, nil
}

type noMail struct{ services.Mailer }

func (noMail) SendVerification(string, string, string) error { return nil }

func TestDaftarSpaceOwnerSatuAkun(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &registerStore{}
	auth, err := services.NewAuth(config.Config{JWTSecret: secret, AccessTTL: time.Hour, RefreshTTL: time.Hour}, store, noMail{}, nil)
	require.NoError(t, err)
	r := gin.New()
	Routes(r, auth, secret, "http://app")
	post := func(body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(body)))
		return w
	}

	w := post(`{"full_name":"Raka Pratama","owner_display_name":"Studio Ruang Kreatif","email":"raka@test.local","password":"rahasia-uji-123","role":"PROVIDER"}`)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	var out struct{ Data services.Session }
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out))
	require.Len(t, store.created, 1, "satu akun untuk dua peran")
	got := store.created[0]
	assert.Equal(t, "Raka Pratama", got.FullName)
	assert.Equal(t, "Studio Ruang Kreatif", got.OwnerDisplayName)
	assert.Equal(t, models.RoleCustomer, got.Role)
	assert.True(t, got.IsSpaceowner)
	assert.Equal(t, "Raka Pratama", out.Data.User.FullName)
	assert.Equal(t, "Studio Ruang Kreatif", *out.Data.User.OwnerDisplayName)

	for name, body := range map[string]string{
		"tanpa nama toko": `{"full_name":"Raka Pratama","email":"raka@test.local","password":"rahasia-uji-123","role":"PROVIDER"}`,
		"tanpa nama asli": `{"owner_display_name":"Studio Ruang Kreatif","email":"raka@test.local","password":"rahasia-uji-123","role":"PROVIDER"}`,
	} {
		assert.Equal(t, http.StatusUnprocessableEntity, post(body).Code, name)
	}
	assert.Len(t, store.created, 1)
}

func TestNamaBrandAdmin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for role, want := range map[string]int{models.RoleSuperadmin: http.StatusOK, models.RoleCustomer: http.StatusUnprocessableEntity} {
		store := aliasStore{accounts{byID: map[string]models.User{custID: {ID: custID, FullName: "Budi Rahasia", Role: role, IsActive: true}}}}
		auth, err := services.NewAuth(config.Config{JWTSecret: secret}, store, nil, nil)
		require.NoError(t, err)
		r := gin.New()
		Routes(r, auth, secret, "http://app")
		req := httptest.NewRequest(http.MethodPatch, "/api/v1/profile", strings.NewReader(`{"owner_display_name":"LockinSpace Studio"}`))
		req.Header.Set("Authorization", bearer(t, custID, role))
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, want, w.Code, role)
		if want == http.StatusOK {
			assert.Equal(t, "LockinSpace Studio", store.byID[custID].HostName(""))
		}
	}
}

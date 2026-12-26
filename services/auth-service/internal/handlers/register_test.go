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

// patchProfile mengirim PATCH /profile sebagai role itu dan mengembalikan akunnya setelah itu.
func patchProfile(t *testing.T, before models.User, body string) (int, models.User) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	before.ID, before.IsActive = custID, true
	store := aliasStore{accounts{byID: map[string]models.User{custID: before}}}
	auth, err := services.NewAuth(config.Config{JWTSecret: secret}, store, nil, nil)
	require.NoError(t, err)
	r := gin.New()
	Routes(r, auth, secret, "http://app")
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/profile", strings.NewReader(body))
	req.Header.Set("Authorization", bearer(t, custID, before.Role))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w.Code, store.byID[custID]
}

func TestSatuAliasUntukCustomerDanAdmin(t *testing.T) {
	brand := "Studio Senja"
	for _, role := range []string{models.RoleCustomer, models.RoleSuperadmin} {
		code, u := patchProfile(t, models.User{FullName: "Budi Rahasia", Role: role, OwnerDisplayName: &brand}, `{"display_name":" Kak  Bud "}`)
		require.Equal(t, http.StatusOK, code, role)
		assert.Equal(t, "Kak Bud", u.PublicName(), role)
		assert.Equal(t, "Studio Senja", u.HostName(""), role)
		assert.Equal(t, "Budi Rahasia", u.FullName, role)
	}
}

func TestNamaTokoTidakMengubahAlias(t *testing.T) {
	alias := "Raka P."
	code, u := patchProfile(t, models.User{FullName: "Raka Pratama", Role: models.RoleCustomer, IsSpaceowner: true, DisplayName: &alias}, `{"owner_display_name":"Studio Ruang Kreatif"}`)
	require.Equal(t, http.StatusOK, code)
	assert.Equal(t, "Studio Ruang Kreatif", u.HostName(""))
	assert.Equal(t, "Raka P.", u.PublicName())
	assert.Equal(t, "Raka Pratama", u.FullName)
}

func TestNamaResmiHanyaUntukAdmin(t *testing.T) {
	for _, field := range []string{"display_name", "owner_display_name"} {
		body := `{"` + field + `":"LockinSpace Studio"}`
		code, _ := patchProfile(t, models.User{FullName: "Budi", Role: models.RoleSuperadmin}, body)
		assert.Equal(t, http.StatusOK, code, field)
		code, _ = patchProfile(t, models.User{FullName: "Budi", Role: models.RoleCustomer}, body)
		assert.Equal(t, http.StatusUnprocessableEntity, code, field)
	}
}

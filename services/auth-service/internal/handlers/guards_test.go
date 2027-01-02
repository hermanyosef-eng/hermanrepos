package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/auth-service/internal/config"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
	"lockinspace/auth-service/internal/services"
)

const (
	secret  = "secret-khusus-unit-test-32-karakter"
	superID = "00000000-0000-4000-8000-0000000000a1"
	coID    = "00000000-0000-4000-8000-0000000000a2"
	custID  = "00000000-0000-4000-8000-0000000000a3"
)

// accounts adalah Store di memori yang hanya mengenal tiga akun.
type accounts struct {
	services.Store
	byID map[string]models.User
}

func (s accounts) ByID(_ context.Context, id string) (models.User, error) {
	u, ok := s.byID[id]
	if !ok {
		return u, repository.ErrNotFound
	}
	return u, nil
}

func (s accounts) SetActive(_ context.Context, id string, active bool, sync func() error) (models.User, error) {
	u := s.byID[id]
	u.IsActive = active
	return u, sync()
}

func (s accounts) Update(_ context.Context, id string, _ models.AdminUserInput) (models.User, error) {
	return s.byID[id], nil
}

func (s accounts) SetActiveSession(context.Context, string, string) error { return nil }

func openGate(context.Context, string) (string, error) { return "", nil }

func bearer(t *testing.T, id, role string) string {
	t.Helper()
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": id, "role": role, "typ": "access", "exp": time.Now().Add(time.Hour).Unix(),
	}).SignedString([]byte(secret))
	require.NoError(t, err)
	return "Bearer " + s
}

func TestStatusDanEditDijagaRole(t *testing.T) {
	gin.SetMode(gin.TestMode)
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer other.Close()
	pending := models.KYCPending
	store := accounts{byID: map[string]models.User{
		superID: {ID: superID, Role: models.RoleSuperadmin, IsActive: true},
		coID:    {ID: coID, Role: models.RoleCoAdmin, IsActive: true, KYCStatus: &pending},
		custID:  {ID: custID, Role: models.RoleCustomer, IsActive: true},
	}}
	auth, err := services.NewAuth(config.Config{JWTSecret: secret, SpaceServiceURL: other.URL, BookingServiceURL: other.URL, InboxServiceURL: other.URL}, store, nil, nil)
	require.NoError(t, err)
	r := gin.New()
	Routes(r, auth, secret, "http://app")

	off := `{"is_active":false}`
	for _, tc := range []struct {
		name, id, role, path, body string
		want                       int
	}{
		{"co_admin menonaktifkan superadmin", coID, models.RoleCoAdmin, superID + "/status", off, http.StatusForbidden},
		{"co_admin mengedit superadmin", coID, models.RoleCoAdmin, superID, `{"name":"Diganti"}`, http.StatusForbidden},
		{"superadmin menonaktifkan co_admin", superID, models.RoleSuperadmin, coID + "/status", off, http.StatusOK},
		{"superadmin mengedit co_admin", superID, models.RoleSuperadmin, coID, `{"name":"Diganti"}`, http.StatusOK},
		{"co_admin menonaktifkan customer", coID, models.RoleCoAdmin, custID + "/status", off, http.StatusOK},
		{"superadmin menonaktifkan diri sendiri", superID, models.RoleSuperadmin, superID + "/status", off, http.StatusConflict},
		{"customer", custID, models.RoleCustomer, coID + "/status", off, http.StatusForbidden},
		{"is_active kosong", superID, models.RoleSuperadmin, coID + "/status", `{}`, http.StatusBadRequest},
		{"user tidak ada", superID, models.RoleSuperadmin, "00000000-0000-4000-8000-0000000000ff/status", off, http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPatch, "/api/v1/admin/users/"+tc.path, strings.NewReader(tc.body))
			req.Header.Set("Authorization", bearer(t, tc.id, tc.role))
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			assert.Equal(t, tc.want, w.Code, w.Body.String())
		})
	}
	t.Run("tanpa login", func(t *testing.T) {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPatch, "/api/v1/admin/users/"+coID+"/status", strings.NewReader(off)))
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

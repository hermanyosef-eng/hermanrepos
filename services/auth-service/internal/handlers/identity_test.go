package handlers

import (
	"context"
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
	"golang.org/x/crypto/bcrypt"
)

func (s accounts) List(context.Context, string, string) ([]models.User, error) { return nil, nil }

// SetPassword meniru repository untuk co_admin.
func (s accounts) SetPassword(_ context.Context, id, hash string) error {
	u := s.byID[id]
	expires := time.Now().Add(30 * 24 * time.Hour)
	u.PasswordHash, u.MustChangePassword, u.PasswordExpiresAt = hash, false, &expires
	s.byID[id] = u
	return nil
}

func TestAreaAdminDitutupSampaiPasswordDiganti(t *testing.T) {
	gin.SetMode(gin.TestMode)
	hash, err := bcrypt.GenerateFromPassword([]byte("password-undangan"), bcrypt.MinCost)
	require.NoError(t, err)
	pending := models.KYCPending
	past, future := time.Now().Add(-time.Hour), time.Now().Add(time.Hour)
	co := models.User{ID: coID, Role: models.RoleCoAdmin, IsActive: true, PasswordHash: string(hash), KYCStatus: &pending}

	for name, tc := range map[string]struct {
		must    bool
		expires *time.Time
	}{"co_admin baru": {true, &future}, "password sudah lewat 30 hari": {false, &past}} {
		t.Run(name, func(t *testing.T) {
			u := co
			u.MustChangePassword, u.PasswordExpiresAt = tc.must, tc.expires
			store := accounts{byID: map[string]models.User{coID: u,
				superID: {ID: superID, Role: models.RoleSuperadmin, IsActive: true, MustChangePassword: true, PasswordExpiresAt: &past}}}
			auth, err := services.NewAuth(config.Config{JWTSecret: secret}, store, nil)
			require.NoError(t, err)
			r := gin.New()
			Routes(r, auth, secret, "http://app")
			InboxRoutes(r, services.NewInbox(nil, nil, nil, nil), secret, auth.AdminGate)
			IdentityRoutes(r, services.NewIdentity(services.IdentityConfig{}, nil, nil, nil, nil), secret, auth.AdminGate)
			call := func(id, role, method, path, body string) *httptest.ResponseRecorder {
				req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
				req.Header.Set("Authorization", bearer(t, id, role))
				w := httptest.NewRecorder()
				r.ServeHTTP(w, req)
				return w
			}

			for _, path := range []string{"/admin/users", "/admin/tickets", "/admin/kyc"} {
				w := call(coID, models.RoleCoAdmin, http.MethodGet, path, "")
				assert.Equal(t, http.StatusForbidden, w.Code, path)
				assert.Contains(t, w.Body.String(), "PASSWORD_CHANGE_REQUIRED")
			}
			assert.Equal(t, http.StatusOK, call(superID, models.RoleSuperadmin, http.MethodGet, "/admin/users", "").Code, "superadmin bebas")
			blocked := call(coID, models.RoleCoAdmin, http.MethodPatch, "/users/me", `{"location":"Bandung"}`)
			assert.Equal(t, http.StatusForbidden, blocked.Code, "profil juga tertutup")
			assert.Contains(t, blocked.Body.String(), "PASSWORD_CHANGE_REQUIRED")
			super := call(superID, models.RoleSuperadmin, http.MethodPatch, "/users/me", `{"location":"Bandung"}`)
			assert.Equal(t, http.StatusOK, super.Code)
			assert.Contains(t, super.Body.String(), `"password_expires_at":null`, "hanya co_admin yang punya masa berlaku")

			w := call(coID, models.RoleCoAdmin, http.MethodPatch, "/users/me/password", `{"current_password":"password-undangan","new_password":"password-undangan"}`)
			assert.Equal(t, http.StatusUnprocessableEntity, w.Code, "password lama tidak boleh dipakai lagi")
			w = call(coID, models.RoleCoAdmin, http.MethodPatch, "/users/me/password", `{"current_password":"password-undangan","new_password":"password-baru-1"}`)
			require.Equal(t, http.StatusOK, w.Code, w.Body.String())
			assert.Equal(t, http.StatusOK, call(coID, models.RoleCoAdmin, http.MethodGet, "/admin/users", "").Code)
			assert.Equal(t, http.StatusOK, call(coID, models.RoleCoAdmin, http.MethodPatch, "/users/me", `{"location":"Bandung"}`).Code)
			assert.Contains(t, call(coID, models.RoleCoAdmin, http.MethodGet, "/users/me", "").Body.String(), `"password_expires_at":"2`)

			u = store.byID[coID]
			u.KYCStatus = nil
			store.byID[coID] = u
			assert.Contains(t, call(coID, models.RoleCoAdmin, http.MethodGet, "/admin/users", "").Body.String(), "KYC_REQUIRED")
		})
	}
}

func TestRuteIdentitasDijagaRole(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	IdentityRoutes(r, services.NewIdentity(services.IdentityConfig{}, nil, nil, nil, nil), secret, openGate)
	for _, tc := range []struct {
		name, method, path, auth, body string
		want                           int
	}{
		{"KYC tanpa login", http.MethodPost, "/kyc/submit", "", `{}`, http.StatusUnauthorized},
		{"superadmin tidak perlu KYC", http.MethodPost, "/kyc/submit", bearer(t, superID, models.RoleSuperadmin), `{}`, http.StatusForbidden},
		{"antrean untuk customer", http.MethodGet, "/admin/kyc", bearer(t, custID, models.RoleCustomer), "", http.StatusForbidden},
		{"antrean untuk spaceowner", http.MethodGet, "/admin/kyc", bearer(t, custID, models.RoleSpaceowner), "", http.StatusForbidden},
		{"foto tanpa login", http.MethodGet, "/kyc/files/x.jpg", "", "", http.StatusUnauthorized},
		{"rekening untuk admin", http.MethodPost, "/bank-accounts/link", bearer(t, superID, models.RoleSuperadmin), `{}`, http.StatusForbidden},
		{"kanal tidak dikenal", http.MethodPost, "/auth/otp/send", bearer(t, custID, models.RoleCustomer), `{"channel":"sms"}`, http.StatusBadRequest},
		{"kode bukan 6 digit", http.MethodPost, "/auth/otp/verify", bearer(t, custID, models.RoleCustomer), `{"channel":"email","code":"12a"}`, http.StatusUnprocessableEntity},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/api/v1"+tc.path, strings.NewReader(tc.body))
			if tc.auth != "" {
				req.Header.Set("Authorization", tc.auth)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			assert.Equal(t, tc.want, w.Code, w.Body.String())
		})
	}
}

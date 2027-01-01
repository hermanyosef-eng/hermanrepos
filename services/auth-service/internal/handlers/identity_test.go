package handlers

import (
	"fmt"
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
	"lockinspace/auth-service/internal/security"
	"lockinspace/auth-service/internal/services"
	"lockinspace/auth-service/internal/storage"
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
			auth, err := services.NewAuth(config.Config{JWTSecret: secret}, store, nil, nil)
			require.NoError(t, err)
			r := gin.New()
			Routes(r, auth, secret, "http://app")
			InboxRoutes(r, services.NewInbox(nil, nil, nil, nil, nil), secret, auth.AdminGate)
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

// kycStore hanya perlu mengenali pengirimnya: data yang salah sudah ditolak sebelum disimpan.
type kycStore struct {
	services.IdentityStore
	users accounts
}

func (s kycStore) ByID(ctx context.Context, id string) (models.User, error) { return s.users.ByID(ctx, id) }

func TestKYCSalahFormatDijawab400(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := kycStore{users: accounts{byID: map[string]models.User{custID: {ID: custID, Role: models.RoleCustomer, IsActive: true}}}}
	files, err := storage.NewLocal(t.TempDir())
	require.NoError(t, err)
	r := gin.New()
	IdentityRoutes(r, services.NewIdentity(services.IdentityConfig{Files: files, Keys: security.Keys{File: make([]byte, 32), Pepper: []byte("pepper-uji")}}, store, nil, nil, nil), secret, openGate)
	phones := map[string]string{"ID": "0812 3456 7890", "AU": "0412 345 678", "JP": "090-1234-5678"}
	submit := func(country, doc, number string) *httptest.ResponseRecorder {
		body := fmt.Sprintf(`{"phone":%q,"country":%q,"document_type":%q,"id_number":%q,"id_document":"a.png","selfie_with_id":"b.png","photo_360":["c.png","d.png","e.png"]}`, phones[country], country, doc, number)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/kyc/submit", strings.NewReader(body))
		req.Header.Set("Authorization", bearer(t, custID, models.RoleCustomer))
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	for _, tc := range [][3]string{
		{"ID", "KTP", "320101010190000"},
		{"JP", "MY_NUMBER", "12345678901"},
		{"AU", "DRIVER_LICENSE", "12345"},
		{"AU", "PASSPORT", "PA12345678"},
		{"ID", "MY_NUMBER", "123456789012"},
		{"US", "PASSPORT", "A1234567"},
	} {
		w := submit(tc[0], tc[1], tc[2])
		assert.Equal(t, http.StatusBadRequest, w.Code, "%v", tc)
		assert.Contains(t, w.Body.String(), "VALIDATION")
	}
	// Nomor yang benar lolos pemeriksaan format, lalu berhenti di pemeriksaan foto karena filenya tidak ada.
	for _, tc := range [][3]string{{"ID", "KTP", "3201010101900001"}, {"JP", "MY_NUMBER", "123456789012"}, {"AU", "DRIVER_LICENSE", "12345678"}, {"AU", "PASSPORT", "PA1234567"}} {
		assert.Contains(t, submit(tc[0], tc[1], tc[2]).Body.String(), "KYC_FILE_NOT_FOUND", "%v", tc)
	}
	// Akun Jepang tidak bisa memakai nomor +62, dan akun Indonesia tidak bisa mengirim dokumen Jepang.
	account := func(country string) {
		store.users.byID[custID] = models.User{ID: custID, Role: models.RoleCustomer, IsActive: true, RegisteredCountry: &country}
	}
	account("JP")
	phones["JP"] = "+62 812 3456 7890"
	w := submit("JP", "MY_NUMBER", "123456789012")
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Nomor telepon harus diawali +81 sesuai negara akun")
	account("ID")
	w = submit("JP", "MY_NUMBER", "123456789012")
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Negara dokumen harus sama dengan negara akun")
}

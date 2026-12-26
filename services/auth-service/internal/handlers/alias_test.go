package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/auth-service/internal/config"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/services"
)

// aliasStore menyimpan perubahan nama saja.
type aliasStore struct{ accounts }

func (s aliasStore) Update(_ context.Context, id string, in models.AdminUserInput) (models.User, error) {
	u := s.byID[id]
	if in.Name != nil {
		u.FullName = *in.Name
	}
	if in.CustomerDisplayName != nil {
		u.CustomerDisplayName = in.CustomerDisplayName
	}
	if in.OwnerDisplayName != nil {
		u.OwnerDisplayName = in.OwnerDisplayName
	}
	s.byID[id] = u
	return u, nil
}

func TestNamaAsliTerkunciSetelahKYC(t *testing.T) {
	gin.SetMode(gin.TestMode)
	verified, pending := models.KYCVerified, models.KYCPending
	for _, tc := range []struct {
		name, kyc, actor, role, path, body string
		want                               int
		wantName, wantAlias                string
	}{
		{"alias tetap bisa diubah", verified, custID, models.RoleCustomer, "/profile", `{"customer_display_name":"Andi Drum","owner_display_name":"Studio Senja"}`, 200, "Andi Saputra", "Andi Drum"},
		{"nama asli terkunci", verified, custID, models.RoleCustomer, "/profile", `{"name":"Orang Lain","customer_display_name":"Andi Drum"}`, 403, "Andi Saputra", ""},
		{"rute lama ikut terkunci", verified, custID, models.RoleCustomer, "/users/me", `{"name":"Orang Lain"}`, 403, "Andi Saputra", ""},
		{"nama asli yang sama diterima", verified, custID, models.RoleCustomer, "/users/me", `{"name":" Andi Saputra ","customer_display_name":"Andi Drum"}`, 200, "Andi Saputra", "Andi Drum"},
		{"belum terverifikasi", pending, custID, models.RoleCustomer, "/profile", `{"name":"Andi Saputro"}`, 200, "Andi Saputro", ""},
		{"admin boleh memperbaiki nama asli", verified, superID, models.RoleSuperadmin, "/admin/users/" + custID, `{"name":"Andi Saputro"}`, 200, "Andi Saputro", ""},
		{"tag HTML ditolak", verified, custID, models.RoleCustomer, "/profile", `{"customer_display_name":"<b>Andi</b>"}`, 422, "Andi Saputra", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := aliasStore{accounts{byID: map[string]models.User{
				superID: {ID: superID, Role: models.RoleSuperadmin, IsActive: true},
				custID:  {ID: custID, FullName: "Andi Saputra", Role: models.RoleCustomer, IsActive: true, KYCStatus: &tc.kyc},
			}}}
			auth, err := services.NewAuth(config.Config{JWTSecret: secret}, store, nil, nil)
			require.NoError(t, err)
			r := gin.New()
			Routes(r, auth, secret, "http://app")
			req := httptest.NewRequest(http.MethodPatch, "/api/v1"+tc.path, strings.NewReader(tc.body))
			req.Header.Set("Authorization", bearer(t, tc.actor, tc.role))
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			assert.Equal(t, tc.want, w.Code, w.Body.String())
			if tc.want == http.StatusForbidden {
				assert.Contains(t, w.Body.String(), "NAME_LOCKED")
			}
			got := store.byID[custID]
			assert.Equal(t, tc.wantName, got.FullName)
			if tc.wantAlias == "" {
				assert.Nil(t, got.CustomerDisplayName)
			} else {
				assert.Equal(t, tc.wantAlias, *got.CustomerDisplayName)
			}
		})
	}
}

package handlers

import (
	"context"
	"encoding/json"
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

// brandStore hanya menerima perubahan lewat UpdateBrand; Update (yang bisa mengganti phone dan email) membuat test panik.
type brandStore struct{ accounts }

func (s brandStore) UpdateBrand(_ context.Context, id string, in models.BrandInput) (models.User, error) {
	u := s.byID[id]
	for _, f := range []struct{ from, to **string }{
		{&in.OwnerDisplayName, &u.OwnerDisplayName}, {&in.OwnerContactPhone, &u.OwnerContactPhone}, {&in.OwnerContactEmail, &u.OwnerContactEmail},
	} {
		if *f.from != nil {
			*f.to = *f.from
		}
	}
	s.byID[id] = u
	return u, nil
}

func TestProfilBrand(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const phone, email = "+6281100000001", "raka@pribadi.test"
	for _, tc := range []struct {
		name, body string
		owner      bool
		want       int
		wantPhone  string
		wantEmail  string
	}{
		{"kontak lengkap", `{"owner_contact_phone":"0812-3456-7801","owner_contact_email":" Halo@Kemang.test "}`, true, 200, "+6281234567801", "halo@kemang.test"},
		{"telepon kantor", `{"owner_contact_phone":"(021) 555-0101"}`, true, 200, "+62215550101", ""},
		{"nomor negara lain", `{"owner_contact_phone":"+61 2 5550 1234"}`, true, 200, "+61255501234", ""},
		{"data pribadi di body diabaikan", `{"phone":"0899999999","email":"lain@test.id","name":"Lain","owner_contact_email":"halo@kemang.test"}`, true, 200, "", "halo@kemang.test"},
		{"email tanpa domain", `{"owner_contact_email":"halo@"}`, true, 400, "", ""},
		{"email dengan nama", `{"owner_contact_email":"Halo <halo@kemang.test>"}`, true, 400, "", ""},
		{"email terlalu panjang", `{"owner_contact_email":"` + strings.Repeat("a", 145) + `@b.test"}`, true, 400, "", ""},
		{"telepon berisi huruf", `{"owner_contact_phone":"0812abc4567"}`, true, 400, "", ""},
		{"telepon tanpa awalan", `{"owner_contact_phone":"5550101"}`, true, 400, "", ""},
		{"skrip di telepon", `{"owner_contact_phone":"javascript:alert(1)"}`, true, 400, "", ""},
		{"bukan space owner", `{"owner_contact_email":"halo@kemang.test"}`, false, 403, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, country := phone, "ID"
			store := brandStore{accounts{byID: map[string]models.User{custID: {ID: custID, FullName: "Raka Pratama", Email: email, Phone: &p,
				Role: models.RoleCustomer, IsActive: true, IsSpaceowner: tc.owner, RegisteredCountry: &country}}}}
			auth, err := services.NewAuth(config.Config{JWTSecret: secret}, store, nil, nil)
			require.NoError(t, err)
			r := gin.New()
			Routes(r, auth, secret, "http://app")
			req := httptest.NewRequest(http.MethodPatch, "/api/v1/owner/profile", strings.NewReader(tc.body))
			req.Header.Set("Authorization", bearer(t, custID, models.RoleCustomer))
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			require.Equal(t, tc.want, w.Code, w.Body.String())
			u := store.byID[custID]
			value := func(s *string) string {
				if s == nil {
					return ""
				}
				return *s
			}
			assert.Equal(t, tc.wantPhone, value(u.OwnerContactPhone))
			assert.Equal(t, tc.wantEmail, value(u.OwnerContactEmail))
			assert.Equal(t, phone, *u.Phone, "nomor pribadi tidak berubah")
			assert.Equal(t, email, u.Email, "email pribadi tidak berubah")
			assert.Equal(t, "Raka Pratama", u.FullName)
		})
	}
}

// Ringkasan untuk service lain hanya memuat kontak brand, dan kosong untuk akun nonaktif.
func TestRingkasanTanpaKontakPribadi(t *testing.T) {
	phone, brand, mail := "+6281100000001", "+6281234567801", "halo@kemang.test"
	u := models.User{ID: custID, FullName: "Raka", Email: "raka@pribadi.test", Phone: &phone, OwnerContactPhone: &brand, OwnerContactEmail: &mail, IsActive: true}
	raw, err := json.Marshal(u.Summary())
	require.NoError(t, err)
	assert.Contains(t, string(raw), `"contact_phone":"+6281234567801","contact_email":"halo@kemang.test"`)
	assert.NotContains(t, string(raw), phone)
	assert.NotContains(t, string(raw), "pribadi.test")

	u.IsActive = false
	assert.Empty(t, u.Summary().ContactPhone)
	assert.Empty(t, u.Summary().ContactEmail)
	// Tanpa kontak brand, kontak pribadi tidak dipakai sebagai pengganti.
	assert.Empty(t, models.User{Phone: &phone, Email: "raka@pribadi.test", IsActive: true}.Summary().ContactPhone)
}

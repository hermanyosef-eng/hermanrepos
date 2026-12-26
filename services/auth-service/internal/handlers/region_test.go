package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/auth-service/internal/config"
	"lockinspace/auth-service/internal/models"
)

const frontend = "../../../../frontend/"

// Isi endpoint dibandingkan dengan file yang juga dipakai test frontend, jadi kedua sisi selalu membaca bentuk yang sama.
// Setelah sengaja mengubah aturan wilayah: UPDATE_GOLDEN=1 go test ./internal/handlers -run TestConfigPublic
func TestConfigPublic(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct{ country, mode, file string }{
		{"ID", config.ModeRegional, "src/lib/region-default.json"},
		{"AU", config.ModeRegional, "tests/fixtures/region-AU.json"},
		{"JP", config.ModeRegional, "tests/fixtures/region-JP.json"},
		{"ID", config.ModeGlobal, "tests/fixtures/region-global.json"},
	} {
		t.Run(tc.country+" "+tc.mode, func(t *testing.T) {
			t.Setenv("APP_COUNTRY", tc.country)
			t.Setenv("APP_DEPLOYMENT_MODE", tc.mode)
			region, err := config.LoadRegion()
			require.NoError(t, err)
			r := gin.New()
			ConfigRoutes(r, region, "whatsapp")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/config/public", nil))
			require.Equal(t, http.StatusOK, w.Code)
			var body struct {
				Success bool
				Data    json.RawMessage
			}
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
			assert.True(t, body.Success)

			if os.Getenv("UPDATE_GOLDEN") != "" {
				var out bytes.Buffer
				require.NoError(t, json.Indent(&out, body.Data, "", "  "))
				require.NoError(t, os.WriteFile(frontend+tc.file, append(out.Bytes(), '\n'), 0o644))
			}
			want, err := os.ReadFile(frontend + tc.file)
			require.NoError(t, err)
			assert.JSONEq(t, string(want), string(body.Data))
		})
	}
}

func TestConfigPublicPerNegara(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for country, want := range map[string]struct {
		currency, prefix, locale string
		documents, address       []string
	}{
		"ID": {"IDR", "+62", "id", []string{"KTP", "PASSPORT"},
			[]string{"province_state", "regency_district", "subdistrict", "address", "postal_code", "po_box"}},
		"AU": {"AUD", "+61", "en", []string{"DRIVER_LICENSE", "PASSPORT", "PHOTO_ID"},
			[]string{"province_state", "regency_district", "address", "postal_code", "po_box"}},
		"JP": {"JPY", "+81", "ja", []string{"MY_NUMBER", "DRIVER_LICENSE", "RESIDENCE_CARD", "PASSPORT"},
			[]string{"province_state", "regency_district", "address", "postal_code", "po_box"}},
	} {
		t.Run(country, func(t *testing.T) {
			t.Setenv("APP_COUNTRY", country)
			region, err := config.LoadRegion()
			require.NoError(t, err)
			r := gin.New()
			ConfigRoutes(r, region, "")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/config/public", nil))
			var body struct{ Data PublicConfig }
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
			assert.Equal(t, config.Region{Country: country, Currency: want.currency, PhonePrefix: want.prefix, DefaultLocale: want.locale, Mode: "regional"}, body.Data.Region)
			require.Len(t, body.Data.Countries, 1, "mode regional hanya melayani satu negara")
			var documents, address []string
			for _, d := range body.Data.Countries[0].Documents {
				documents = append(documents, d.Type)
			}
			for _, f := range body.Data.Countries[0].Address.Fields {
				address = append(address, f.Name)
			}
			assert.Equal(t, want.documents, documents)
			assert.Equal(t, want.address, address)
		})
	}
}

// Instance Australia tidak menerima akun, nomor, atau dokumen negara lain.
func TestModeRegionalMengunciNegara(t *testing.T) {
	before := models.HomeCountry()
	models.UseRegion(config.Region{Country: "AU", Mode: config.ModeRegional})
	t.Cleanup(func() { models.UseRegion(config.Region{Country: before, Mode: config.ModeGlobal}) })

	in := models.RegisterInput{FullName: "Sam Lee", Email: "sam@test.local", Password: "rahasia-uji-123", Role: "PROVIDER", OwnerDisplayName: "Studio Sam"}
	assert.Empty(t, in.Normalize())
	assert.Equal(t, "AU", in.RegisteredCountry, "tanpa registered_country memakai negara deployment")
	in.RegisteredCountry, in.Role = "ID", "PROVIDER"
	assert.Equal(t, []string{"Negara akun harus AU"}, in.Normalize())

	_, problem := models.NormalizePhone("ID", "0812 3456 7890")
	assert.NotEmpty(t, problem)
	phone, problem := models.NormalizePhone("AU", "0412 345 678")
	assert.Empty(t, problem)
	assert.Equal(t, "+61412345678", phone)

	kyc := models.KYCInput{Country: "ID", DocumentType: "KTP", IDNumber: "3201010101900001", IDDocument: "a", SelfieWithID: "b", Photo360: []string{"c", "d", "e"}}
	assert.Equal(t, []string{"Negara dokumen harus AU"}, kyc.Normalize())
	kyc.Country, kyc.DocumentType, kyc.IDNumber = "AU", "PHOTO_ID", "12345678"
	assert.Empty(t, kyc.Normalize())

	assert.Empty(t, models.CheckAccountNumber("AU", "AU_CBA", "06200012345678"))
	assert.Equal(t, "Nomor rekening harus 11 sampai 16 digit", models.CheckAccountNumber("AU", "AU_CBA", "12345678"))
}

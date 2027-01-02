package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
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
	"lockinspace/auth-service/internal/storage"
)

func (s accounts) AddCapabilities(_ context.Context, id string, _ []string, in models.SpaceownerInput) (models.User, error) {
	u := s.byID[id]
	u.IsSpaceowner, u.OwnerDisplayName = true, &in.OwnerDisplayName
	s.byID[id] = u
	return u, nil
}

func (s accounts) SetAvatar(_ context.Context, id string, url *string) (*string, error) {
	u := s.byID[id]
	old := u.AvatarURL
	u.AvatarURL = url
	s.byID[id] = u
	return old, nil
}

func memberRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	phone, pending, country := "081234567890", models.KYCPending, "ID"
	store := accounts{byID: map[string]models.User{
		superID: {ID: superID, Role: models.RoleSuperadmin, IsActive: true, IsSpaceowner: true},
		custID:  {ID: custID, Role: models.RoleCustomer, IsActive: true, IsVerified: true, Phone: &phone, PhoneVerified: true, KYCStatus: &pending, KYCCountry: &country, RegisteredCountry: &country},
	}}
	files, err := storage.NewLocal(t.TempDir())
	require.NoError(t, err)
	auth, err := services.NewAuth(config.Config{JWTSecret: secret, PublicAPIURL: "http://api"}, store, nil, files)
	require.NoError(t, err)
	r := gin.New()
	Routes(r, auth, secret, "http://app")
	return r
}

func do(r http.Handler, method, path, auth, contentType string, body *bytes.Buffer) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/api/v1/users/me"+path, body)
	req.Header.Set("Authorization", auth)
	req.Header.Set("Content-Type", contentType)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestRuteBecomeSpaceowner(t *testing.T) {
	r := memberRouter(t)
	post := func(auth, body string) *httptest.ResponseRecorder {
		return do(r, http.MethodPost, "/become-spaceowner", auth, "application/json", bytes.NewBufferString(body))
	}
	full := `{"owner_display_name":"Studio Raka","location":"Bandung","phone":"081234567890"}`
	cust := bearer(t, custID, models.RoleCustomer)

	assert.Equal(t, http.StatusUnauthorized, post("", full).Code)
	assert.Equal(t, http.StatusForbidden, post(bearer(t, superID, models.RoleSuperadmin), full).Code)
	w := post(cust, `{}`)
	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	assert.Contains(t, w.Body.String(), "Nama host harus 2 sampai 100 karakter")

	w = post(cust, full)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var out struct{ Data services.Session }
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out))
	assert.True(t, out.Data.User.IsSpaceowner)
	assert.Equal(t, models.RoleCustomer, out.Data.User.Role)
	assert.NotEmpty(t, out.Data.AccessToken)
}

func TestRuteAvatar(t *testing.T) {
	r := memberRouter(t)
	upload := func(auth, field, name string, content []byte) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		form := multipart.NewWriter(&buf)
		part, err := form.CreateFormFile(field, name)
		require.NoError(t, err)
		_, _ = part.Write(content)
		require.NoError(t, form.Close())
		return do(r, http.MethodPost, "/avatar", auth, form.FormDataContentType(), &buf)
	}
	avatar := func(auth string) *string {
		var out struct{ Data models.Profile }
		require.NoError(t, json.Unmarshal(do(r, http.MethodGet, "", auth, "", &bytes.Buffer{}).Body.Bytes(), &out))
		return out.Data.AvatarURL
	}
	png := append([]byte("\x89PNG\x0D\x0A\x1A\x0A"), make([]byte, 100)...)
	cust := bearer(t, custID, models.RoleCustomer)

	assert.Equal(t, http.StatusUnauthorized, upload("", "file", "a.png", png).Code)
	assert.Equal(t, http.StatusBadRequest, upload(cust, "foto", "a.png", png).Code)
	assert.Equal(t, http.StatusUnsupportedMediaType, upload(cust, "file", "a.png", []byte("bukan gambar")).Code)
	assert.Equal(t, http.StatusRequestEntityTooLarge, upload(cust, "file", "a.png", append(png, make([]byte, services.MaxAvatarBytes)...)).Code)
	assert.Nil(t, avatar(cust))

	w := upload(cust, "file", "a.png", png)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.NotNil(t, avatar(cust))
	assert.True(t, strings.HasPrefix(*avatar(cust), "http://api/media/avatar"))

	assert.Equal(t, http.StatusOK, do(r, http.MethodDelete, "/avatar", cust, "", &bytes.Buffer{}).Code)
	assert.Nil(t, avatar(cust))
}

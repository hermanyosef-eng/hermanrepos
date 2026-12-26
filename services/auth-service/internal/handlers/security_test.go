package handlers

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/auth-service/internal/middleware"
	"lockinspace/auth-service/internal/models"
)

// Skrip di halaman tidak boleh bisa membaca token: browser hanya menerimanya lewat cookie HttpOnly.
func TestSesiBrowserLewatCookieHttpOnly(t *testing.T) {
	r := memberRouter(t)
	become := func(origin string) (*httptest.ResponseRecorder, map[string]any) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/users/me/become-spaceowner",
			strings.NewReader(`{"owner_display_name":"Studio Raka","location":"Bandung","phone":"081234567890"}`))
		req.Header.Set("Authorization", bearer(t, custID, models.RoleCustomer))
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var out struct{ Data map[string]any }
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out))
		return w, out.Data
	}

	w, data := become("http://app")
	assert.NotContains(t, data, "access_token")
	assert.NotContains(t, data, "refresh_token")
	cookies := w.Result().Cookies()
	require.Len(t, cookies, 1)
	assert.Equal(t, tokenCookie, cookies[0].Name)
	assert.NotEmpty(t, cookies[0].Value)
	assert.True(t, cookies[0].HttpOnly)
	assert.Equal(t, http.SameSiteLaxMode, cookies[0].SameSite)

	_, data = become("")
	assert.NotEmpty(t, data["access_token"], "klien tanpa browser tetap menerima token di body")
}

func TestInternalUsersButuhTokenService(t *testing.T) {
	r := memberRouter(t)
	get := func(token string) int {
		req := httptest.NewRequest(http.MethodGet, "/internal/users?ids=bukan-uuid", nil)
		req.Header.Set(middleware.InternalHeader, token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Code
	}
	assert.Equal(t, http.StatusUnauthorized, get(""))
	assert.Equal(t, http.StatusUnauthorized, get("salah"))
	assert.Equal(t, http.StatusBadRequest, get(middleware.InternalToken(secret)), "lolos pemeriksaan, lalu ids ditolak")
}

func TestAvatarPalsuDitolak(t *testing.T) {
	r := memberRouter(t)
	for name, content := range map[string]string{
		"teks.jpg":   "ini bukan gambar",
		"svg.jpg":    `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`,
		"svg.png":    `<?xml version="1.0"?><svg onload="alert(1)"/>`,
		"halaman.webp": `<!doctype html><script>alert(1)</script>`,
		"asli.svg":   "\x89PNG\x0D\x0A\x1A\x0A",
	} {
		var buf bytes.Buffer
		form := multipart.NewWriter(&buf)
		part, err := form.CreateFormFile("file", name)
		require.NoError(t, err)
		_, _ = part.Write([]byte(content))
		require.NoError(t, form.Close())
		w := do(r, http.MethodPost, "/avatar", bearer(t, custID, models.RoleCustomer), form.FormDataContentType(), &buf)
		assert.Equal(t, http.StatusUnsupportedMediaType, w.Code, name)
	}
}

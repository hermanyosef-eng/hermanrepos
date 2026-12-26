package handlers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/repository"
	"lockinspace/space-service/internal/services"
)

const pageSecret = "secret-khusus-unit-test-32-karakter"

// memPages menyimpan halaman di memori dengan kunci "slug/locale".
type memPages map[string]models.AdminPage

func (m memPages) SitePages(context.Context) ([]models.AdminPage, error) {
	var out []models.AdminPage
	for _, p := range m {
		out = append(out, p)
	}
	return out, nil
}

func (m memPages) SitePage(_ context.Context, slug, locale string) (models.AdminPage, error) {
	if p, ok := m[slug+"/"+locale]; ok {
		return p, nil
	}
	return models.AdminPage{}, repository.ErrNotFound
}

func (m memPages) SaveSitePage(_ context.Context, slug, userID string, in models.PageInput) (models.AdminPage, error) {
	p := models.AdminPage{SitePage: models.SitePage{Slug: slug, Locale: in.Locale, Title: in.Title, Content: in.Content}, UpdatedBy: &userID}
	m[slug+"/"+in.Locale] = p
	return p, nil
}

func pageServer(t *testing.T) (memPages, func(method, path, role, body string) *httptest.ResponseRecorder) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	auth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"data":[{"id":"u-superadmin","name":"Sari"}]}`)
	}))
	t.Cleanup(auth.Close)
	store, r := memPages{}, gin.New()
	PageRoutes(r, services.NewPages(store, services.NewOwners(auth.URL, "")), pageSecret)
	return store, func(method, path, role, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
		if role != "" {
			token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
				"sub": "u-" + role, "role": role, "typ": "access", "is_spaceowner": role != "customer", "exp": time.Now().Add(time.Hour).Unix(),
			}).SignedString([]byte(pageSecret))
			require.NoError(t, err)
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
}

const pageBody = `{"locale":"id","title":" Tanya Jawab ","content":"# Refund\n\n**Tiga** hari"}`

func TestHanyaAdminMengubahHalaman(t *testing.T) {
	for role, want := range map[string]int{
		"":           http.StatusUnauthorized,
		"customer":   http.StatusForbidden,
		"spaceowner": http.StatusForbidden, // termasuk yang tokennya membawa is_spaceowner
		"superadmin": http.StatusOK,
		"co_admin":   http.StatusOK,
	} {
		t.Run("role "+role, func(t *testing.T) {
			store, call := pageServer(t)
			w := call(http.MethodPut, "/admin/pages/privacy", role, pageBody)
			assert.Equal(t, want, w.Code, w.Body.String())
			assert.Equal(t, want, call(http.MethodGet, "/admin/pages", role, "").Code)
			if want != http.StatusOK {
				assert.Empty(t, store)
				return
			}
			saved := store["privacy/id"]
			assert.Equal(t, "Tanya Jawab", saved.Title)
			assert.Equal(t, "u-"+role, *saved.UpdatedBy, "updated_by berasal dari JWT")
		})
	}
}

func TestIsianHalaman(t *testing.T) {
	store, call := pageServer(t)
	for body, want := range map[string]int{
		`{"locale":"es","title":"A","content":"B"}`: http.StatusUnprocessableEntity,
		`{"locale":"id","title":" ","content":"B"}`: http.StatusUnprocessableEntity,
		`{"locale":"id","title":"A","content":" "}`: http.StatusUnprocessableEntity,
		`{"locale":"id","title":"` + strings.Repeat("a", 201) + `","content":"B"}`: http.StatusUnprocessableEntity,
		`bukan json`: http.StatusBadRequest,
	} {
		assert.Equal(t, want, call(http.MethodPut, "/admin/pages/privacy", "superadmin", body).Code, body)
	}
	assert.Equal(t, http.StatusNotFound, call(http.MethodPut, "/admin/pages/faqs", "superadmin", pageBody).Code)
	assert.Empty(t, store)
}

func TestHalamanPublik(t *testing.T) {
	_, call := pageServer(t)
	xss := `{"locale":"id","title":"FAQ","content":"# Refund\n\n<script>alert(1)</script><img src=x onerror=alert(1)>\n\n[klik](javascript:alert(1)) **aman**"}`
	require.Equal(t, http.StatusOK, call(http.MethodPut, "/admin/pages/privacy", "superadmin", xss).Code)

	w := call(http.MethodGet, "/pages/privacy", "", "")
	require.Equal(t, http.StatusOK, w.Code)
	var out struct{ Data map[string]any }
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out))
	html := out.Data["html"].(string)
	assert.Contains(t, html, "<h2>Refund</h2>")
	assert.Contains(t, html, "<strong>aman</strong>")
	for _, bad := range []string{"<script", "onerror", "javascript:"} {
		assert.NotContains(t, html, bad)
	}
	assert.NotContains(t, out.Data, "updated_by", "identitas admin tidak bocor ke publik")
	assert.Equal(t, http.StatusNotFound, call(http.MethodGet, "/pages/lain", "", "").Code)

	assert.Contains(t, call(http.MethodGet, "/admin/pages", "co_admin", "").Body.String(), `"updated_by_name":"Sari"`)
}

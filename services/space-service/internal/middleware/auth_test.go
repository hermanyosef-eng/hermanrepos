package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const secret = "secret-khusus-unit-test-32-karakter"

func token(t *testing.T, key, role, typ string, exp time.Duration) string {
	t.Helper()
	return sign(t, key, jwt.MapClaims{"sub": "u1", "role": role, "typ": typ, "exp": time.Now().Add(exp).Unix()})
}

func sign(t *testing.T, key string, cl jwt.MapClaims) string {
	t.Helper()
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, cl).SignedString([]byte(key))
	require.NoError(t, err)
	return "Bearer " + s
}

// Rute yang dijaga Owner adalah POST /api/v1/spaces, tempat space dibuat.
func TestGuardMembuatSpace(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	var live bool // Space milik admin langsung tayang.
	r.POST("/spaces", Owner(secret), func(c *gin.Context) { live = IsAdmin(c); c.Status(http.StatusCreated) })
	r.GET("/admin", Auth(secret, Admins...), func(c *gin.Context) { c.Status(http.StatusOK) })

	call := func(method, path, auth string) int {
		req := httptest.NewRequest(method, path, nil)
		req.Header.Set("Authorization", auth)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Code
	}
	for _, tc := range []struct {
		role          string
		create, admin int
		live          bool
	}{
		{"superadmin", 201, 200, true},
		{"co_admin", 201, 200, true},
		{"spaceowner", 201, 403, false},
		{"customer", 403, 403, false},
		{"", 403, 403, false},
	} {
		t.Run("role "+tc.role, func(t *testing.T) {
			live = false
			auth := token(t, secret, tc.role, "access", time.Hour)
			assert.Equal(t, tc.create, call(http.MethodPost, "/spaces", auth))
			assert.Equal(t, tc.live, live)
			assert.Equal(t, tc.admin, call(http.MethodGet, "/admin", auth))
		})
	}
	t.Run("customer yang mengaktifkan mode space owner", func(t *testing.T) {
		live = false
		auth := sign(t, secret, jwt.MapClaims{"sub": "u1", "role": "customer", "typ": "access", "is_spaceowner": true, "exp": time.Now().Add(time.Hour).Unix()})
		assert.Equal(t, http.StatusCreated, call(http.MethodPost, "/spaces", auth))
		assert.False(t, live, "space-nya tetap menunggu persetujuan admin")
		assert.Equal(t, http.StatusForbidden, call(http.MethodGet, "/admin", auth))
	})
	for name, auth := range map[string]string{
		"tanpa token":      "",
		"secret lain":      token(t, "secret-lain-yang-juga-32-karakter!!", "superadmin", "access", time.Hour),
		"kedaluwarsa":      token(t, secret, "superadmin", "access", -time.Minute),
		"refresh token":    token(t, secret, "superadmin", "refresh", time.Hour),
		"tanpa kata Bearer": token(t, secret, "superadmin", "access", time.Hour)[7:],
	} {
		t.Run(name, func(t *testing.T) { assert.Equal(t, http.StatusUnauthorized, call(http.MethodPost, "/spaces", auth)) })
	}
}

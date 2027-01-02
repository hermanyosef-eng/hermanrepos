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

func TestKemampuanMitra(t *testing.T) {
	const secret = "secret-khusus-unit-test-32-karakter"
	gin.SetMode(gin.TestMode)
	r := gin.New()
	ok := func(c *gin.Context) { c.Status(http.StatusOK) }
	r.GET("/events", Capability(secret, "events"), ok)
	r.GET("/spaces", Owner(secret), ok)

	for name, tc := range map[string]struct {
		claims         jwt.MapClaims
		events, spaces int
	}{
		"pemandu tanpa space":      {jwt.MapClaims{"role": "customer", "partner_capabilities": []string{"experiences"}}, 403, 403},
		"penyelenggara event":      {jwt.MapClaims{"role": "customer", "partner_capabilities": []string{"events"}}, 200, 403},
		"space owner, space saja":  {jwt.MapClaims{"role": "customer", "is_spaceowner": true, "partner_capabilities": []string{"spaces"}}, 403, 200},
		"token space owner lama":   {jwt.MapClaims{"role": "customer", "is_spaceowner": true}, 200, 200},
		"customer biasa":           {jwt.MapClaims{"role": "customer"}, 403, 403},
		"admin tanpa klaim mitra":  {jwt.MapClaims{"role": "superadmin"}, 200, 200},
	} {
		tc.claims["typ"], tc.claims["sub"], tc.claims["exp"] = "access", "u1", time.Now().Add(time.Hour).Unix()
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, tc.claims).SignedString([]byte(secret))
		require.NoError(t, err)
		for path, want := range map[string]int{"/events": tc.events, "/spaces": tc.spaces} {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			req.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			assert.Equal(t, want, w.Code, name+" "+path)
		}
	}
}

package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

func TestPINMilikSendiriDanBelumKedaluwarsa(t *testing.T) {
	gin.SetMode(gin.TestMode)
	token := func(secret, typ, sub string, ttl time.Duration) string {
		s, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": sub, "typ": typ, "role": "customer", "exp": time.Now().Add(ttl).Unix()}).SignedString([]byte(secret))
		return s
	}
	r := gin.New()
	r.POST("/", Auth("s"), PIN("s"), func(c *gin.Context) { c.Status(http.StatusNoContent) })
	for name, tc := range map[string]struct {
		pin  string
		want int
	}{
		"benar":            {token("s", "pin", "ada", time.Minute), http.StatusNoContent},
		"tanpa token":      {"", http.StatusForbidden},
		"kedaluwarsa":      {token("s", "pin", "ada", -time.Minute), http.StatusForbidden},
		"milik orang lain": {token("s", "pin", "budi", time.Minute), http.StatusForbidden},
		"access token":     {token("s", "access", "ada", time.Minute), http.StatusForbidden},
		"secret lain":      {token("x", "pin", "ada", time.Minute), http.StatusForbidden},
	} {
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		req.Header.Set("Authorization", "Bearer "+token("s", "access", "ada", time.Minute))
		req.Header.Set(PINHeader, tc.pin)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, tc.want, w.Code, name)
	}
}

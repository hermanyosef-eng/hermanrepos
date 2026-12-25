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

	"lockinspace/booking-service/internal/models"
)

// Customer yang mengaktifkan mode space owner membuka dashboard owner dan tetap bisa booking.
func TestGuardBookingDanOwner(t *testing.T) {
	const secret = "secret-khusus-unit-test-32-karakter"
	gin.SetMode(gin.TestMode)
	r := gin.New()
	ok := func(c *gin.Context) { c.Status(http.StatusOK) }
	r.POST("/bookings", Auth(secret, models.RoleCustomer), ok)
	r.GET("/owner", Owner(secret), ok)

	for _, tc := range []struct {
		name, role     string
		claim          bool
		booking, owner int
	}{
		{"customer", "customer", false, 200, 403},
		{"customer yang juga space owner", "customer", true, 200, 200},
		{"spaceowner dengan token lama", "spaceowner", false, 403, 200},
		{"superadmin", "superadmin", true, 403, 200},
		{"co_admin", "co_admin", true, 403, 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
				"sub": "u1", "role": tc.role, "typ": "access", "is_spaceowner": tc.claim, "exp": time.Now().Add(time.Hour).Unix(),
			}).SignedString([]byte(secret))
			require.NoError(t, err)
			for want, req := range map[*int]*http.Request{
				&tc.booking: httptest.NewRequest(http.MethodPost, "/bookings", nil),
				&tc.owner:   httptest.NewRequest(http.MethodGet, "/owner", nil),
			} {
				req.Header.Set("Authorization", "Bearer "+s)
				w := httptest.NewRecorder()
				r.ServeHTTP(w, req)
				assert.Equal(t, *want, w.Code, req.URL.Path)
			}
		})
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/owner", nil))
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

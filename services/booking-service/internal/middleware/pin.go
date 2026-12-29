package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"lockinspace/booking-service/internal/response"
)

// PINHeader membawa token dari POST /pin/verify di auth-service.
const PINHeader = "X-PIN-Token"

// PIN mewajibkan bukti bahwa user yang login baru saja memasukkan PIN transaksinya. Dipasang setelah pengecekan login.
func PIN(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var cl struct {
			Type string `json:"typ"`
			jwt.RegisteredClaims
		}
		_, err := jwt.ParseWithClaims(c.GetHeader(PINHeader), &cl, func(*jwt.Token) (any, error) { return []byte(secret), nil },
			jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
		if err != nil || cl.Type != "pin" || cl.Subject == "" || cl.Subject != UserID(c) {
			response.Fail(c, http.StatusForbidden, "PIN_REQUIRED", "Masukkan PIN transaksi untuk melanjutkan")
			return
		}
		c.Next()
	}
}

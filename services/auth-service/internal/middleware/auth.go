// Package middleware berisi validasi JWT dan RBAC.
package middleware

import (
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"lockinspace/auth-service/internal/response"
)

const (
	userIDKey = "user_id"
	roleKey   = "role"
)

type claims struct {
	Role string `json:"role"`
	Type string `json:"typ"`
	jwt.RegisteredClaims
}

// Auth mewajibkan access token yang valid. Jika roles diisi, role user harus salah satunya.
func Auth(secret string, roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		var cl claims
		_, err := jwt.ParseWithClaims(raw, &cl, func(*jwt.Token) (any, error) { return []byte(secret), nil },
			jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
		// Refresh token dan token verifikasi email tidak boleh dipakai sebagai access token.
		if !ok || err != nil || cl.Type != "access" || cl.Subject == "" {
			response.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Silakan login terlebih dahulu")
			return
		}
		if len(roles) > 0 && !slices.Contains(roles, cl.Role) {
			response.Fail(c, http.StatusForbidden, "FORBIDDEN", "Akun kamu tidak punya akses ke fitur ini")
			return
		}
		c.Set(userIDKey, cl.Subject)
		c.Set(roleKey, cl.Role)
		c.Next()
	}
}

// Optional menerima request tanpa token sebagai tamu, dengan UserID dan Role kosong. Token yang dikirim tetap harus sah,
// supaya user yang sesinya habis tidak diam-diam dianggap tamu.
func Optional(auth gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetHeader("Authorization") != "" {
			auth(c)
		}
	}
}

func UserID(c *gin.Context) string { return c.GetString(userIDKey) }

func Role(c *gin.Context) string { return c.GetString(roleKey) }

// Package middleware berisi validasi JWT dan RBAC.
package middleware

import (
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"lockinspace/space-service/internal/logger"
	"lockinspace/space-service/internal/response"
)

const (
	userIDKey = "user_id"
	roleKey   = "role"
)

// Role yang boleh mengelola landing page dan memoderasi space.
var Admins = []string{"superadmin", "co_admin"}

// Role yang selalu boleh memiliki space. Admin termasuk, supaya pengelola situs bisa menyewakan space sendiri.
var owners = append([]string{"spaceowner"}, Admins...)

type claims struct {
	Role string `json:"role"`
	Type string `json:"typ"`
	// Diisi auth-service untuk akun yang boleh menyewakan space, apa pun role-nya.
	IsSpaceowner bool `json:"is_spaceowner"`
	// Kemampuan mitra. Token yang terbit sebelum klaim ini ada tidak memuatnya.
	Capabilities []string `json:"partner_capabilities"`
	jwt.RegisteredClaims
}

// Auth mewajibkan access token yang valid. Jika roles diisi, role user harus salah satunya.
func Auth(secret string, roles ...string) gin.HandlerFunc {
	return guard(secret, func(cl claims) bool { return len(roles) == 0 || slices.Contains(roles, cl.Role) })
}

// Owner menjaga fitur menyewakan space: butuh kemampuan "spaces". Admin selalu boleh.
func Owner(secret string) gin.HandlerFunc { return Capability(secret, "spaces") }

// Partner untuk hal yang dipakai semua jenis mitra, misalnya unggah foto event atau experience.
func Partner(secret string) gin.HandlerFunc {
	return Capability(secret, "spaces", "events", "experiences")
}

// Capability meloloskan akun yang punya salah satu kemampuan yang disebut.
func Capability(secret string, any ...string) gin.HandlerFunc {
	return guard(secret, func(cl claims) bool {
		if slices.Contains(owners, cl.Role) {
			return true
		}
		if cl.Capabilities == nil { // token lama: space owner boleh semuanya, sama seperti sebelumnya
			return cl.IsSpaceowner
		}
		return slices.ContainsFunc(any, func(c string) bool { return slices.Contains(cl.Capabilities, c) })
	})
}

// HiddenAdmin menjawab 404 untuk siapa pun selain superadmin dan co_admin, supaya fiturnya tidak ketahuan ada.
func HiddenAdmin(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		cl, ok := parse(secret, c.GetHeader("Authorization"))
		if !ok || !slices.Contains(Admins, cl.Role) {
			response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Endpoint tidak ditemukan")
			return
		}
		identify(c, cl)
	}
}

func guard(secret string, allowed func(claims) bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		cl, ok := parse(secret, c.GetHeader("Authorization"))
		if !ok {
			response.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Silakan login terlebih dahulu")
			return
		}
		if !allowed(cl) {
			response.Fail(c, http.StatusForbidden, "FORBIDDEN", "Akun kamu tidak punya akses ke fitur ini")
			return
		}
		identify(c, cl)
		c.Next()
	}
}

// OptionalAuth mengenali user yang sudah login tanpa mewajibkannya.
func OptionalAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if cl, ok := parse(secret, c.GetHeader("Authorization")); ok {
			c.Set(userIDKey, cl.Subject)
		}
	}
}

func parse(secret, header string) (cl claims, ok bool) {
	raw, ok := strings.CutPrefix(header, "Bearer ")
	if !ok {
		return cl, false
	}
	_, err := jwt.ParseWithClaims(raw, &cl, func(*jwt.Token) (any, error) { return []byte(secret), nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	// Refresh token dan token verifikasi email tidak boleh dipakai sebagai access token.
	return cl, err == nil && cl.Type == "access" && cl.Subject != ""
}

func identify(c *gin.Context, cl claims) {
	c.Set(userIDKey, cl.Subject)
	c.Set(roleKey, cl.Role)
	logger.SetUser(c.Writer, cl.Subject)
}

func UserID(c *gin.Context) string { return c.GetString(userIDKey) }

func IsAdmin(c *gin.Context) bool { return slices.Contains(Admins, c.GetString(roleKey)) }

// Package middleware berisi validasi JWT dan RBAC.
package middleware

import (
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"lockinspace/booking-service/internal/logger"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/response"
)

const (
	userIDKey = "user_id"
	roleKey   = "role"
)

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

// Owner menjaga fitur pemilik space, termasuk untuk customer yang mengaktifkan mode space owner.
func Owner(secret string) gin.HandlerFunc {
	return guard(secret, func(cl claims) bool { return cl.IsSpaceowner || slices.Contains(models.Owners, cl.Role) })
}

// Capability menjaga fitur hosting: akun harus punya salah satu kemampuan yang disebut. Admin selalu boleh.
func Capability(secret string, any ...string) gin.HandlerFunc {
	return guard(secret, func(cl claims) bool {
		if slices.Contains(models.Admins, cl.Role) {
			return true
		}
		if cl.Capabilities == nil { // token lama: space owner boleh semuanya, sama seperti sebelumnya
			return cl.IsSpaceowner || slices.Contains(models.Owners, cl.Role)
		}
		return slices.ContainsFunc(any, func(c string) bool { return slices.Contains(cl.Capabilities, c) })
	})
}

// HiddenAdmin menjawab 404 untuk siapa pun selain superadmin dan co_admin, supaya fiturnya tidak ketahuan ada.
func HiddenAdmin(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		cl, ok := parse(secret, c.GetHeader("Authorization"))
		if !ok || !slices.Contains(models.Admins, cl.Role) {
			response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Endpoint tidak ditemukan")
			return
		}
		identify(c, cl)
	}
}

// parse: refresh token dan token verifikasi email tidak boleh dipakai sebagai access token.
func parse(secret, header string) (cl claims, ok bool) {
	raw, bearer := strings.CutPrefix(header, "Bearer ")
	_, err := jwt.ParseWithClaims(raw, &cl, func(*jwt.Token) (any, error) { return []byte(secret), nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	return cl, bearer && err == nil && cl.Type == "access" && cl.Subject != ""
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

func identify(c *gin.Context, cl claims) {
	c.Set(userIDKey, cl.Subject)
	c.Set(roleKey, cl.Role)
	logger.SetUser(c.Writer, cl.Subject)
}

func UserID(c *gin.Context) string { return c.GetString(userIDKey) }

func Role(c *gin.Context) string { return c.GetString(roleKey) }

// Subject mengembalikan ID user dari access token yang valid, atau kosong. Untuk rute publik yang memberi lebih kepada pemiliknya.
func Subject(secret, header string) string {
	if cl, ok := parse(secret, header); ok {
		return cl.Subject
	}
	return ""
}

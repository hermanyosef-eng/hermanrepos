// Package middleware berisi validasi JWT dan RBAC.
package middleware

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"lockinspace/inbox-service/internal/logger"
	"lockinspace/inbox-service/internal/models"
	"lockinspace/inbox-service/internal/response"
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
		cl, ok := parse(secret, c.GetHeader("Authorization"))
		if !ok {
			response.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Silakan login terlebih dahulu")
			return
		}
		if len(roles) > 0 && !slices.Contains(roles, cl.Role) {
			response.Fail(c, http.StatusForbidden, "FORBIDDEN", "Akun kamu tidak punya akses ke fitur ini")
			return
		}
		c.Set(userIDKey, cl.Subject)
		c.Set(roleKey, cl.Role)
		logger.SetUser(c.Writer, cl.Subject)
	}
}

// parse: refresh token dan token verifikasi email tidak boleh dipakai sebagai access token.
func parse(secret, header string) (cl claims, ok bool) {
	raw, bearer := strings.CutPrefix(header, "Bearer ")
	_, err := jwt.ParseWithClaims(raw, &cl, func(*jwt.Token) (any, error) { return []byte(secret), nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	return cl, bearer && err == nil && cl.Type == "access" && cl.Subject != ""
}

// Gate mengembalikan kode alasan admin belum boleh memakai area admin, atau kosong.
type Gate func(ctx context.Context, userID string) (code string, err error)

var gateMessages = map[string]string{
	models.GatePassword: "Ganti password dulu sebelum memakai halaman admin",
	models.GateKYC:      "Lengkapi verifikasi identitas dulu sebelum memakai halaman admin",
}

// Admin menerima superadmin, dan co_admin yang password serta KYC-nya beres.
func Admin(secret string, gate Gate) gin.HandlerFunc {
	return gated(Auth(secret, models.RoleSuperadmin, models.RoleCoAdmin), gate)
}

// HiddenAdmin sama dengan Admin, tapi menjawab 404 untuk siapa pun selain superadmin dan co_admin, supaya fiturnya tidak ketahuan ada.
func HiddenAdmin(secret string, gate Gate) gin.HandlerFunc {
	admin := Admin(secret, gate)
	return func(c *gin.Context) {
		if cl, ok := parse(secret, c.GetHeader("Authorization")); !ok || cl.Role != models.RoleSuperadmin && cl.Role != models.RoleCoAdmin {
			response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Endpoint tidak ditemukan")
			return
		}
		admin(c)
	}
}

// Member menerima semua role. co_admin tetap harus menyelesaikan kewajibannya dulu, sama seperti di area admin.
func Member(secret string, gate Gate) gin.HandlerFunc { return gated(Auth(secret), gate) }

func gated(auth gin.HandlerFunc, gate Gate) gin.HandlerFunc {
	return func(c *gin.Context) {
		if auth(c); c.IsAborted() || Role(c) != models.RoleCoAdmin {
			return
		}
		code, err := gate(c, UserID(c))
		if err != nil {
			response.Internal(c, err)
		} else if code != "" {
			response.Fail(c, http.StatusForbidden, code, gateMessages[code])
		}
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

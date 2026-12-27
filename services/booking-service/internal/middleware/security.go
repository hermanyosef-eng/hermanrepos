package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"lockinspace/booking-service/internal/response"
)

// InternalHeader membuktikan bahwa pemanggil /internal/* adalah service LockinSpace, bukan container lain di jaringan yang sama.
const InternalHeader = "X-Internal-Token"

// InternalToken diturunkan dari JWT_SECRET, yang dimiliki ketiga service.
func InternalToken(secret string) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte("lockinspace-internal"))
	return hex.EncodeToString(m.Sum(nil))
}

func Internal(secret string) gin.HandlerFunc {
	want := []byte(InternalToken(secret))
	return func(c *gin.Context) {
		if !hmac.Equal([]byte(c.GetHeader(InternalHeader)), want) {
			response.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Endpoint ini hanya untuk service internal")
		}
	}
}

// MaxJSONBytes sama dengan batas di api-gateway.
const MaxJSONBytes = 1 << 20

// LimitBody membatasi body API publik, walaupun service dipanggil tanpa lewat api-gateway. Endpoint upload (uploads, pola
// rute gin) punya batas sendiri.
func LimitBody(uploads ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !strings.HasPrefix(c.FullPath(), "/api/") {
			return
		}
		for _, path := range uploads {
			if c.FullPath() == path {
				return
			}
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxJSONBytes)
	}
}

// Route memberi tahu api-gateway pola rute yang dipakai, supaya metrik per endpoint tidak terpecah per ID. Gateway membuang header ini.
func Route(c *gin.Context) {
	if strings.HasPrefix(c.FullPath(), "/api/") {
		c.Header("X-Route", c.FullPath())
	}
}

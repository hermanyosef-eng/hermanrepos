package middleware

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

func TestCacheKatalog(t *testing.T) {
	gin.SetMode(gin.TestMode)
	server := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: server.Addr()})
	r := gin.New()
	r.Use(CatalogCache(rdb))
	calls := 0
	r.GET("/api/v1/spaces", func(c *gin.Context) {
		calls++
		c.Header("X-Total-Count", "7")
		c.JSON(http.StatusOK, gin.H{"n": calls})
	})
	r.PATCH("/api/v1/spaces/:id", func(c *gin.Context) { c.Status(http.StatusOK) })

	call := func(method, path, auth string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	get := func(path string) string { return call(http.MethodGet, path, "").Body.String() }

	assert.Equal(t, `{"n":1}`, get("/api/v1/spaces"))
	hit := call(http.MethodGet, "/api/v1/spaces", "")
	assert.Equal(t, `{"n":1}`, hit.Body.String())
	assert.Equal(t, "7", hit.Header().Get("X-Total-Count"))
	assert.Equal(t, "HIT", hit.Header().Get("X-Cache"))

	assert.Equal(t, `{"n":2}`, get("/api/v1/spaces?page=2"), "filter lain dihitung sendiri")
	assert.Equal(t, `{"n":3}`, get("/api/v1/spaces?date=2027-01-01"), "pencarian per tanggal tidak disimpan")
	assert.Equal(t, `{"n":4}`, call(http.MethodGet, "/api/v1/spaces", "Bearer x").Body.String())

	call(http.MethodPatch, "/api/v1/spaces/1", "")
	assert.Equal(t, `{"n":5}`, get("/api/v1/spaces"), "perubahan data membatalkan cache")

	server.Close()
	assert.Equal(t, `{"n":`+strconv.Itoa(6)+`}`, get("/api/v1/spaces"), "Redis mati tidak menggagalkan halaman")
}

package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"lockinspace/space-service/internal/geoip"
)

const (
	catalogTTL     = time.Minute // batas basi untuk perubahan yang tidak lewat service ini
	catalogGen     = "space:catalog:gen"
	cacheTimeout   = 200 * time.Millisecond
	maxCachedBytes = 512 << 10
)

// Halaman publik yang membentuk /explore.
var cachedRoutes = []string{"/api/v1/spaces", "/api/v1/categories", "/api/v1/cities", "/api/v1/banners/active"}

type cached struct {
	Header map[string]string `json:"header"`
	Body   []byte            `json:"body"`
}

var cachedHeaders = []string{"Content-Type", "Cache-Control", "X-Total-Count"}

type recorder struct {
	gin.ResponseWriter
	body bytes.Buffer
}

func (w *recorder) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func (w *recorder) WriteString(s string) (int, error) {
	w.body.WriteString(s)
	return w.ResponseWriter.WriteString(s)
}

// CatalogCache menyimpan jawaban katalog publik di Redis, dan menganggap semuanya basi setiap ada data yang diubah
// lewat service ini. Redis yang mati hanya membuat halaman dihitung ulang. Pasang setelah middleware geoip.
func CatalogCache(rdb redis.UniversalClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			c.Next()
			// Hitungan "dilihat" terlalu sering dan tidak mengubah isi katalog.
			if c.Writer.Status() < http.StatusMultipleChoices && !strings.HasSuffix(c.FullPath(), "/views") {
				ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), cacheTimeout)
				defer cancel()
				if err := rdb.Incr(ctx, catalogGen).Err(); err != nil {
					slog.Warn("cache katalog tidak bisa dibatalkan", "err", err)
				}
			}
			return
		}
		query := c.Request.URL.Query()
		// Pencarian per tanggal mengikuti booking, yang tidak diketahui service ini. Yang login tidak disimpan.
		if c.Request.Method != http.MethodGet || !slices.Contains(cachedRoutes, c.FullPath()) || query.Has("date") || c.GetHeader("Authorization") != "" {
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), cacheTimeout)
		defer cancel()
		gen, err := rdb.Get(ctx, catalogGen).Int64()
		if err != nil && err != redis.Nil {
			return
		}
		key := "space:catalog:" + strconv.FormatInt(gen, 10) + ":" + geoip.Country(c) + ":" + c.GetHeader("Accept-Language") + ":" + c.FullPath() + "?" + query.Encode()
		var hit cached
		if raw, err := rdb.Get(ctx, key).Bytes(); err == nil && json.Unmarshal(raw, &hit) == nil {
			for name, value := range hit.Header {
				c.Header(name, value)
			}
			c.Header("X-Cache", "HIT")
			c.Data(http.StatusOK, hit.Header["Content-Type"], hit.Body)
			c.Abort()
			return
		}
		rec := &recorder{ResponseWriter: c.Writer}
		c.Writer = rec
		c.Next()
		if rec.Status() != http.StatusOK || rec.body.Len() > maxCachedBytes {
			return
		}
		out := cached{Header: map[string]string{}, Body: rec.body.Bytes()}
		for _, name := range cachedHeaders {
			if v := rec.Header().Get(name); v != "" {
				out.Header[name] = v
			}
		}
		if raw, err := json.Marshal(out); err == nil {
			save, done := context.WithTimeout(context.WithoutCancel(c.Request.Context()), cacheTimeout)
			defer done()
			_ = rdb.Set(save, key, raw, catalogTTL).Err()
		}
	}
}

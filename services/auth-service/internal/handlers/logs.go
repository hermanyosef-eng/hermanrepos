package handlers

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"lockinspace/auth-service/internal/middleware"
	"lockinspace/auth-service/internal/response"
	"lockinspace/auth-service/internal/services"
)

const (
	defaultLogs = 100
	maxLogs     = 500
	maxLogQuery = 100
)

// LogRoutes hanya membaca. Method lain dijawab 405, dan selain admin mendapat 404 apa pun method-nya.
// timezone menentukan awal dan akhir hari untuk filter date.
func LogRoutes(r *gin.Engine, logs *services.Logs, timezone, secret string, gate middleware.Gate) {
	r.Any("/api/v1/admin/logs", middleware.HiddenAdmin(secret, gate), func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		if c.Request.Method != http.MethodGet {
			c.Header("Allow", http.MethodGet)
			response.Fail(c, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Log sistem hanya bisa dibaca")
			return
		}
		f, problem := logFilter(c, timezone)
		if problem != "" {
			response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", problem)
			return
		}
		lines, err := logs.Find(f)
		if err != nil {
			response.Internal(c, err)
			return
		}
		response.OK(c, http.StatusOK, "OK", lines)
	})
}

func logFilter(c *gin.Context, timezone string) (f services.LogFilter, problem string) {
	f = services.LogFilter{Level: strings.ToUpper(c.DefaultQuery("level", "ERROR")), Query: strings.TrimSpace(c.Query("q")), Limit: defaultLogs}
	if f.Level == "ALL" {
		f.Level = ""
	} else if !slices.Contains([]string{"ERROR", "WARN", "INFO"}, f.Level) {
		return f, "level harus ALL, ERROR, WARN, atau INFO"
	}
	if s := c.DefaultQuery("service", "all"); s != "all" {
		if !slices.Contains(services.LogServices, s) {
			return f, "service harus all, " + strings.Join(services.LogServices, ", ")
		}
		f.Service = s
	}
	if utf8.RuneCountInString(f.Query) > maxLogQuery {
		return f, "q maksimal 100 karakter"
	}
	if raw := c.Query("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return f, "limit harus bilangan bulat positif"
		}
		f.Limit = min(n, maxLogs)
	}
	if raw := c.Query("date"); raw != "" {
		zone, err := time.LoadLocation(timezone)
		if err != nil {
			zone = time.UTC
		}
		if f.From, err = time.ParseInLocation(time.DateOnly, raw, zone); err != nil {
			return f, "date harus berformat YYYY-MM-DD"
		}
		f.To = f.From.AddDate(0, 0, 1)
	}
	return f, ""
}

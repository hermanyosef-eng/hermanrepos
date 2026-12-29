package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"lockinspace/auth-service/internal/middleware"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/response"
)

// HistoryActors memberi nama untuk ID pelaku di riwayat dari ketiga service. Hanya admin; user lain dijawab 404.
func HistoryActors(r gin.IRouter, pool *pgxpool.Pool, login gin.HandlerFunc) {
	r.GET("/api/v1/history/account/actors", login, func(c *gin.Context) {
		if !models.IsAdmin(middleware.Role(c)) {
			response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Endpoint tidak ditemukan")
			return
		}
		ids := strings.Split(c.Query("ids"), ",")
		if len(ids) > historyPageSize {
			response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "ids terlalu banyak")
			return
		}
		names := map[string]string{}
		var id, name string
		rows, err := pool.Query(c, `SELECT id::text, full_name FROM users WHERE id::text = ANY($1)`, ids)
		if err == nil {
			_, err = pgx.ForEachRow(rows, []any{&id, &name}, func() error { names[id] = name; return nil })
		}
		if err != nil {
			response.Internal(c, err)
			return
		}
		response.OK(c, http.StatusOK, "OK", names)
	})
}

package handlers

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/response"
)

const historyPageSize = 20

type change struct {
	ID        int64           `json:"id"`
	Entity    string          `json:"entity"`
	RowID     string          `json:"row_id"`
	Action    string          `json:"action"`
	ActorID   string          `json:"actor_id"`
	ActorRole string          `json:"actor_role"`
	Changes   json.RawMessage `json:"changes"`
	CreatedAt time.Time       `json:"created_at"`
}

// History memasang GET /api/v1/history/booking: admin melihat semua, user lain hanya riwayat miliknya.
// Tidak ada rute untuk mengubah atau menghapusnya, dan database juga menolaknya.
func History(r gin.IRouter, pool *pgxpool.Pool, login gin.HandlerFunc) {
	r.GET("/api/v1/history/booking", login, func(c *gin.Context) {
		page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
		if err != nil || page < 1 || page > 1_000_000 {
			response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "page harus bilangan bulat positif")
			return
		}
		admin := slices.Contains(models.Admins, c.GetString("role"))
		const where = ` FROM change_history WHERE $1 OR owners @> ARRAY[$2::text]`
		var total int
		if err := pool.QueryRow(c, `SELECT count(*)`+where, admin, middleware.UserID(c)).Scan(&total); err != nil {
			response.Internal(c, err)
			return
		}
		rows, err := pool.Query(c, `SELECT id, entity, row_id, action, actor_id, actor_role, changes, created_at`+where+
			` ORDER BY id DESC LIMIT $3 OFFSET $4`, admin, middleware.UserID(c), historyPageSize, (page-1)*historyPageSize)
		if err != nil {
			response.Internal(c, err)
			return
		}
		list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[change])
		if err != nil {
			response.Internal(c, err)
			return
		}
		c.Header("X-Total-Count", strconv.Itoa(total))
		response.OK(c, http.StatusOK, "OK", list)
	})
}

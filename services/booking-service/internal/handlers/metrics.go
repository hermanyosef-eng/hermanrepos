package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"lockinspace/booking-service/internal/metrics"
	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/response"
)

// MetricsRoutes melaporkan kondisi service ini ke api-gateway, yang menampilkannya di /admin/metrics.
func MetricsRoutes(r *gin.Engine, pool *pgxpool.Pool, jwtSecret string) {
	r.GET("/internal/metrics", middleware.Internal(jwtSecret), func(c *gin.Context) {
		response.OK(c, http.StatusOK, "OK", metrics.Report{Runtime: metrics.ReadRuntime(), DB: checkDB(c, pool)})
	})
}

func checkDB(ctx context.Context, pool *pgxpool.Pool) *metrics.DB {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	start, status := time.Now(), metrics.StatusOK
	if err := pool.Ping(ctx); err != nil {
		status = metrics.StatusDown
	}
	ping, s := metrics.MS(time.Since(start)), pool.Stat()
	return &metrics.DB{Status: status, PingMS: ping, Open: s.TotalConns(), InUse: s.AcquiredConns(), Idle: s.IdleConns(), Max: s.MaxConns()}
}

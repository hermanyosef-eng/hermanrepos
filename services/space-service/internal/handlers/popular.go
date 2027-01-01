package handlers

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"lockinspace/space-service/internal/geoip"
	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/repository"
	"lockinspace/space-service/internal/services"
)

const popularLimit = 6

// PopularRoutes: space paling banyak dibooking dan dilihat untuk halaman depan.
func PopularRoutes(r *gin.Engine, repo *repository.Repo, bookings *services.Bookings) {
	r.GET("/api/v1/highlights/popular", func(c *gin.Context) {
		country := geoip.Country(c)
		booked := []models.Space{}
		// Tanpa booking-service halaman depan tetap tampil, hanya bagian ini yang kosong.
		ids, err := bookings.Popular(c)
		if err == nil && len(ids) > 0 {
			booked, err = repo.InOrder(c, country, ids, popularLimit)
		}
		if err != nil {
			slog.Warn("space terlaris tidak bisa dimuat", "err", err)
		}
		visited, err := repo.MostViewed(c, country, popularLimit)
		public(booked)
		public(visited)
		reply(c, http.StatusOK, "OK", gin.H{"booked": booked, "visited": visited}, err)
	})
}

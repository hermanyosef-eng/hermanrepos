// Package handlers memetakan HTTP ke space-service.
package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"lockinspace/space-service/internal/middleware"
	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/repository"
	"lockinspace/space-service/internal/response"
	"lockinspace/space-service/internal/services"
)

type Handler struct {
	repo    *repository.Repo
	avail   *services.Availability
	uploads *services.Uploads
	owners  *services.Owners
	secret  string
}

func Routes(r *gin.Engine, repo *repository.Repo, avail *services.Availability, uploads *services.Uploads, owners *services.Owners, jwtSecret string) {
	h := &Handler{repo, avail, uploads, owners, jwtSecret}
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "space-service"})
	})
	// Dipakai service lain; tidak diteruskan api-gateway.
	internal := r.Group("/internal", middleware.Internal(jwtSecret))
	internal.GET("/spaces/:id", validID, h.internalSpace)
	internal.GET("/space-summaries", h.summaries)
	internal.PUT("/users/:id/status", validID, h.setUserStatus)

	v1 := r.Group("/api/v1")
	v1.GET("/categories", h.categories)
	v1.GET("/cities", h.cities)
	v1.GET("/spaces", h.search)
	v1.GET("/spaces/:slug", h.detail)
	v1.POST("/spaces/:slug/views", middleware.OptionalAuth(jwtSecret), h.addView)
	v1.POST("/spaces", middleware.Owner(jwtSecret), h.createSpace)
	v1.PATCH("/spaces/:id", middleware.Owner(jwtSecret), validID, h.patchSpace)
	v1.GET("/landing/tiles", h.tiles(false))
	v1.GET("/highlights", h.highlights(false))
	v1.GET("/media/:name", h.serveMedia)

	provider := v1.Group("/provider", middleware.Owner(jwtSecret))
	provider.GET("/spaces", h.mySpaces)
	provider.POST("/spaces", h.createSpace)
	provider.PUT("/spaces/:id", validID, h.updateSpace)
	provider.PUT("/spaces/:id/operating-hours", validID, h.updateHours)
	provider.PUT("/spaces/:id/location", validID, h.updateLocation(false))
	provider.PUT("/spaces/:id/media", validID, h.updateMedia(false))
	provider.POST("/media", h.uploadMedia)

	admin := v1.Group("/admin", middleware.Auth(jwtSecret, middleware.Admins...))
	admin.GET("/spaces", h.adminSpaces)
	admin.PATCH("/spaces/:id", validID, h.moderate)
	admin.PUT("/spaces/:id/location", validID, h.updateLocation(true))
	admin.PUT("/spaces/:id/media", validID, h.updateMedia(true))
	admin.GET("/landing-tiles", h.tiles(true))
	admin.PUT("/landing-tiles", h.saveTile)
	admin.DELETE("/landing-tiles/:id", validID, h.remove(repo.DeleteTile))
	admin.GET("/highlights", h.highlights(true))
	admin.POST("/highlights", h.createHighlight)
	admin.PUT("/highlights/:id", validID, h.updateHighlight)
	admin.DELETE("/highlights/:id", validID, h.remove(repo.DeleteHighlight))
}

func validID(c *gin.Context) {
	if !models.IsUUID(c.Param("id")) {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Data tidak ditemukan")
	}
}

func bind(c *gin.Context, v any) bool {
	if err := c.ShouldBindJSON(v); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid")
		return false
	}
	return true
}

func invalid(c *gin.Context, errs []string) bool {
	if len(errs) > 0 {
		response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "Data belum memenuhi syarat", errs...)
		return true
	}
	return false
}

// reply mengirim data, atau menerjemahkan error repository ke status HTTP.
func reply(c *gin.Context, status int, msg string, data any, err error) {
	switch {
	case err == nil:
		response.OK(c, status, msg, data)
	case errors.Is(err, repository.ErrNotFound):
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Data tidak ditemukan")
	case errors.Is(err, repository.ErrReference):
		response.Fail(c, http.StatusUnprocessableEntity, "INVALID_REFERENCE", "Kategori atau space yang dipilih tidak ada")
	case errors.Is(err, repository.ErrDuplicate):
		response.Fail(c, http.StatusConflict, "DUPLICATE", "Data sudah ada")
	default:
		response.Internal(c, err)
	}
}

func (h *Handler) remove(del func(context.Context, string) error) gin.HandlerFunc {
	return func(c *gin.Context) { reply(c, http.StatusOK, "Dihapus", nil, del(c, c.Param("id"))) }
}

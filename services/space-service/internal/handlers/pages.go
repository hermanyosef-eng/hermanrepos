package handlers

import (
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"

	"lockinspace/space-service/internal/middleware"
	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/response"
	"lockinspace/space-service/internal/services"
)

type pageHandler struct{ pages *services.Pages }

// PageRoutes memasang halaman situs: baca untuk publik, ubah hanya untuk superadmin dan co_admin.
func PageRoutes(r *gin.Engine, pages *services.Pages, jwtSecret string) {
	h := &pageHandler{pages}
	r.GET("/api/v1/pages/:slug", validPage, h.public)

	admin := r.Group("/api/v1/admin/pages", middleware.Auth(jwtSecret, middleware.Admins...))
	admin.GET("", h.all)
	admin.PUT("/:slug", validPage, h.save)
}

func validPage(c *gin.Context) {
	if !slices.Contains(models.PageSlugs, c.Param("slug")) {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Data tidak ditemukan")
	}
}

func (h *pageHandler) public(c *gin.Context) {
	p, err := h.pages.Public(c, c.Param("slug"), c.DefaultQuery("locale", "id"))
	reply(c, http.StatusOK, "OK", p, err)
}

func (h *pageHandler) all(c *gin.Context) {
	list, err := h.pages.All(c)
	reply(c, http.StatusOK, "OK", list, err)
}

func (h *pageHandler) save(c *gin.Context) {
	var in models.PageInput
	if !bind(c, &in) || invalid(c, in.Validate()) {
		return
	}
	p, err := h.pages.Save(c, c.Param("slug"), middleware.UserID(c), in)
	reply(c, http.StatusOK, "Perubahan disimpan", p, err)
}

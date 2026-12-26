package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"lockinspace/space-service/internal/geoip"
	"lockinspace/space-service/internal/models"
)

func (h *Handler) tiles(admin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		list, err := h.repo.Tiles(c, geoip.Country(c), admin)
		reply(c, http.StatusOK, "OK", list, err)
	}
}

func (h *Handler) saveTile(c *gin.Context) {
	in := models.LandingTile{ColSpan: 1, RowSpan: 1, IsVisible: true}
	if !bind(c, &in) || invalid(c, in.Validate()) {
		return
	}
	id, err := h.repo.SaveTile(c, in)
	reply(c, http.StatusOK, "Tile disimpan", gin.H{"id": id}, err)
}

func (h *Handler) highlights(admin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		list, err := h.repo.Highlights(c, admin)
		reply(c, http.StatusOK, "OK", list, err)
	}
}

func (h *Handler) createHighlight(c *gin.Context) {
	var in models.Highlight
	if !bind(c, &in) || invalid(c, in.Validate()) {
		return
	}
	id, err := h.repo.CreateHighlight(c, in)
	reply(c, http.StatusCreated, "Highlight dibuat", gin.H{"id": id}, err)
}

func (h *Handler) updateHighlight(c *gin.Context) {
	var in models.Highlight
	if !bind(c, &in) || invalid(c, in.Validate()) {
		return
	}
	in.ID = c.Param("id")
	reply(c, http.StatusOK, "Highlight disimpan", nil, h.repo.UpdateHighlight(c, in))
}

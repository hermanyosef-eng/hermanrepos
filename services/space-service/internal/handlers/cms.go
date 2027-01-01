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

// Lebih dari tiga yang tampil, karena halaman utama melewati space yang sudah ada di sorotan lain.
const topRated = 9

// highlights berisi space dengan rating tertinggi di negara pengunjung.
func (h *Handler) highlights(c *gin.Context) {
	list, err := h.repo.TopRated(c, geoip.Country(c), topRated)
	public(list)
	reply(c, http.StatusOK, "OK", list, err)
}

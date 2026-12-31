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
)

type AddonStore interface {
	Addons(ctx context.Context, ownerID string) ([]models.Addon, error)
	SaveAddon(ctx context.Context, ownerID, id string, in models.AddonInput) (models.Addon, error)
	AddonLinks(ctx context.Context, spaceID string) ([]models.AddonLink, error)
	SetAddonLinks(ctx context.Context, ownerID, spaceID, currency string, links []models.AddonLink) error
	SpaceAddons(ctx context.Context, spaceID string) ([]models.SpaceAddon, error)
	OwnedBy(ctx context.Context, id, providerID string) (models.Space, error)
	ActiveByID(ctx context.Context, id string) (models.Space, error)
}

type addonHandler struct{ store AddonStore }

// AddonRoutes: katalog add-on owner, tautannya ke space, dan daftar publik per space.
func AddonRoutes(r *gin.Engine, store AddonStore, jwtSecret string) {
	h := &addonHandler{store}
	v1, owner := r.Group("/api/v1"), middleware.Owner(jwtSecret)
	v1.GET("/provider/addons", owner, h.list)
	v1.POST("/provider/addons", owner, h.save)
	v1.PATCH("/provider/addons/:id", owner, validID, h.save)
	v1.GET("/provider/spaces/:id/addons", owner, validID, h.links)
	v1.PUT("/provider/spaces/:id/addons", owner, validID, h.setLinks)
	// Nama parameternya mengikuti /spaces/:slug, tetapi isinya ID space.
	v1.GET("/spaces/:slug/addons", perCountry, spaceID, h.public)
}

func (h *addonHandler) list(c *gin.Context) {
	list, err := h.store.Addons(c, middleware.UserID(c))
	reply(c, http.StatusOK, "OK", list, err)
}

// save membuat item, atau mengubah sebagian isinya kalau ada :id.
func (h *addonHandler) save(c *gin.Context) {
	owner, id := middleware.UserID(c), c.Param("id")
	var in models.AddonInput
	if id != "" {
		list, err := h.store.Addons(c, owner)
		if err != nil {
			response.Internal(c, err)
			return
		}
		found := false
		for _, a := range list {
			if a.ID == id {
				in, found = a.AddonInput, true
			}
		}
		if !found {
			response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Item tidak ditemukan")
			return
		}
	}
	if !bind(c, &in) || invalid(c, in.Validate()) {
		return
	}
	a, err := h.store.SaveAddon(c, owner, id, in)
	if errors.Is(err, repository.ErrAddonLimit) {
		response.Fail(c, http.StatusConflict, "ADDON_LIMIT", "Item katalog sudah 100. Ubah atau pakai lagi yang ada.")
		return
	}
	status := http.StatusOK
	if id == "" {
		status = http.StatusCreated
	}
	reply(c, status, "Item disimpan", a, err)
}

func (h *addonHandler) links(c *gin.Context) {
	if _, err := h.store.OwnedBy(c, c.Param("id"), middleware.UserID(c)); err != nil {
		reply(c, http.StatusOK, "OK", nil, err)
		return
	}
	list, err := h.store.AddonLinks(c, c.Param("id"))
	reply(c, http.StatusOK, "OK", list, err)
}

func (h *addonHandler) setLinks(c *gin.Context) {
	s, err := h.store.OwnedBy(c, c.Param("id"), middleware.UserID(c))
	if err != nil {
		reply(c, http.StatusOK, "OK", nil, err)
		return
	}
	var in struct {
		Items []models.AddonLink `json:"items"`
	}
	if !bind(c, &in) || invalid(c, models.ValidateLinks(in.Items)) {
		return
	}
	for _, l := range in.Items {
		if !models.IsUUID(l.AddonID) {
			response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Payload tidak valid")
			return
		}
	}
	err = h.store.SetAddonLinks(c, middleware.UserID(c), s.ID, s.Currency, in.Items)
	reply(c, http.StatusOK, "Item space disimpan", nil, err)
}

// public tidak menyertakan angka stok.
func (h *addonHandler) public(c *gin.Context) {
	if _, err := h.store.ActiveByID(c, c.Param("id")); err != nil {
		reply(c, http.StatusOK, "OK", nil, err)
		return
	}
	list, err := h.store.SpaceAddons(c, c.Param("id"))
	for i := range list {
		if !list[i].PayAtVenue { // jumlah hanya tampil di daftar menu bayar di lokasi
			list[i].StockQty = nil
		}
	}
	reply(c, http.StatusOK, "OK", list, err)
}

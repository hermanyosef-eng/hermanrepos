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

// CategoryStore menyimpan kategori space. Implementasinya repository.Repo.
type CategoryStore interface {
	Categories(ctx context.Context, f models.CategoryFilter) ([]models.Category, error)
	Category(ctx context.Context, id string) (models.Category, error)
	CreateCategory(ctx context.Context, k models.Category, order *int) (models.Category, error)
	UpdateCategory(ctx context.Context, id string, change func(*models.Category) error) (models.Category, error)
	DeleteCategory(ctx context.Context, id string) error
}

type categoryHandler struct {
	store CategoryStore
}

// CategoryRoutes memasang kategori space: baca untuk publik, kelola hanya untuk superadmin dan co_admin.
func CategoryRoutes(r *gin.Engine, store CategoryStore, jwtSecret string) {
	h := &categoryHandler{store}
	r.GET("/api/v1/categories", h.public)

	admin := r.Group("/api/v1/admin/categories", middleware.HiddenAdmin(jwtSecret))
	admin.GET("", h.all)
	admin.POST("", h.create)
	admin.PATCH("/:id", validID, h.update)
	admin.DELETE("/:id", validID, h.remove)
}

func (h *categoryHandler) public(c *gin.Context) {
	list, err := h.store.Categories(c, models.CategoryFilter{Active: true, Highlighted: c.Query("highlighted") == "true"})
	reply(c, http.StatusOK, "OK", list, err)
}

func (h *categoryHandler) all(c *gin.Context) {
	list, err := h.store.Categories(c, models.CategoryFilter{})
	reply(c, http.StatusOK, "OK", list, err)
}

func (h *categoryHandler) create(c *gin.Context) {
	var in models.CategoryInput
	if !bind(c, &in) {
		return
	}
	k := models.Category{Slug: in.Slug, IsActive: true}
	in.Apply(&k)
	if invalid(c, k.Validate()) {
		return
	}
	k, err := h.store.CreateCategory(c, k, in.DisplayOrder)
	categoryReply(c, http.StatusCreated, "Kategori ditambahkan", k, err)
}

func (h *categoryHandler) update(c *gin.Context) {
	var in models.CategoryInput
	if !bind(c, &in) {
		return
	}
	k, err := h.store.UpdateCategory(c, c.Param("id"), func(k *models.Category) error {
		in.Apply(k)
		if errs := k.Validate(); len(errs) > 0 {
			return invalidInput(errs)
		}
		if k.Slug == models.OtherCategory && !k.IsActive {
			return errOtherCategory
		}
		return nil
	})
	categoryReply(c, http.StatusOK, "Kategori disimpan", k, err)
}

func (h *categoryHandler) remove(c *gin.Context) {
	k, err := h.store.Category(c, c.Param("id"))
	if err == nil && k.Slug == models.OtherCategory {
		err = errOtherCategory
	}
	if err == nil {
		err = h.store.DeleteCategory(c, k.ID)
	}
	categoryReply(c, http.StatusOK, "Kategori dihapus", nil, err)
}

var errOtherCategory = errors.New("kategori Lainnya harus selalu ada")

func categoryReply(c *gin.Context, status int, msg string, data any, err error) {
	var errs invalidInput
	switch {
	case errors.As(err, &errs):
		invalid(c, errs)
	case errors.Is(err, errOtherCategory):
		response.Fail(c, http.StatusConflict, "CATEGORY_REQUIRED", "Kategori Lainnya tidak bisa dihapus atau dinonaktifkan")
	case errors.Is(err, repository.ErrReference):
		response.Fail(c, http.StatusConflict, "CATEGORY_IN_USE", "Kategori ini masih dipakai space atau room. Nonaktifkan saja supaya tidak bisa dipilih lagi.")
	case errors.Is(err, repository.ErrDuplicate):
		response.Fail(c, http.StatusConflict, "CATEGORY_SLUG_TAKEN", "Slug ini sudah dipakai kategori lain")
	default:
		reply(c, status, msg, data, err)
	}
}

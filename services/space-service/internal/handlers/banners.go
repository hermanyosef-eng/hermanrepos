package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"lockinspace/space-service/internal/middleware"
	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/repository"
	"lockinspace/space-service/internal/response"
	"lockinspace/space-service/internal/services"
)

// BannerStore menyimpan banner halaman utama. Implementasinya repository.Repo.
type BannerStore interface {
	ActiveBanners(ctx context.Context, limit int) ([]models.PublicBanner, error)
	Banners(ctx context.Context) ([]models.Banner, error)
	CreateBanner(ctx context.Context, userID string, in models.BannerInput, width, height int) (models.Banner, error)
	UpdateBanner(ctx context.Context, id string, change func(*models.Banner) error) (models.Banner, error)
	DeleteBanner(ctx context.Context, id string) error
}

type bannerHandler struct {
	store   BannerStore
	uploads *services.Uploads
}

// BannerImagePath adalah rute upload, yang batas ukurannya berbeda dari body JSON.
const BannerImagePath = "/api/v1/admin/banners/image"

// BannerRoutes memasang banner halaman utama: baca untuk publik, kelola hanya untuk superadmin dan co_admin.
func BannerRoutes(r *gin.Engine, store BannerStore, uploads *services.Uploads, jwtSecret string) {
	h := &bannerHandler{store, uploads}
	r.GET("/api/v1/banners/active", h.active)

	admin := r.Group("/api/v1/admin/banners", middleware.HiddenAdmin(jwtSecret))
	admin.GET("", h.all)
	admin.POST("", h.create)
	admin.POST("/image", h.upload)
	admin.PATCH("/:id", validID, h.update)
	admin.DELETE("/:id", validID, h.remove)
}

func (h *bannerHandler) active(c *gin.Context) {
	list, err := h.store.ActiveBanners(c, models.MaxActiveBanners)
	reply(c, http.StatusOK, "OK", list, err)
}

func (h *bannerHandler) all(c *gin.Context) {
	list, err := h.store.Banners(c)
	active, now := 0, time.Now()
	for _, b := range list {
		if b.UsesQuota(now) {
			active++
		}
	}
	reply(c, http.StatusOK, "OK", gin.H{"banners": list, "active_count": active, "max_active": models.MaxActiveBanners}, err)
}

func (h *bannerHandler) create(c *gin.Context) {
	in := models.BannerInput{Category: "promo", IsActive: true}
	if !bind(c, &in) || invalid(c, in.Validate()) {
		return
	}
	if !in.ValidSchedule() {
		bannerReply(c, 0, "", nil, errBannerSchedule)
		return
	}
	width, height, err := h.uploads.BannerSize(c, in.ImageURL)
	if err != nil {
		bannerReply(c, 0, "", nil, err)
		return
	}
	b, err := h.store.CreateBanner(c, middleware.UserID(c), in, width, height)
	bannerReply(c, http.StatusCreated, "Banner dibuat", b, err)
}

// invalidInput membawa pelanggaran aturan keluar dari transaksi UpdateBanner, UpdateFAQ, dan UpdateCareer.
type invalidInput []string

func (invalidInput) Error() string { return "data tidak valid" }

var (
	errBannerJSON     = errors.New("JSON banner tidak valid")
	errBannerSchedule = errors.New("jadwal banner tidak valid")
)

func (h *bannerHandler) update(c *gin.Context) {
	// Dibaca sebelum transaksi, supaya koneksi yang lambat tidak menahan admin lain.
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		bannerReply(c, 0, "", nil, errBannerJSON)
		return
	}
	b, err := h.store.UpdateBanner(c, c.Param("id"), func(b *models.Banner) error {
		in := b.Input()
		if err := json.Unmarshal(body, &in); err != nil {
			return errBannerJSON
		}
		if errs := in.Validate(); len(errs) > 0 {
			return invalidInput(errs)
		}
		if !in.ValidSchedule() {
			return errBannerSchedule
		}
		if in.ImageURL != b.ImageURL {
			width, height, err := h.uploads.BannerSize(c, in.ImageURL)
			if err != nil {
				return err
			}
			b.ImageURL, b.ImageWidth, b.ImageHeight = in.ImageURL, width, height
		}
		b.Title, b.Category, b.LinkURL, b.OpenInNewTab = in.Title, in.Category, in.LinkURL, in.OpenInNewTab
		b.IsActive, b.StartsAt, b.EndsAt = in.IsActive, in.StartsAt, in.EndsAt
		if in.DisplayOrder != nil {
			b.DisplayOrder = *in.DisplayOrder
		}
		return nil
	})
	bannerReply(c, http.StatusOK, "Banner disimpan", b, err)
}

func (h *bannerHandler) remove(c *gin.Context) {
	reply(c, http.StatusOK, "Banner dihapus", nil, h.store.DeleteBanner(c, c.Param("id")))
}

func (h *bannerHandler) upload(c *gin.Context) {
	part, ok := filePart(c, services.MaxImageBytes)
	if !ok {
		return
	}
	img, err := h.uploads.SaveBanner(c, part)
	bannerReply(c, http.StatusCreated, "Gambar diunggah", img, err)
}

func bannerReply(c *gin.Context, status int, msg string, data any, err error) {
	var tooLarge *http.MaxBytesError
	var errs invalidInput
	switch {
	case errors.As(err, &errs):
		invalid(c, errs)
	case errors.Is(err, errBannerJSON):
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid")
	case errors.Is(err, errBannerSchedule):
		response.Fail(c, http.StatusBadRequest, "BANNER_SCHEDULE", "Tanggal kedaluwarsa harus setelah waktu mulai tampil")
	case errors.Is(err, services.ErrImageSize):
		response.Fail(c, http.StatusBadRequest, "BANNER_TOO_SMALL", "Ukuran gambar banner minimal 1200 × 400 px")
	case errors.Is(err, services.ErrFileType):
		response.Fail(c, http.StatusUnsupportedMediaType, "BANNER_TYPE", "Gambar banner harus JPG, PNG, atau WebP")
	case errors.Is(err, services.ErrFileSize), errors.As(err, &tooLarge):
		response.Fail(c, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "Ukuran maksimal foto 10 MB dan video 100 MB")
	case errors.Is(err, services.ErrNotUploaded):
		response.Fail(c, http.StatusUnprocessableEntity, "BANNER_IMAGE_REQUIRED", "Upload gambar bannernya dulu")
	case errors.Is(err, repository.ErrBannerLimit):
		response.Fail(c, http.StatusConflict, "BANNER_LIMIT", "Sudah ada 5 banner aktif. Nonaktifkan salah satu dulu.")
	default:
		reply(c, status, msg, data, err)
	}
}

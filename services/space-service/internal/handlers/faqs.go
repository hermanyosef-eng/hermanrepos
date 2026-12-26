package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"lockinspace/space-service/internal/middleware"
	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/response"
	"lockinspace/space-service/internal/services"
)

// FAQStore menyimpan pertanyaan FAQ & Help. Implementasinya repository.Repo.
type FAQStore interface {
	ActiveFAQs(ctx context.Context, f models.FAQFilter) ([]models.FAQ, error)
	FAQs(ctx context.Context, locale string) ([]models.FAQ, error)
	CreateFAQ(ctx context.Context, userID string, in models.FAQInput) (models.FAQ, error)
	UpdateFAQ(ctx context.Context, id, userID string, change func(*models.FAQ) error) (models.FAQ, error)
	DeleteFAQ(ctx context.Context, id string) error
}

type faqHandler struct {
	store   FAQStore
	uploads *services.Uploads
}

// FAQImagePath adalah rute upload, yang batas ukurannya berbeda dari body JSON.
const FAQImagePath = "/api/v1/admin/faqs/image"

const maxFAQSearch = 100

// FAQRoutes memasang FAQ & Help: baca untuk publik, kelola hanya untuk superadmin dan co_admin.
func FAQRoutes(r *gin.Engine, store FAQStore, uploads *services.Uploads, jwtSecret string) {
	h := &faqHandler{store, uploads}
	r.GET("/api/v1/faqs", h.public)

	admin := r.Group("/api/v1/admin/faqs", middleware.HiddenAdmin(jwtSecret))
	admin.GET("", h.all)
	admin.POST("", h.create)
	admin.POST("/image", h.upload)
	admin.PATCH("/:id", validID, h.update)
	admin.DELETE("/:id", validID, h.remove)
}

func (h *faqHandler) public(c *gin.Context) {
	q := c.Query("q")
	if utf8.RuneCountInString(q) > maxFAQSearch {
		invalid(c, []string{"Kata kunci maksimal 100 karakter"})
		return
	}
	list, err := h.store.ActiveFAQs(c, models.FAQFilter{Locale: c.DefaultQuery("locale", "id"), Category: c.Query("category"), Words: strings.Fields(q)})
	if err == nil {
		err = renderFAQs(list)
	}
	out := make([]models.PublicFAQ, len(list))
	for i, f := range list {
		out[i] = f.PublicFAQ
	}
	reply(c, http.StatusOK, "OK", out, err)
}

func (h *faqHandler) all(c *gin.Context) {
	locale := c.DefaultQuery("locale", "id")
	if !slices.Contains(models.Locales, locale) {
		invalid(c, []string{"Bahasa harus en, id, ja, zh, fr, de, atau ar"})
		return
	}
	list, err := h.store.FAQs(c, locale)
	if err == nil {
		err = renderFAQs(list)
	}
	reply(c, http.StatusOK, "OK", list, err)
}

func (h *faqHandler) create(c *gin.Context) {
	in := models.FAQInput{Locale: "id", Category: models.DefaultFAQCategory, IsActive: true}
	if !bind(c, &in) || invalid(c, in.Validate()) {
		return
	}
	if err := h.checkImage(c, in.ImageURL); err != nil {
		faqReply(c, 0, "", models.FAQ{}, err)
		return
	}
	f, err := h.store.CreateFAQ(c, middleware.UserID(c), in)
	faqReply(c, http.StatusCreated, "Pertanyaan ditambahkan", f, err)
}

func (h *faqHandler) update(c *gin.Context) {
	// Dibaca sebelum transaksi, supaya koneksi yang lambat tidak menahan admin lain.
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		faqReply(c, 0, "", models.FAQ{}, errFAQJSON)
		return
	}
	f, err := h.store.UpdateFAQ(c, c.Param("id"), middleware.UserID(c), func(f *models.FAQ) error {
		in := f.Input()
		old := f.ImageURL
		if err := json.Unmarshal(body, &in); err != nil {
			return errFAQJSON
		}
		in.Locale = f.Locale
		if errs := in.Validate(); len(errs) > 0 {
			return invalidInput(errs)
		}
		if in.ImageURL != nil && (old == nil || *in.ImageURL != *old) {
			if err := h.checkImage(c, in.ImageURL); err != nil {
				return err
			}
		}
		f.Category, f.Question, f.Answer, f.ImageURL, f.IsActive = in.Category, in.Question, in.Answer, in.ImageURL, in.IsActive
		if in.DisplayOrder != nil {
			f.DisplayOrder = *in.DisplayOrder
		}
		return nil
	})
	faqReply(c, http.StatusOK, "Pertanyaan disimpan", f, err)
}

func (h *faqHandler) remove(c *gin.Context) {
	reply(c, http.StatusOK, "Pertanyaan dihapus", nil, h.store.DeleteFAQ(c, c.Param("id")))
}

func (h *faqHandler) upload(c *gin.Context) {
	part, ok := filePart(c, services.MaxImageBytes)
	if !ok {
		return
	}
	img, err := h.uploads.SaveImage(c, part)
	if faqFailed(c, err) {
		return
	}
	reply(c, http.StatusCreated, "Gambar diunggah", img, err)
}

func (h *faqHandler) checkImage(ctx context.Context, url *string) error {
	if url == nil {
		return nil
	}
	_, _, err := h.uploads.ImageSize(ctx, *url)
	return err
}

func renderFAQs(list []models.FAQ) (err error) {
	for i := range list {
		if list[i].HTML, err = services.RenderMarkdown(list[i].Answer); err != nil {
			return err
		}
	}
	return nil
}

var errFAQJSON = errors.New("JSON pertanyaan tidak valid")

func faqReply(c *gin.Context, status int, msg string, f models.FAQ, err error) {
	if faqFailed(c, err) {
		return
	}
	if err == nil {
		f.HTML, err = services.RenderMarkdown(f.Answer)
	}
	reply(c, status, msg, f, err)
}

// faqFailed menjawab error khusus FAQ. false berarti err nil atau urusan reply.
func faqFailed(c *gin.Context, err error) bool {
	var tooLarge *http.MaxBytesError
	var errs invalidInput
	switch {
	case errors.As(err, &errs):
		invalid(c, errs)
	case errors.Is(err, errFAQJSON):
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid")
	case errors.Is(err, services.ErrFileType):
		response.Fail(c, http.StatusUnsupportedMediaType, "FAQ_IMAGE_TYPE", "Gambar panduan harus JPG, PNG, atau WebP")
	case errors.Is(err, services.ErrFileSize), errors.As(err, &tooLarge):
		response.Fail(c, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "Ukuran maksimal foto 10 MB dan video 100 MB")
	case errors.Is(err, services.ErrNotUploaded):
		response.Fail(c, http.StatusUnprocessableEntity, "FAQ_IMAGE_INVALID", "Upload ulang gambar panduannya")
	default:
		return false
	}
	return true
}

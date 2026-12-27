package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"lockinspace/space-service/internal/geoip"
	"lockinspace/space-service/internal/middleware"
	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/repository"
	"lockinspace/space-service/internal/response"
	"lockinspace/space-service/internal/services"
)

// ReviewStore menyimpan ulasan. Implementasinya repository.Repo.
type ReviewStore interface {
	SpaceReviews(ctx context.Context, spaceID, country string, page int) (models.ReviewPage, error)
	OwnerReviews(ctx context.Context, ownerID string, page int) (models.ReviewPage, error)
	CreateReview(ctx context.Context, b models.BookingRef, in models.ReviewInput) (models.Review, error)
	HasReview(ctx context.Context, bookingID string) (bool, error)
	ReplyReview(ctx context.Context, id, ownerID, text string) (models.Review, error)
	ReviewedBookings(ctx context.Context, userID string) ([]string, error)
}

// BookingLookup membaca pemilik dan status booking. Implementasinya services.Bookings.
type BookingLookup interface {
	Get(ctx context.Context, id string) (models.BookingRef, error)
}

// Reviewers mengisi nama publik pengulas, bukan nama aslinya. Implementasinya services.Owners.
type Reviewers interface {
	PublicNames(ctx context.Context, ids []string) map[string]string
}

type reviewHandler struct {
	store    ReviewStore
	bookings BookingLookup
	names    Reviewers
	uploads  *services.Uploads
}

// ReviewPhotoPath adalah rute upload, yang batas ukurannya berbeda dari body JSON.
const ReviewPhotoPath = "/api/v1/bookings/:id/review/photos"

// ReviewRoutes memasang ulasan. api-gateway mengarahkan ReviewPhotoPath dan /owner/reviews ke sini, bukan ke booking-service,
// karena ulasan disimpan bersama rating space.
func ReviewRoutes(r *gin.Engine, store ReviewStore, bookings BookingLookup, names Reviewers, uploads *services.Uploads, jwtSecret string) {
	h := &reviewHandler{store, bookings, names, uploads}
	r.GET("/internal/users/:id/reviewed-bookings", middleware.Internal(jwtSecret), validID, h.reviewed)

	v1 := r.Group("/api/v1")
	v1.GET("/spaces/:slug/reviews", perCountry, spaceID, h.public)
	member := middleware.Auth(jwtSecret)
	v1.POST("/spaces/:slug/reviews", member, spaceID, h.create)
	r.POST(ReviewPhotoPath, member, validID, h.upload)

	owner := v1.Group("/owner/reviews", middleware.Owner(jwtSecret))
	owner.GET("", h.mine)
	owner.POST("/:id/reply", validID, h.reply)
}

func (h *reviewHandler) reviewed(c *gin.Context) {
	ids, err := h.store.ReviewedBookings(c, c.Param("id"))
	reply(c, http.StatusOK, "OK", ids, err)
}

func (h *reviewHandler) page(c *gin.Context, out models.ReviewPage, err error) {
	if err == nil {
		h.fillNames(c, out.Reviews)
	}
	reply(c, http.StatusOK, "OK", out, err)
}

func (h *reviewHandler) fillNames(ctx context.Context, list []models.Review) {
	ids := make([]string, len(list))
	for i, v := range list {
		ids[i] = v.UserID
	}
	names := h.names.PublicNames(ctx, ids)
	for i := range list {
		list[i].ReviewerName = names[list[i].UserID]
	}
}

func pageNumber(c *gin.Context) int { return max(number(c.Request.URL.Query(), "page", maxCount), 1) }

func (h *reviewHandler) public(c *gin.Context) {
	out, err := h.store.SpaceReviews(c, c.Param("id"), geoip.Country(c), pageNumber(c))
	h.page(c, out, err)
}

func (h *reviewHandler) mine(c *gin.Context) {
	out, err := h.store.OwnerReviews(c, middleware.UserID(c), pageNumber(c))
	h.page(c, out, err)
}

// reviewable memuat booking yang akan diulas. false berarti jawabannya sudah dikirim. Booking orang lain dijawab sama dengan booking
// yang tidak ada.
func (h *reviewHandler) reviewable(c *gin.Context, id string) (models.BookingRef, bool) {
	b, err := h.bookings.Get(c, id)
	if errors.Is(err, services.ErrBookingNotFound) || err == nil && b.RenterID != middleware.UserID(c) {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Booking tidak ditemukan")
		return b, false
	}
	if err != nil {
		response.Internal(c, err)
		return b, false
	}
	if b.Status != models.BookingCompleted {
		response.Fail(c, http.StatusBadRequest, "BOOKING_NOT_COMPLETED", "Ulasan bisa ditulis setelah booking selesai")
		return b, false
	}
	return b, true
}

func (h *reviewHandler) create(c *gin.Context) {
	var in models.ReviewInput
	if !bind(c, &in) {
		return
	}
	if errs := in.Validate(); len(errs) > 0 {
		response.Fail(c, http.StatusBadRequest, "VALIDATION", "Data belum memenuhi syarat", errs...)
		return
	}
	b, ok := h.reviewable(c, in.BookingID)
	if !ok {
		return
	}
	if b.SpaceID != c.Param("id") {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Booking tidak ditemukan")
		return
	}
	for _, url := range in.PhotoURLs {
		if _, _, err := h.uploads.ImageSize(c, url); err != nil {
			failPhoto(c, err)
			return
		}
	}
	v, err := h.store.CreateReview(c, b, in)
	if errors.Is(err, repository.ErrDuplicate) {
		failReviewed(c)
		return
	}
	if err == nil {
		list := []models.Review{v}
		h.fillNames(c, list)
		v = list[0]
	}
	reply(c, http.StatusCreated, "Ulasan terkirim", v, err)
}

func failReviewed(c *gin.Context) {
	response.Fail(c, http.StatusConflict, "REVIEW_EXISTS", "Booking ini sudah kamu ulas")
}

// upload menerima satu foto per request, dan hanya untuk booking yang masih boleh diulas.
func (h *reviewHandler) upload(c *gin.Context) {
	b, ok := h.reviewable(c, c.Param("id"))
	if !ok {
		return
	}
	if done, err := h.store.HasReview(c, b.ID); err != nil {
		response.Internal(c, err)
		return
	} else if done {
		failReviewed(c)
		return
	}
	part, ok := filePart(c, services.MaxImageBytes)
	if !ok {
		return
	}
	img, err := h.uploads.SaveImage(c, part)
	if err != nil {
		failPhoto(c, err)
		return
	}
	response.OK(c, http.StatusCreated, "Foto diunggah", img)
}

func failPhoto(c *gin.Context, err error) {
	var tooLarge *http.MaxBytesError
	switch {
	case errors.Is(err, services.ErrFileType):
		response.Fail(c, http.StatusUnsupportedMediaType, "REVIEW_PHOTO_TYPE", "Foto ulasan harus JPG, PNG, atau WebP")
	case errors.Is(err, services.ErrFileSize), errors.As(err, &tooLarge):
		response.Fail(c, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "Ukuran maksimal foto 10 MB dan video 100 MB")
	case errors.Is(err, services.ErrNotUploaded):
		response.Fail(c, http.StatusUnprocessableEntity, "REVIEW_PHOTO_INVALID", "Upload ulang foto ulasannya")
	default:
		response.Internal(c, err)
	}
}

func (h *reviewHandler) reply(c *gin.Context) {
	var in struct {
		Reply string `json:"reply"`
	}
	if !bind(c, &in) {
		return
	}
	text, errs := models.CleanReply(in.Reply)
	if invalid(c, errs) {
		return
	}
	v, err := h.store.ReplyReview(c, c.Param("id"), middleware.UserID(c), text)
	if err == nil {
		list := []models.Review{v}
		h.fillNames(c, list)
		v = list[0]
	}
	reply(c, http.StatusOK, "Balasan disimpan", v, err)
}

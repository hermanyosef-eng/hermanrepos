package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
	"lockinspace/booking-service/internal/response"
	"lockinspace/booking-service/internal/services"
)

// eventRoutes: daftar publik, pengajuan oleh space owner atau admin, dan peninjauan admin.
func (h *Handler) eventRoutes(r *gin.Engine, secret string) {
	r.GET("/api/v1/events", h.publicEvents)
	r.GET("/api/v1/events/:id", h.publicEvent) // :id di sini berisi slug

	owner := r.Group("/api/v1/owner", middleware.Owner(secret))
	owner.GET("/events", h.listEvents(false))
	owner.POST("/events", h.createEvent)
	owner.DELETE("/events/:id", validID, h.deleteEvent)

	admin := r.Group("/api/v1/admin", middleware.HiddenAdmin(secret))
	admin.GET("/events", h.listEvents(true))
	admin.POST("/events", h.createEvent)
	admin.POST("/events/:id/approve", validID, h.approveEvent)
	admin.POST("/events/:id/reject", validID, h.rejectEvent)
	admin.PUT("/events/:id/pin", validID, h.pinEvent)
	admin.DELETE("/events/:id", validID, h.deleteEvent)
}

func failEvent(c *gin.Context, err error) bool {
	switch {
	case errors.Is(err, services.ErrEventOverlap), errors.Is(err, repository.ErrOverlap):
		response.Fail(c, http.StatusConflict, "EVENT_OVERLAP", "Ruangan itu sudah terisi di jam acara")
	case errors.Is(err, repository.ErrState):
		response.Fail(c, http.StatusConflict, "EVENT_CLOSED", "Event ini tidak bisa diubah lagi")
	case errors.Is(err, repository.ErrNotFound):
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Event tidak ditemukan")
	default:
		return failOrder(c, err)
	}
	return true
}

func (h *Handler) publicEvents(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", strconv.Itoa(models.EventPageSize)))
	date := c.Query("date")
	if _, err := time.Parse(time.DateOnly, date); date != "" && err != nil {
		date = ""
	}
	list, pages, err := h.svc.PublicEvents(c, date, min(max(page, 1), 10_000), min(max(perPage, 1), 100))
	if !failEvent(c, err) {
		response.OK(c, http.StatusOK, "OK", gin.H{"events": list, "total_pages": pages})
	}
}

func (h *Handler) publicEvent(c *gin.Context) {
	out, err := h.svc.PublicEvent(c, c.Param("id"))
	if !failEvent(c, err) {
		response.OK(c, http.StatusOK, "OK", out)
	}
}

func (h *Handler) listEvents(all bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		organizer := middleware.UserID(c)
		if all {
			organizer = ""
		}
		list, err := h.svc.Events(c, organizer)
		if !failEvent(c, err) {
			response.OK(c, http.StatusOK, "OK", list)
		}
	}
}

func (h *Handler) createEvent(c *gin.Context) {
	var in models.EventInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_BODY", "Jadwal event tidak valid")
		return
	}
	// Di rute owner, admin tidak lolos middleware; di rute admin, perannya pasti admin.
	role := middleware.Role(c)
	if strings.HasPrefix(c.FullPath(), "/api/v1/owner/") {
		role = models.RoleSpaceowner
	}
	out, errs, err := h.svc.CreateEvent(c, middleware.UserID(c), role, in)
	if len(errs) > 0 {
		response.Fail(c, http.StatusBadRequest, "INVALID_BODY", errs[0])
		return
	}
	if !failEvent(c, err) {
		response.OK(c, http.StatusCreated, "Event disimpan", out)
	}
}

func (h *Handler) approveEvent(c *gin.Context) {
	if !failEvent(c, h.svc.ReviewEvent(c, c.Param("id"), middleware.UserID(c), "")) {
		response.OK(c, http.StatusOK, "Event disetujui", nil)
	}
}

func (h *Handler) rejectEvent(c *gin.Context) {
	var in struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&in)
	reason := strings.TrimSpace(in.Reason)
	if reason == "" || len(reason) > 500 {
		response.Fail(c, http.StatusBadRequest, "INVALID_BODY", "Alasan penolakan wajib diisi")
		return
	}
	if !failEvent(c, h.svc.ReviewEvent(c, c.Param("id"), middleware.UserID(c), reason)) {
		response.OK(c, http.StatusOK, "Event ditolak", nil)
	}
}

func (h *Handler) pinEvent(c *gin.Context) {
	var in struct {
		Pinned bool `json:"pinned"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_BODY", "Jadwal event tidak valid")
		return
	}
	if !failEvent(c, h.svc.PinEvent(c, c.Param("id"), in.Pinned)) {
		response.OK(c, http.StatusOK, "Disimpan", nil)
	}
}

func (h *Handler) deleteEvent(c *gin.Context) {
	if !failEvent(c, h.svc.DeleteEvent(c, c.Param("id"), middleware.UserID(c))) {
		response.OK(c, http.StatusOK, "Event dihapus", nil)
	}
}

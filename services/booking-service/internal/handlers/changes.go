package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
	"lockinspace/booking-service/internal/response"
	"lockinspace/booking-service/internal/services"
)

// failChange memetakan error reschedule dan pembatalan langsung. Sisanya sama dengan saat membuat booking.
func failChange(c *gin.Context, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Booking tidak ditemukan")
	case errors.Is(err, models.ErrRescheduleLate):
		response.Fail(c, http.StatusBadRequest, "RESCHEDULE_TOO_LATE", "Batas waktu reschedule untuk booking ini sudah lewat")
	case errors.Is(err, models.ErrRescheduleLimit):
		response.Fail(c, http.StatusBadRequest, "RESCHEDULE_LIMIT", fmt.Sprintf("Booking hanya dapat di-reschedule maksimal %d kali.", models.MaxReschedules))
	case errors.Is(err, repository.ErrState):
		response.Fail(c, http.StatusConflict, "BOOKING_NOT_CHANGEABLE", "Hanya booking yang sudah dibayar dan belum mulai yang bisa diubah")
	case errors.Is(err, repository.ErrPending):
		response.Fail(c, http.StatusConflict, "ALREADY_PENDING", "Booking ini sudah punya permintaan pembatalan yang menunggu jawaban")
	case errors.Is(err, repository.ErrChanged), errors.Is(err, services.ErrQuoteChanged):
		response.Fail(c, http.StatusConflict, "BOOKING_CHANGED", "Rincian booking ini baru saja berubah. Periksa lagi sebelum melanjutkan.")
	default:
		failBooking(c, err)
	}
}

func (h *Handler) reschedule(c *gin.Context) {
	var in struct {
		StartTime time.Time `json:"start_time"`
	}
	if err := c.ShouldBindJSON(&in); err != nil || in.StartTime.IsZero() {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "start_time (RFC 3339) wajib diisi")
		return
	}
	out, err := h.svc.Reschedule(c, middleware.UserID(c), c.Param("id"), in.StartTime)
	if err != nil {
		failChange(c, err)
		return
	}
	response.OK(c, http.StatusOK, "Jadwal booking sudah dipindah", out)
}

// cancel membatalkan tanpa menunggu persetujuan. refund_amount adalah refund yang dilihat customer di konfirmasi.
func (h *Handler) cancel(c *gin.Context) {
	var in struct {
		Reason       string `json:"reason" binding:"max=5000"`
		RefundAmount *int64 `json:"refund_amount"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		badJSON(c)
		return
	}
	reason := ""
	if in.Reason != "" {
		var ok bool
		if reason, ok = models.CleanReason(in.Reason); !ok {
			response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "Alasan harus 5 sampai 500 karakter")
			return
		}
	}
	out, err := h.svc.Cancel(c, middleware.UserID(c), c.Param("id"), reason, in.RefundAmount)
	if err != nil {
		failChange(c, err)
		return
	}
	response.OK(c, http.StatusOK, "Booking dibatalkan", out)
}

const icsType = "text/calendar; charset=utf-8"

func (h *Handler) calendar(c *gin.Context) {
	body, err := h.svc.Calendar(c, actor(c), c.Param("id"))
	if errors.Is(err, services.ErrUnpaid) {
		response.Fail(c, http.StatusConflict, "CALENDAR_UNAVAILABLE", "Kalender hanya tersedia untuk booking yang aktif")
		return
	}
	if err != nil {
		failChange(c, err)
		return
	}
	attachment(c, "lockinspace-"+c.Param("id")[:8]+".ics", icsType, body)
}

// roomFeed menjawab 404 untuk token yang salah, sama seperti room yang tidak ada.
func (h *Handler) roomFeed(c *gin.Context) {
	body, err := h.svc.RoomFeed(c, c.Param("id"), c.Query("token"))
	switch {
	case errors.Is(err, repository.ErrNotFound):
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Kalender tidak ditemukan")
	case err != nil:
		response.Internal(c, err)
	default:
		attachment(c, "lockinspace.ics", icsType, body)
	}
}

func (h *Handler) quoteReschedule(c *gin.Context) {
	var in struct {
		StartTime time.Time `json:"start_time"`
	}
	if err := c.ShouldBindJSON(&in); err != nil || in.StartTime.IsZero() {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "start_time (RFC 3339) wajib diisi")
		return
	}
	out, err := h.svc.QuoteReschedule(c, middleware.UserID(c), c.Param("id"), in.StartTime)
	if err != nil {
		failChange(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", out)
}

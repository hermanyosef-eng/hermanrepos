package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/repository"
	"lockinspace/booking-service/internal/response"
	"lockinspace/booking-service/internal/services"
)

func failCheckin(c *gin.Context, err error, code, notFound string) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		response.Fail(c, http.StatusNotFound, code, notFound)
	case errors.Is(err, services.ErrCancelled):
		response.Fail(c, http.StatusBadRequest, "CHECKIN_CANCELLED", "Booking ini sudah dibatalkan, jadi tiketnya tidak berlaku")
	case errors.Is(err, services.ErrNoCheckin):
		response.Fail(c, http.StatusBadRequest, "CHECKIN_UNAVAILABLE", "Check-in hanya untuk booking yang sudah dibayar dan belum selesai")
	default:
		response.Internal(c, err)
	}
}

func (h *Handler) checkinQR(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	out, err := h.svc.CheckinQR(c, middleware.UserID(c), c.Param("id"))
	if err != nil {
		failCheckin(c, err, "NOT_FOUND", "Booking tidak ditemukan")
		return
	}
	response.OK(c, http.StatusOK, "OK", out)
}

func (h *Handler) verifyCheckin(c *gin.Context) {
	var in struct {
		Token string `json:"token" binding:"required,max=100"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "token wajib diisi")
		return
	}
	out, err := h.svc.VerifyCheckin(c, middleware.UserID(c), in.Token)
	if err != nil {
		failCheckin(c, err, "TICKET_NOT_FOUND", "Tiket tidak ditemukan di space milikmu")
		return
	}
	msg := "Check-in berhasil"
	if out.AlreadyCheckedIn {
		msg = "Tiket ini sudah check-in sebelumnya"
	}
	response.OK(c, http.StatusOK, msg, out)
}

func (h *Handler) bookingRef(c *gin.Context) {
	out, err := h.svc.Ref(c, c.Param("id"))
	if err != nil {
		failCheckin(c, err, "NOT_FOUND", "Booking tidak ditemukan")
		return
	}
	response.OK(c, http.StatusOK, "OK", out)
}

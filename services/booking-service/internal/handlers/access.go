package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/repository"
	"lockinspace/booking-service/internal/response"
)

func (h *Handler) roomAccessNotes(c *gin.Context) {
	spaceID := c.Query("space_id")
	if !uuidRe.MatchString(spaceID) {
		response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "space_id wajib diisi")
		return
	}
	list, err := h.svc.RoomAccessNotes(c, middleware.UserID(c), spaceID)
	if err != nil {
		failBooking(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", list)
}

func (h *Handler) setRoomAccessNote(c *gin.Context) {
	var in struct {
		SpaceID string `json:"space_id"`
		RoomID  string `json:"room_id"`
		Note    string `json:"note"`
	}
	if err := c.ShouldBindJSON(&in); err != nil || !uuidRe.MatchString(in.SpaceID) || !uuidRe.MatchString(in.RoomID) {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Payload tidak valid")
		return
	}
	if err := h.svc.SetRoomAccessNote(c, middleware.UserID(c), in.SpaceID, in.RoomID, in.Note); err != nil {
		failBooking(c, err)
		return
	}
	response.OK(c, http.StatusOK, "Catatan akses disimpan", nil)
}

func (h *Handler) bookingAccessNote(c *gin.Context) {
	note, err := h.svc.BookingAccessNote(c, middleware.UserID(c), c.Param("id"))
	if failAccess(c, err) {
		return
	}
	c.Header("Cache-Control", "no-store")
	response.OK(c, http.StatusOK, "OK", gin.H{"note": note})
}

func (h *Handler) setBookingAccessNote(c *gin.Context) {
	var in struct {
		Note string `json:"note"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Payload tidak valid")
		return
	}
	if failAccess(c, h.svc.SetBookingAccessNote(c, middleware.UserID(c), c.Param("id"), in.Note)) {
		return
	}
	response.OK(c, http.StatusOK, "Catatan akses disimpan", nil)
}

func failAccess(c *gin.Context, err error) bool {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Booking tidak ditemukan")
	case err != nil:
		failBooking(c, err)
	default:
		return false
	}
	return true
}

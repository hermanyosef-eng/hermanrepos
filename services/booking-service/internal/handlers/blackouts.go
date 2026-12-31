package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/repository"
	"lockinspace/booking-service/internal/response"
)

func (h *Handler) listBlackouts(c *gin.Context) {
	spaceID := c.Query("space_id")
	if !uuidRe.MatchString(spaceID) {
		response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "space_id wajib diisi")
		return
	}
	list, err := h.svc.Blackouts(c, middleware.UserID(c), spaceID)
	if err != nil {
		failBooking(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", list)
}

func (h *Handler) addBlackout(c *gin.Context) {
	var in struct {
		SpaceID string `json:"space_id"`
		RoomID  string `json:"room_id"`
		From    string `json:"from"`
		To      string `json:"to"`
		Reason  string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&in); err != nil || !uuidRe.MatchString(in.SpaceID) || !optionalID(in.RoomID) {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Payload tidak valid")
		return
	}
	out, err := h.svc.AddBlackout(c, middleware.UserID(c), in.SpaceID, in.RoomID, in.From, in.To, in.Reason)
	switch {
	case errors.Is(err, repository.ErrOverlap):
		response.Fail(c, http.StatusConflict, "BLACKOUT_BOOKED", "Sudah ada booking di rentang itu. Pilih waktu lain.")
	case err != nil:
		failBooking(c, err)
	default:
		response.OK(c, http.StatusCreated, "Jadwal diblokir", out)
	}
}

func (h *Handler) deleteBlackout(c *gin.Context) {
	err := h.svc.DeleteBlackout(c, middleware.UserID(c), c.Param("id"))
	switch {
	case errors.Is(err, repository.ErrNotFound):
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Blokir tidak ditemukan")
	case err != nil:
		failBooking(c, err)
	default:
		response.OK(c, http.StatusOK, "Blokir dibuka", nil)
	}
}

// closureBookings: booking terbayar pada periode sebuah ruangan ditutup, supaya owner bisa mengurusnya.
func (h *Handler) closureBookings(c *gin.Context) {
	spaceID, roomID := c.Query("space_id"), c.Query("room_id")
	if !uuidRe.MatchString(spaceID) || !uuidRe.MatchString(roomID) {
		response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "space_id dan room_id wajib diisi")
		return
	}
	list, err := h.svc.ClosureBookings(c, middleware.UserID(c), spaceID, roomID, c.Query("from"), c.Query("until"))
	if err != nil {
		failBooking(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", list)
}

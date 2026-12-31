package handlers

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/repository"
	"lockinspace/booking-service/internal/response"
)

func (h *Handler) joinWaitlist(c *gin.Context) {
	var in struct {
		SpaceID string    `json:"space_id" binding:"required,uuid"`
		RoomID  string    `json:"room_id" binding:"omitempty,uuid"`
		Start   time.Time `json:"start_time" binding:"required"`
		Hours   int       `json:"hours" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_BODY", "Jadwal antrean tidak valid")
		return
	}
	if err := h.svc.JoinWaitlist(c, middleware.UserID(c), in.SpaceID, in.RoomID, in.Start, in.Hours); !failOrder(c, err) {
		response.OK(c, http.StatusCreated, "Masuk antrean", nil)
	}
}

func (h *Handler) waitlist(c *gin.Context) {
	out, err := h.svc.MyWaitlist(c, middleware.UserID(c))
	if !failOrder(c, err) {
		response.OK(c, http.StatusOK, "OK", out)
	}
}

func (h *Handler) leaveWaitlist(c *gin.Context) {
	switch err := h.svc.LeaveWaitlist(c, middleware.UserID(c), c.Param("id")); {
	case errors.Is(err, repository.ErrNotFound):
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Antrean tidak ditemukan")
	case err != nil:
		response.Internal(c, err)
	default:
		response.OK(c, http.StatusOK, "Antrean dihapus", nil)
	}
}

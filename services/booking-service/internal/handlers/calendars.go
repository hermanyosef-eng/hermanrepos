package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/response"
)

func (h *Handler) calendars(c *gin.Context) {
	out, err := h.svc.Calendars(c, middleware.UserID(c), c.Query("space_id"))
	if !failOrder(c, err) {
		response.OK(c, http.StatusOK, "OK", out)
	}
}

func (h *Handler) setCalendar(c *gin.Context) {
	var in struct {
		SpaceID string `json:"space_id" binding:"required,uuid"`
		RoomID  string `json:"room_id" binding:"required,uuid"`
		URL     string `json:"url" binding:"max=1000"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_BODY", "Alamat kalender tidak valid")
		return
	}
	if err := h.svc.SetCalendar(c, middleware.UserID(c), in.SpaceID, in.RoomID, in.URL); !failOrder(c, err) {
		response.OK(c, http.StatusOK, "Kalender disimpan", nil)
	}
}

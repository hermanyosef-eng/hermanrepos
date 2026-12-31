package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/response"
)

func (h *Handler) setBilling(c *gin.Context) {
	var in models.Billing
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Payload tidak valid")
		return
	}
	if failAccess(c, h.svc.SetBilling(c, middleware.UserID(c), c.Param("id"), in)) {
		return
	}
	response.OK(c, http.StatusOK, "Data perusahaan disimpan", nil)
}

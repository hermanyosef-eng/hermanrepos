package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
	"lockinspace/booking-service/internal/response"
)

type orderInput struct {
	Addons []models.AddonChoice `json:"addons" binding:"min=1,max=50,dive"`
	Method string               `json:"payment_method" binding:"max=16"`
}

func bindOrder(c *gin.Context) (in orderInput, ok bool) {
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Payload tidak valid")
		return in, false
	}
	return in, true
}

func (h *Handler) quoteOrder(c *gin.Context) {
	in, ok := bindOrder(c)
	if !ok {
		return
	}
	out, err := h.svc.QuoteOrder(c, middleware.UserID(c), c.Param("id"), in.Addons, in.Method)
	if !failAccess(c, err) {
		response.OK(c, http.StatusOK, "OK", out)
	}
}

func (h *Handler) createOrder(c *gin.Context) {
	in, ok := bindOrder(c)
	if !ok {
		return
	}
	key := c.GetHeader("Idempotency-Key")
	if key != "" && !keyRe.MatchString(key) {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Idempotency-Key tidak valid")
		return
	}
	out, err := h.svc.Order(c, middleware.UserID(c), c.Param("id"), in.Addons, in.Method, key)
	if !failOrder(c, err) {
		response.OK(c, http.StatusCreated, "Pesanan dibuat", out)
	}
}

func failOrder(c *gin.Context, err error) bool {
	switch {
	case errors.Is(err, repository.ErrState), errors.Is(err, repository.ErrPending):
		response.Fail(c, http.StatusConflict, "ORDER_CLOSED", "Pesanan ini tidak bisa diubah lagi")
		return true
	}
	return failAccess(c, err)
}

func (h *Handler) charges(c *gin.Context) {
	out, err := h.svc.Charges(c, middleware.UserID(c), c.Param("id"))
	if !failAccess(c, err) {
		response.OK(c, http.StatusOK, "OK", out)
	}
}

func (h *Handler) ownerOrders(c *gin.Context) {
	out, err := h.svc.OwnerOrders(c, middleware.UserID(c))
	if !failOrder(c, err) {
		response.OK(c, http.StatusOK, "OK", out)
	}
}

func (h *Handler) serveOrder(c *gin.Context) {
	if !failOrder(c, h.svc.ServeOrder(c, middleware.UserID(c), c.Param("id"))) {
		response.OK(c, http.StatusOK, "Pesanan ditandai selesai", nil)
	}
}

func (h *Handler) rejectOrder(c *gin.Context) {
	if !failOrder(c, h.svc.RejectOrder(c, middleware.UserID(c), c.Param("id"))) {
		response.OK(c, http.StatusOK, "Pesanan ditolak dan uangnya dikembalikan", nil)
	}
}

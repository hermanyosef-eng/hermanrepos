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

func failPackage(c *gin.Context, err error) bool {
	if errors.Is(err, repository.ErrNotFound) {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Paket tidak ditemukan")
		return true
	}
	return failOrder(c, err)
}

func (h *Handler) ownerPackages(c *gin.Context) {
	out, err := h.svc.OwnerPackages(c, middleware.UserID(c))
	if !failPackage(c, err) {
		response.OK(c, http.StatusOK, "OK", out)
	}
}

func (h *Handler) createPackage(c *gin.Context) {
	var in models.PackageInput
	if err := c.ShouldBindJSON(&in); err != nil {
		badJSON(c)
		return
	}
	if errs := in.Validate(); errs != nil {
		response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "Data belum lengkap atau tidak valid", errs...)
		return
	}
	out, err := h.svc.CreatePackage(c, middleware.UserID(c), in)
	if !failPackage(c, err) {
		response.OK(c, http.StatusCreated, "Paket dibuat", out)
	}
}

func (h *Handler) setPackage(c *gin.Context) {
	var in struct {
		IsActive *bool `json:"is_active" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		badJSON(c)
		return
	}
	if !failPackage(c, h.svc.SetPackageActive(c, middleware.UserID(c), c.Param("id"), *in.IsActive)) {
		response.OK(c, http.StatusOK, "Paket disimpan", nil)
	}
}

func (h *Handler) spacePackages(c *gin.Context) {
	out, err := h.svc.SpacePackages(c, c.Param("id"))
	if !failPackage(c, err) {
		response.OK(c, http.StatusOK, "OK", out)
	}
}

func (h *Handler) purchases(c *gin.Context) {
	out, err := h.svc.Purchases(c, middleware.UserID(c))
	if !failPackage(c, err) {
		response.OK(c, http.StatusOK, "OK", out)
	}
}

func (h *Handler) quotePackage(c *gin.Context) {
	out, err := h.svc.QuotePackage(c, middleware.UserID(c), c.Param("id"), c.Query("payment_method"))
	if !failPackage(c, err) {
		response.OK(c, http.StatusOK, "OK", out)
	}
}

func (h *Handler) buyPackage(c *gin.Context) {
	var in struct {
		Method string `json:"payment_method" binding:"max=16"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		badJSON(c)
		return
	}
	key := c.GetHeader("Idempotency-Key")
	if key != "" && !keyRe.MatchString(key) {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Idempotency-Key tidak valid")
		return
	}
	out, err := h.svc.BuyPackage(c, middleware.UserID(c), c.Param("id"), in.Method, key)
	if !failPackage(c, err) {
		response.OK(c, http.StatusCreated, "Paket dibeli", out)
	}
}

func (h *Handler) extend(c *gin.Context) {
	var in struct {
		Hours     int    `json:"hours"`
		PackageID string `json:"package_id" binding:"max=36"`
		Method    string `json:"payment_method" binding:"max=16"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		badJSON(c)
		return
	}
	out, err := h.svc.Extend(c, middleware.UserID(c), c.Param("id"), in.Hours, in.PackageID, in.Method)
	if !failOrder(c, err) {
		response.OK(c, http.StatusOK, "OK", out)
	}
}

func (h *Handler) quoteExtend(c *gin.Context) {
	var in struct {
		Hours  int    `json:"hours"`
		Method string `json:"payment_method" binding:"max=16"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		badJSON(c)
		return
	}
	out, err := h.svc.QuoteExtend(c, middleware.UserID(c), c.Param("id"), in.Hours, in.Method)
	if !failOrder(c, err) {
		response.OK(c, http.StatusOK, "OK", out)
	}
}

// paymentMethods: kosong berarti metodenya dipilih di halaman gateway.
func (h *Handler) paymentMethods(c *gin.Context) {
	response.OK(c, http.StatusOK, "OK", gin.H{"methods": h.svc.Methods()})
}

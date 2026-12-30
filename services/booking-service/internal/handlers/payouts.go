package handlers

import (
	"errors"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"

	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
	"lockinspace/booking-service/internal/response"
	"lockinspace/booking-service/internal/services"
)

func (h *Handler) payoutRoutes(admin, owner *gin.RouterGroup, pin gin.HandlerFunc) {
	owner.GET("/payouts", h.ownerPayouts)
	owner.POST("/payouts", pin, h.requestPayout)
	admin.GET("/payouts", h.adminPayouts)
	admin.GET("/payouts/export", h.exportPayouts)
	admin.PATCH("/payouts/:id", validID, h.decidePayout)
}

func (h *Handler) ownerPayouts(c *gin.Context) {
	send, ok := paged(c)
	if !ok {
		return
	}
	out, err := h.svc.OwnerPayouts(c, middleware.UserID(c))
	if err != nil {
		response.Internal(c, err)
		return
	}
	send()
	response.OK(c, http.StatusOK, "OK", out)
}

func (h *Handler) requestPayout(c *gin.Context) {
	var in models.PayoutInput
	if err := c.ShouldBindJSON(&in); err != nil {
		badJSON(c)
		return
	}
	if in.Amount <= 0 {
		response.Fail(c, http.StatusBadRequest, "PAYOUT_AMOUNT", "Nominal penarikan harus lebih dari 0")
		return
	}
	if in.Currency != "" && !slices.Contains([]string{"IDR", "AUD", "JPY", "MYR", "SGD"}, in.Currency) {
		badJSON(c)
		return
	}
	p, err := h.svc.RequestPayout(c, middleware.UserID(c), in)
	if err != nil {
		failPayout(c, err)
		return
	}
	response.OK(c, http.StatusCreated, "Penarikan saldo diajukan", p)
}

func (h *Handler) adminPayouts(c *gin.Context) {
	status := c.Query("status")
	if !slices.Contains([]string{"", models.PayoutPending, models.PayoutProcessing, models.PayoutPaid, models.PayoutRejected}, status) {
		response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "status harus PENDING, PROCESSING, PAID, atau REJECTED")
		return
	}
	list, err := h.svc.AdminPayouts(c, status)
	if err != nil {
		response.Internal(c, err)
		return
	}
	c.Header("Cache-Control", "no-store") // Berisi nomor rekening lengkap.
	response.OK(c, http.StatusOK, "OK", list)
}

func (h *Handler) decidePayout(c *gin.Context) {
	var in models.PayoutDecision
	if err := c.ShouldBindJSON(&in); err != nil {
		badJSON(c)
		return
	}
	p, err := h.svc.DecidePayout(c, c.Param("id"), middleware.UserID(c), in)
	if err != nil {
		failPayout(c, err)
		return
	}
	response.OK(c, http.StatusOK, "Status payout disimpan", p)
}

func failPayout(c *gin.Context, err error) {
	switch {
	case errors.Is(err, models.ErrPayoutBalance):
		response.Fail(c, http.StatusBadRequest, "PAYOUT_BALANCE", "Nominal melebihi saldo yang bisa ditarik")
	case errors.Is(err, services.ErrPayoutBank):
		response.Fail(c, http.StatusBadRequest, "PAYOUT_BANK_MISSING", "Isi rekening bank dulu sebelum menarik saldo")
	case errors.Is(err, services.ErrPayoutKYC):
		response.Fail(c, http.StatusForbidden, "PAYOUT_KYC", "Saldo bisa ditarik setelah identitasmu terverifikasi")
	case errors.Is(err, models.ErrPayoutOwn):
		response.Fail(c, http.StatusForbidden, "PAYOUT_OWN", "Penarikanmu sendiri harus diputuskan admin lain")
	case errors.Is(err, models.ErrPayoutFinal):
		response.Fail(c, http.StatusConflict, "PAYOUT_FINAL", "Status payout ini sudah berubah. Muat ulang halaman.")
	case errors.Is(err, repository.ErrPayoutNotFound):
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Payout tidak ditemukan")
	default:
		failFinance(c, err)
	}
}

// obligations dipanggil auth-service sebelum menghapus akun.
func (h *Handler) obligations(c *gin.Context) {
	out, err := h.svc.Obligations(c, c.Param("id"))
	if err != nil {
		response.Internal(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", out)
}

// contactAccess dipanggil auth-service saat pesan chat berisi kontak. :id adalah customer.
func (h *Handler) contactAccess(c *gin.Context) {
	owner := c.Query("owner_id")
	if !uuidRe.MatchString(owner) {
		response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "owner_id tidak valid")
		return
	}
	ok, err := h.svc.ContactOpen(c, c.Param("id"), owner)
	if err != nil {
		response.Internal(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", ok)
}

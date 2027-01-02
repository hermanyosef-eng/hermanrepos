package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"lockinspace/booking-service/internal/logger"
	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
	"lockinspace/booking-service/internal/response"
	"lockinspace/booking-service/internal/services"
)

func validID(c *gin.Context) {
	if !uuidRe.MatchString(c.Param("id")) {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Data tidak ditemukan")
	}
}

func actor(c *gin.Context) services.Actor {
	return services.Actor{ID: middleware.UserID(c), Role: middleware.Role(c)}
}

func failCancellation(c *gin.Context, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Booking atau permintaan pembatalan tidak ditemukan")
	case errors.Is(err, repository.ErrState):
		response.Fail(c, http.StatusConflict, "INVALID_STATE", "Hanya booking yang sudah dibayar dan belum selesai yang bisa dibatalkan")
	case errors.Is(err, repository.ErrPending):
		response.Fail(c, http.StatusConflict, "ALREADY_PENDING", "Booking ini sudah punya permintaan pembatalan yang menunggu jawaban")
	case errors.Is(err, repository.ErrResolved):
		response.Fail(c, http.StatusConflict, "ALREADY_RESOLVED", "Permintaan ini sudah dijawab atau berpindah ke admin. Muat ulang halaman.")
	case errors.Is(err, services.ErrNotYourTurn):
		response.Fail(c, http.StatusForbidden, "FORBIDDEN", "Permintaan ini menunggu jawaban pihak lain")
	default:
		response.Internal(c, err)
	}
}

func (h *Handler) requestCancel(c *gin.Context) {
	var in struct {
		Reason string `json:"reason" binding:"max=5000"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid")
		return
	}
	reason, ok := models.CleanReason(in.Reason)
	if !ok {
		response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "Alasan harus 5 sampai 500 karakter")
		return
	}
	out, err := h.svc.RequestCancel(c, actor(c), c.Param("id"), reason)
	if err != nil {
		failCancellation(c, err)
		return
	}
	msg := map[string]string{
		models.CancelPendingOwner:    "Permintaan dikirim ke pemilik space",
		models.CancelPendingCustomer: "Permintaan dikirim ke customer",
		models.CancelPendingAdmin:    "Permintaan dikirim ke admin karena pihak lain sedang tidak aktif",
	}[out.Status]
	response.OK(c, http.StatusCreated, msg, out)
}

func (h *Handler) respondCancel(c *gin.Context) {
	var in struct {
		Action string `json:"action" binding:"max=20"`
		Reason string `json:"reason" binding:"max=5000"` // wajib saat menolak
	}
	if err := c.ShouldBindJSON(&in); err != nil || (in.Action != "approve" && in.Action != "reject") {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "action harus approve atau reject")
		return
	}
	approve, note := in.Action == "approve", ""
	if !approve {
		var ok bool
		if note, ok = models.CleanReason(in.Reason); !ok {
			response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "Alasan harus 5 sampai 500 karakter")
			return
		}
	}
	out, err := h.svc.Respond(c, actor(c), c.Param("id"), approve, note)
	if err != nil {
		failCancellation(c, err)
		return
	}
	msg := "Pembatalan ditolak, booking tetap berlaku"
	if approve {
		msg = "Pembatalan disetujui, booking dibatalkan"
	}
	response.OK(c, http.StatusOK, msg, out)
}

func (h *Handler) adminNotifications(c *gin.Context) {
	list, err := h.svc.AdminNotifications(c)
	if err != nil {
		response.Internal(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", gin.H{"count": len(list), "cancellations": list})
}

func (h *Handler) ownerCancellations(c *gin.Context) {
	list, err := h.svc.OwnerCancellations(c, middleware.UserID(c))
	if err != nil {
		response.Internal(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", list)
}

func (h *Handler) ownerAnalytics(c *gin.Context) {
	out, err := h.svc.Analytics(c, middleware.UserID(c))
	if err != nil {
		response.Internal(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", out)
}

func (h *Handler) ownerFinance(c *gin.Context) {
	send, ok := paged(c)
	if !ok {
		return
	}
	out, err := h.svc.Finance(c, middleware.UserID(c))
	if err != nil {
		response.Internal(c, err)
		return
	}
	send()
	response.OK(c, http.StatusOK, "OK", out)
}

// userStatus dipanggil auth-service saat status akun berubah.
func (h *Handler) userStatus(c *gin.Context) {
	var in struct {
		IsActive *bool `json:"is_active" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "is_active wajib diisi")
		return
	}
	if err := h.svc.SetHostActive(c, c.Param("id"), *in.IsActive); err != nil {
		response.Internal(c, err)
		return
	}
	if !*in.IsActive {
		if err := h.svc.UserDeactivated(c, c.Param("id")); err != nil {
			logger.Note(c.Writer, "pengalihan pembatalan ke admin gagal: "+err.Error())
			response.Internal(c, err)
			return
		}
	}
	response.OK(c, http.StatusOK, "OK", nil)
}

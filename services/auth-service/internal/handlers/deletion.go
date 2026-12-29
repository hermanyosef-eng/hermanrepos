package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"lockinspace/auth-service/internal/logger"
	"lockinspace/auth-service/internal/middleware"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/response"
	"lockinspace/auth-service/internal/services"
)

// deleteAccount menghapus akun yang sedang login. Admin tidak punya jalur ini, supaya selalu ada admin yang tersisa.
func (h *Handler) deleteAccount(c *gin.Context) {
	var in models.DeletionInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid")
		return
	}
	if !in.Confirmed() {
		response.Fail(c, http.StatusUnprocessableEntity, "CONFIRM_REQUIRED", "Ketik HAPUS atau DELETE untuk mengonfirmasi")
		return
	}
	token := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
	err := h.auth.DeleteAccount(c, middleware.UserID(c), token, in.CurrentPassword)
	switch {
	case err == nil:
		h.setCookie(c, "", -1)
		response.OK(c, http.StatusOK, "Akun dihapus", nil)
	case errors.Is(err, services.ErrActiveBookings):
		response.Fail(c, http.StatusConflict, "ACTIVE_BOOKINGS", "Masih ada booking aktif. Selesaikan atau batalkan dulu sebelum menghapus akun.")
	case errors.Is(err, services.ErrOpenPayout):
		response.Fail(c, http.StatusConflict, "OPEN_PAYOUT", "Masih ada penarikan saldo yang diproses. Tunggu sampai selesai.")
	case errors.Is(err, services.ErrReauth):
		response.Fail(c, http.StatusForbidden, "REAUTH_REQUIRED", "Keluar lalu masuk lagi, kemudian ulangi dalam 10 menit")
	case errors.Is(err, services.ErrThrottled):
		response.Fail(c, http.StatusTooManyRequests, "ACCOUNT_LOCKED", "Akun dikunci 15 menit karena terlalu banyak password salah")
	case errors.Is(err, services.ErrNotAllowed):
		response.Fail(c, http.StatusForbidden, "FORBIDDEN", "Akun admin tidak bisa dihapus sendiri")
	case errors.Is(err, services.ErrSync):
		logger.Note(c.Writer, "akun belum dihapus: "+err.Error())
		response.Fail(c, http.StatusBadGateway, "UPSTREAM_UNAVAILABLE", "Akun belum dihapus karena layanan lain tidak merespons. Coba lagi.")
	default:
		failUser(c, err)
	}
}

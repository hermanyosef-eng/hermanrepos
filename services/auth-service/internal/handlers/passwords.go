package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/response"
	"lockinspace/auth-service/internal/services"
)

// forgotPassword selalu menjawab hal yang sama, ada atau tidak akunnya.
func (h *Handler) forgotPassword(admin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			Email string `json:"email" binding:"required,email,max=254"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "Email belum benar", "Format email tidak valid")
			return
		}
		h.auth.ForgotPassword(c.Request.Context(), in.Email, admin)
		response.OK(c, http.StatusOK, "Kalau email itu punya akun, link untuk mengganti password sudah dikirim", nil)
	}
}

func (h *Handler) resetPassword(c *gin.Context) {
	var in struct {
		Token    string `json:"token" binding:"required,max=128"`
		Password string `json:"password" binding:"required,max=1024"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "token dan password wajib diisi")
		return
	}
	if !models.ValidPassword(in.Password) {
		response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "Password belum bisa dipakai", "Password baru harus 8 sampai 72 karakter")
		return
	}
	u, err := h.auth.ResetPassword(c, in.Token, in.Password)
	if errors.Is(err, services.ErrInvalidToken) {
		response.Fail(c, http.StatusGone, "RESET_EXPIRED", "Link ini sudah dipakai atau kedaluwarsa. Minta link baru.")
		return
	}
	if err != nil {
		response.Internal(c, err)
		return
	}
	// Tidak langsung login: orangnya masuk lewat halaman login yang sesuai dengan akunnya.
	response.OK(c, http.StatusOK, "Password diganti", gin.H{"is_admin": models.IsAdmin(u.Role)})
}

package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"lockinspace/auth-service/internal/middleware"
	"lockinspace/auth-service/internal/response"
	"lockinspace/auth-service/internal/services"
)

// pinHeader membawa bukti PIN baru saja dimasukkan. Lihat middleware.PIN.
func (h *Handler) pinRoutes(r gin.IRouter, login gin.HandlerFunc) {
	g := r.Group("/pin", login)
	g.GET("", func(c *gin.Context) {
		set, err := h.auth.HasPIN(c, middleware.UserID(c))
		replyPIN(c, "OK", gin.H{"set": set}, err)
	})
	g.POST("/code", func(c *gin.Context) {
		ch, err := h.auth.RequestPINCode(c, middleware.UserID(c))
		replyPIN(c, "Kode dikirim ke email kamu", ch, err)
	})
	g.PUT("", func(c *gin.Context) {
		var in struct {
			codeInput
			PIN string `json:"pin" binding:"required,len=6,numeric"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "Kode dan PIN harus 6 digit")
			return
		}
		replyPIN(c, "PIN disimpan", nil, h.auth.SetPIN(c, middleware.UserID(c), in.ChallengeID, in.Code, in.PIN))
	})
	g.POST("/verify", func(c *gin.Context) {
		var in struct {
			PIN string `json:"pin" binding:"required,len=6,numeric"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			response.Fail(c, http.StatusUnprocessableEntity, "PIN_WRONG", "PIN harus 6 digit")
			return
		}
		token, expires, err := h.auth.VerifyPIN(c, middleware.UserID(c), in.PIN)
		replyPIN(c, "PIN benar", gin.H{"pin_token": token, "expires_in": expires}, err)
	})
}

func replyPIN(c *gin.Context, message string, data any, err error) {
	switch {
	case err == nil:
		response.OK(c, http.StatusOK, message, data)
	case errors.Is(err, services.ErrPINNotSet):
		response.Fail(c, http.StatusConflict, "PIN_NOT_SET", "Buat PIN transaksi dulu")
	case errors.Is(err, services.ErrPINWrong):
		response.Fail(c, http.StatusUnprocessableEntity, "PIN_WRONG", "PIN salah")
	case errors.Is(err, services.ErrPINLocked):
		response.Fail(c, http.StatusTooManyRequests, "PIN_LOCKED", "PIN terkunci 15 menit karena terlalu banyak salah")
	case errors.Is(err, services.ErrPINWeak):
		response.Fail(c, http.StatusUnprocessableEntity, "PIN_WEAK", "PIN terlalu mudah ditebak")
	default:
		failCode(c, err)
	}
}

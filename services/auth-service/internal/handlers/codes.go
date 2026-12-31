package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/response"
	"lockinspace/auth-service/internal/services"
)

// Cookie browser yang sudah dikenali. api-gateway membuang semua cookie, lalu meneruskan yang ini sebagai header.
const (
	deviceCookie = "lockinspace.device"
	deviceHeader = "X-Device-Token"
)

func (h *Handler) rememberDevice(c *gin.Context, u models.User) {
	token, err := h.auth.DeviceToken(u)
	if err != nil {
		return // Paling buruk: kode diminta lagi di login berikutnya.
	}
	domain, secure := h.auth.Cookie()
	http.SetCookie(c.Writer, &http.Cookie{
		Name: deviceCookie, Value: token, Path: "/", Domain: domain, MaxAge: int(services.DeviceTTL.Seconds()),
		HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode,
	})
}

// requestCode selalu menjawab hal yang sama, ada atau tidak akunnya.
func (h *Handler) requestCode(c *gin.Context) {
	var in struct {
		Identifier string `json:"identifier" binding:"required,max=254"`
		Channel    string `json:"channel" binding:"omitempty,oneof=email whatsapp"`
		Purpose    string `json:"purpose" binding:"required,oneof=login reset"`
		Admin      bool   `json:"admin"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "identifier dan purpose wajib diisi")
		return
	}
	if in.Channel == "" {
		in.Channel = models.ChannelEmail
	}
	ch, err := h.auth.RequestCode(c, in.Identifier, in.Channel, in.Purpose, in.Admin)
	if err != nil {
		response.Internal(c, err)
		return
	}
	response.OK(c, http.StatusOK, "Kalau akunnya ada, kode sudah dikirim", ch)
}

type codeInput struct {
	ChallengeID string `json:"challenge_id" binding:"required,uuid"`
	Code        string `json:"code" binding:"required,len=6,numeric"`
}

func failCode(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrOTPInvalid):
		response.Fail(c, http.StatusUnprocessableEntity, "OTP_INVALID", "Kode salah atau sudah kedaluwarsa")
	case errors.Is(err, services.ErrOTPLocked):
		response.Fail(c, http.StatusTooManyRequests, "OTP_LOCKED", "Terlalu banyak percobaan. Minta kode baru.")
	default:
		response.Internal(c, err)
	}
}

func (h *Handler) verifyCode(c *gin.Context) {
	var in struct {
		codeInput
		Remember bool `json:"remember"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusUnprocessableEntity, "OTP_INVALID", "Kode harus 6 digit")
		return
	}
	s, err := h.auth.VerifyCode(services.WithRemember(c, in.Remember), in.ChallengeID, in.Code)
	if err != nil {
		failCode(c, err)
		return
	}
	h.rememberDevice(c, s.User)
	h.session(c, http.StatusOK, "Login berhasil", s)
}

func (h *Handler) resetWithCode(c *gin.Context) {
	var in struct {
		codeInput
		Password string `json:"password" binding:"required,max=1024"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusUnprocessableEntity, "OTP_INVALID", "Kode harus 6 digit dan password wajib diisi")
		return
	}
	if !models.ValidPassword(in.Password) {
		response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "Password belum bisa dipakai", "Password baru harus 8 sampai 72 karakter")
		return
	}
	u, err := h.auth.ResetPasswordWithCode(c, in.ChallengeID, in.Code, in.Password)
	if err != nil {
		failCode(c, err)
		return
	}
	// Tidak langsung login: orangnya masuk lewat halaman login yang sesuai dengan akunnya.
	response.OK(c, http.StatusOK, "Password diganti", gin.H{"is_admin": models.IsAdmin(u.Role)})
}

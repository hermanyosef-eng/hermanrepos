// Package handlers memetakan HTTP ke service auth.
package handlers

import (
	"cmp"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"lockinspace/auth-service/internal/middleware"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
	"lockinspace/auth-service/internal/response"
	"lockinspace/auth-service/internal/services"
)

type Handler struct {
	auth   *services.Auth
	appURL string
}

func Routes(r *gin.Engine, auth *services.Auth, jwtSecret, appURL string) {
	h := &Handler{auth, appURL}
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "auth-service"})
	})
	g := r.Group("/api/v1/auth")
	g.POST("/register", h.register)
	g.POST("/login", h.login(false))
	g.POST("/admin/login", h.login(true))
	g.POST("/admin/invitations/accept", h.acceptInvitation)
	g.POST("/refresh", h.refresh)
	g.POST("/logout", middleware.Auth(jwtSecret), h.logout)
	g.GET("/verify-email", h.verifyEmail)
	g.GET("/me", middleware.Auth(jwtSecret), h.me)

	// Rute /internal/* hanya untuk service lain; tidak diteruskan api-gateway.
	r.GET("/internal/session", h.checkSession)
	r.GET("/internal/users", h.lookupUsers)
	r.POST("/internal/refunds", h.creditRefund)
	adminOnly := middleware.Admin(jwtSecret, auth.AdminGate)
	admin := r.Group("/api/v1/admin/users", adminOnly)
	admin.GET("", h.listUsers)
	admin.PATCH("/:id", h.adminUpdateUser)
	admin.PATCH("/:id/status", h.setUserStatus)
	r.POST("/api/v1/admin/invitations", adminOnly, h.inviteAdmin)
	member := middleware.Auth(jwtSecret, models.RoleCustomer, models.RoleSpaceowner)
	r.GET("/api/v1/users/me", middleware.Auth(jwtSecret), h.profile)
	r.GET("/api/v1/users/me/balance", middleware.Auth(jwtSecret), h.balance)
	r.PATCH("/api/v1/users/me", member, h.updateProfile)
	r.POST("/api/v1/users/me/become-spaceowner", middleware.Auth(jwtSecret, models.RoleCustomer), h.becomeSpaceowner)
	r.POST("/api/v1/users/me/avatar", middleware.Auth(jwtSecret), h.uploadAvatar)
	r.DELETE("/api/v1/users/me/avatar", middleware.Auth(jwtSecret), h.deleteAvatar)
	// Terbuka untuk semua role: co_admin yang password-nya kedaluwarsa menggantinya di sini.
	r.PATCH("/api/v1/users/me/password", middleware.Auth(jwtSecret), h.changePassword)
	r.POST("/api/v1/users/me/complete-profile", middleware.Auth(jwtSecret, models.RoleCustomer), h.completeProfile)

	g.GET("/oauth/:provider", h.oauthStart)
	g.GET("/oauth/:provider/mock", h.oauthMock)
	g.GET("/oauth/:provider/callback", h.oauthCallback)
	g.POST("/oauth/:provider/callback", h.oauthCallback) // Apple, dan halaman simulasi
	g.POST("/oauth/exchange", h.oauthExchange)
}

func (h *Handler) register(c *gin.Context) {
	var in models.RegisterInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid")
		return
	}
	if errs := in.Normalize(); len(errs) > 0 {
		response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "Data pendaftaran belum lengkap", errs...)
		return
	}
	s, err := h.auth.Register(c, in)
	if errors.Is(err, repository.ErrEmailTaken) {
		response.Fail(c, http.StatusConflict, "EMAIL_TAKEN", "Email ini sudah terdaftar. Coba login.")
		return
	}
	if errors.Is(err, repository.ErrUsernameTaken) {
		response.Fail(c, http.StatusConflict, "USERNAME_TAKEN", "Username ini sudah dipakai. Pilih yang lain.")
		return
	}
	if err != nil {
		response.Internal(c, err)
		return
	}
	response.OK(c, http.StatusCreated, "Akun dibuat. Cek email untuk konfirmasi.", s)
}

func (h *Handler) login(admin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			Identifier string `json:"identifier"` // username atau email
			Email      string `json:"email"`      // nama lama, masih diterima
			Password   string `json:"password"`
		}
		err := c.ShouldBindJSON(&in)
		login := cmp.Or(in.Identifier, in.Email)
		if err != nil || login == "" || in.Password == "" {
			response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Username atau email dan password wajib diisi")
			return
		}
		s, err := h.auth.Login(c, login, in.Password, admin)
		if errors.Is(err, services.ErrInvalidCredentials) {
			response.Fail(c, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Username/email atau password salah")
			return
		}
		if errors.Is(err, services.ErrInactive) {
			response.Fail(c, http.StatusForbidden, "ACCOUNT_INACTIVE", "Akun ini dinonaktifkan. Hubungi admin LockinSpace.")
			return
		}
		if err != nil {
			response.Internal(c, err)
			return
		}
		response.OK(c, http.StatusOK, "Login berhasil", s)
	}
}

func (h *Handler) refresh(c *gin.Context) {
	var in struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "refresh_token wajib diisi")
		return
	}
	s, err := h.auth.Refresh(c, in.RefreshToken)
	if errors.Is(err, services.ErrInvalidToken) {
		response.Fail(c, http.StatusUnauthorized, "INVALID_TOKEN", "Sesi berakhir, silakan login lagi")
		return
	}
	if err != nil {
		response.Internal(c, err)
		return
	}
	response.OK(c, http.StatusOK, "Token diperbarui", s)
}

// logout mencabut token di header, dan refresh_token di body kalau dikirim.
func (h *Handler) logout(c *gin.Context) {
	var in struct {
		RefreshToken string `json:"refresh_token"`
	}
	_ = c.ShouldBindJSON(&in) // Body boleh kosong.
	access := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
	if err := h.auth.Logout(c, access, in.RefreshToken); err != nil {
		response.Internal(c, err)
		return
	}
	response.OK(c, http.StatusOK, "Kamu sudah keluar", nil)
}

// verifyEmail dibuka dari email, jadi hasilnya redirect ke frontend, bukan JSON.
func (h *Handler) verifyEmail(c *gin.Context) {
	result := "1"
	if err := h.auth.VerifyEmail(c, c.Query("token")); err != nil {
		if !errors.Is(err, services.ErrInvalidToken) {
			response.Internal(c, err)
			return
		}
		result = "0"
	}
	c.Redirect(http.StatusSeeOther, h.appURL+"/auth?verified="+result)
}

func (h *Handler) me(c *gin.Context) {
	u, err := h.auth.User(c, middleware.UserID(c))
	if errors.Is(err, repository.ErrNotFound) {
		response.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Akun tidak ditemukan")
		return
	}
	if err != nil {
		response.Internal(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", u)
}

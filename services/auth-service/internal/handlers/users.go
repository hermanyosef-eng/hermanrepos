package handlers

import (
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"

	"lockinspace/auth-service/internal/logger"
	"lockinspace/auth-service/internal/middleware"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
	"lockinspace/auth-service/internal/response"
	"lockinspace/auth-service/internal/services"
)

func (h *Handler) listUsers(c *gin.Context) {
	role := c.Query("role")
	if role != "" && !models.ValidRole(role) {
		response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "role harus customer, spaceowner, co_admin, atau superadmin")
		return
	}
	users, err := h.auth.ListUsers(c, strings.TrimSpace(c.Query("search")), role)
	if err != nil {
		response.Internal(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", users)
}

func (h *Handler) profile(c *gin.Context) {
	u, err := h.auth.User(c, middleware.UserID(c))
	if err != nil {
		failUser(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", u.Profile())
}

func (h *Handler) updateProfile(c *gin.Context) {
	var in models.ProfileInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid")
		return
	}
	in.Official = models.IsAdmin(middleware.Role(c))
	if errs := in.Normalize(); len(errs) > 0 {
		response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "Profil belum bisa disimpan", errs...)
		return
	}
	u, emailChanged, err := h.auth.UpdateUser(c, middleware.UserID(c), models.AdminUserInput{ProfileInput: in}, true)
	if err != nil {
		failUser(c, err)
		return
	}
	msg := "Profil disimpan"
	if emailChanged {
		msg = "Profil disimpan. Cek email baru untuk konfirmasi."
	}
	response.OK(c, http.StatusOK, msg, u.Profile())
}

// updateBrand mengubah nama toko dan kontak brand. Kolom lain di body, termasuk phone dan email pribadi, diabaikan.
func (h *Handler) updateBrand(c *gin.Context) {
	var in models.BrandInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid")
		return
	}
	u, err := h.auth.UpdateBrand(c, middleware.UserID(c), in)
	var invalid services.InvalidError
	switch {
	case errors.As(err, &invalid):
		response.Fail(c, http.StatusBadRequest, "VALIDATION", "Profil brand belum bisa disimpan", invalid...)
	case errors.Is(err, services.ErrNotSpaceowner):
		response.Fail(c, http.StatusForbidden, "FORBIDDEN", "Hanya space owner yang punya profil brand")
	case err != nil:
		failUser(c, err)
	default:
		response.OK(c, http.StatusOK, "Profil brand disimpan", u.Profile())
	}
}

func (h *Handler) changePassword(c *gin.Context) {
	var in struct {
		Current string `json:"current_password" binding:"required,max=1024"`
		New     string `json:"new_password" binding:"required,max=1024"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "current_password dan new_password wajib diisi")
		return
	}
	if !models.ValidPassword(in.New) {
		response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "Password baru harus 8 sampai 72 karakter")
		return
	}
	s, err := h.auth.ChangePassword(c, middleware.UserID(c), in.Current, in.New)
	if err != nil {
		failUser(c, err)
		return
	}
	h.session(c, http.StatusOK, "Password diganti", s)
}

func (h *Handler) adminUpdateUser(c *gin.Context) {
	id, ok := userParam(c)
	if !ok {
		return
	}
	var in models.AdminUserInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid")
		return
	}
	if errs := in.Normalize(); len(errs) > 0 {
		response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "Data user belum bisa disimpan", errs...)
		return
	}
	u, emailChanged, err := h.auth.AdminUpdateUser(c, middleware.UserID(c), id, in)
	if err != nil {
		failTarget(c, err)
		return
	}
	msg := "Data user disimpan"
	if emailChanged {
		msg = "Data user disimpan. Link konfirmasi dikirim ke email barunya."
	}
	response.OK(c, http.StatusOK, msg, u.View())
}

func (h *Handler) setUserStatus(c *gin.Context) {
	id, ok := userParam(c)
	if !ok {
		return
	}
	var in struct {
		IsActive *bool `json:"is_active" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "is_active wajib diisi true atau false")
		return
	}
	u, err := h.auth.SetUserStatus(c, middleware.UserID(c), id, *in.IsActive)
	if err != nil {
		failTarget(c, err)
		return
	}
	msg := "User dinonaktifkan"
	if u.IsActive {
		msg = "User diaktifkan kembali"
	}
	response.OK(c, http.StatusOK, msg, u.View())
}

func (h *Handler) inviteAdmin(c *gin.Context) {
	var in struct {
		Email string `json:"email" binding:"max=254"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid")
		return
	}
	email, ok := models.NormalizeEmail(in.Email)
	if !ok {
		response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "Format email tidak valid")
		return
	}
	inv, err := h.auth.InviteAdmin(c, middleware.UserID(c), email)
	if err != nil {
		failTarget(c, err)
		return
	}
	response.OK(c, http.StatusCreated, "Undangan dikirim ke "+email, inv)
}

func (h *Handler) acceptInvitation(c *gin.Context) {
	var in models.AcceptInvitationInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid")
		return
	}
	if errs := in.Normalize(); len(errs) > 0 {
		response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "Data akun belum lengkap", errs...)
		return
	}
	s, err := h.auth.AcceptInvitation(c, in)
	if errors.Is(err, services.ErrInvalidToken) {
		response.Fail(c, http.StatusGone, "INVALID_INVITATION", "Undangan ini tidak berlaku lagi. Minta admin mengirim undangan baru.")
		return
	}
	if err != nil {
		failTarget(c, err)
		return
	}
	h.session(c, http.StatusCreated, "Akun co-admin dibuat", s)
}

// lookupUsers dipakai booking-service untuk nama dan status akun.
func (h *Handler) lookupUsers(c *gin.Context) {
	ids := strings.Split(c.Query("ids"), ",")
	for _, id := range ids {
		if !uuidRe.MatchString(id) {
			response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "ids harus daftar UUID")
			return
		}
	}
	list, err := h.auth.Lookup(c, ids)
	if err != nil {
		response.Internal(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", list)
}

// userIDs memetakan email ke ID akun untuk seed service lain. Email dikirim di body, supaya tidak tercatat di log.
func (h *Handler) userIDs(c *gin.Context) {
	var in struct {
		Emails []string `json:"emails" binding:"required,max=50"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_BODY", "emails wajib diisi, maksimal 50")
		return
	}
	ids, err := h.auth.IDsByEmail(c, in.Emails)
	if err != nil {
		response.Internal(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", ids)
}

// checkSession dipanggil api-gateway, tidak diteruskan ke publik.
func (h *Handler) checkSession(c *gin.Context) {
	gate, err := h.auth.CheckAccess(c, strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer "))
	if errors.Is(err, services.ErrSessionReplaced) {
		failReplaced(c)
		return
	}
	if errors.Is(err, services.ErrInvalidToken) {
		response.Fail(c, http.StatusUnauthorized, "INVALID_TOKEN", "Sesi tidak berlaku lagi, silakan login lagi")
		return
	}
	if err != nil {
		response.Internal(c, err)
		return
	}
	if gate != "" { // Dibaca api-gateway dan frontend untuk menutup /admin/*.
		c.Header("X-Admin-Gate", gate)
	}
	c.Status(http.StatusNoContent)
}

var uuidRe = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)

// userParam memakai huruf kecil supaya perbandingan dengan ID admin yang login tidak bisa diakali.
func userParam(c *gin.Context) (string, bool) {
	id := strings.ToLower(c.Param("id"))
	if !uuidRe.MatchString(id) {
		failTarget(c, repository.ErrNotFound)
		return "", false
	}
	return id, true
}

// failTarget seperti failUser, tetapi untuk akun lain: tidak ditemukan berarti 404, bukan sesi berakhir.
func failTarget(c *gin.Context, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		response.Fail(c, http.StatusNotFound, "USER_NOT_FOUND", "User tidak ditemukan")
	case errors.Is(err, services.ErrOwnAccount):
		response.Fail(c, http.StatusConflict, "OWN_ACCOUNT", "Kamu tidak bisa menonaktifkan atau mengganti role akunmu sendiri")
	case errors.Is(err, services.ErrSuperadmin):
		response.Fail(c, http.StatusForbidden, "SUPERADMIN_PROTECTED", "Akun superadmin tidak bisa dinonaktifkan atau diganti rolenya")
	case errors.Is(err, services.ErrNotAllowed):
		response.Fail(c, http.StatusForbidden, "FORBIDDEN", "Co-admin tidak bisa mengelola akun admin lain. Minta superadmin melakukannya.")
	case errors.Is(err, services.ErrInviteOnly):
		response.Fail(c, http.StatusUnprocessableEntity, "INVITE_ONLY", "Admin baru hanya bisa ditambahkan lewat undangan")
	case errors.Is(err, services.ErrSync):
		logger.Note(c.Writer, "status user belum diterapkan: "+err.Error())
		response.Fail(c, http.StatusBadGateway, "UPSTREAM_UNAVAILABLE", "Status belum diubah karena layanan lain tidak merespons. Coba lagi.")
	case errors.Is(err, services.ErrMail):
		logger.Note(c.Writer, "undangan gagal dikirim: "+err.Error())
		response.Fail(c, http.StatusBadGateway, "MAIL_FAILED", "Email undangan gagal dikirim. Coba lagi.")
	case errors.Is(err, repository.ErrUsernameTaken):
		response.Fail(c, http.StatusConflict, "USERNAME_TAKEN", "Username ini sudah dipakai akun lain")
	case errors.Is(err, repository.ErrEmailTaken):
		response.Fail(c, http.StatusConflict, "EMAIL_TAKEN", "Email ini sudah dipakai akun lain")
	default:
		failUser(c, err)
	}
}

func failUser(c *gin.Context, err error) {
	if mismatch := services.CountryError(""); errors.As(err, &mismatch) {
		response.Fail(c, http.StatusBadRequest, "VALIDATION", "Negara akun, nomor telepon, dan dokumen harus sama", mismatch.Error())
		return
	}
	switch {
	case errors.Is(err, repository.ErrNotFound):
		response.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Akun tidak ditemukan")
	case errors.Is(err, repository.ErrEmailTaken):
		response.Fail(c, http.StatusConflict, "EMAIL_TAKEN", "Email ini sudah dipakai akun lain")
	case errors.Is(err, services.ErrUsernameFixed):
		response.Fail(c, http.StatusForbidden, "USERNAME_LOCKED", "Username superadmin permanen dan tidak bisa diubah")
	case errors.Is(err, services.ErrNameLocked):
		response.Fail(c, http.StatusForbidden, "NAME_LOCKED", "Nama asli terkunci karena identitasmu sudah terverifikasi. Hubungi admin untuk mengubahnya.")
	// 422, bukan 401: sesinya masih sah, hanya isian password yang salah.
	case errors.Is(err, services.ErrWrongPassword):
		response.Fail(c, http.StatusUnprocessableEntity, "WRONG_PASSWORD", "Password saat ini salah")
	case errors.Is(err, services.ErrSamePassword):
		response.Fail(c, http.StatusUnprocessableEntity, "SAME_PASSWORD", "Password baru harus berbeda dari yang lama")
	default:
		response.Internal(c, err)
	}
}

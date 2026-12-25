package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"lockinspace/auth-service/internal/middleware"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/response"
	"lockinspace/auth-service/internal/services"
)

func (h *Handler) becomeSpaceowner(c *gin.Context) {
	var in models.SpaceownerInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid")
		return
	}
	s, err := h.auth.BecomeSpaceowner(c, middleware.UserID(c), in)
	var invalid services.InvalidError
	switch {
	case err == nil:
		response.OK(c, http.StatusOK, "Mode space owner aktif", s)
	case errors.As(err, &invalid):
		response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "Data space owner belum lengkap", invalid...)
	case errors.Is(err, services.ErrInactive):
		response.Fail(c, http.StatusForbidden, "ACCOUNT_INACTIVE", "Akun ini dinonaktifkan. Hubungi admin LockinSpace.")
	default:
		failUser(c, err)
	}
}

type avatarView struct {
	AvatarURL *string `json:"avatar_url"`
}

// uploadAvatar menerima satu gambar (multipart, field "file").
func (h *Handler) uploadAvatar(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, services.MaxAvatarBytes+(1<<20))
	reader, err := c.Request.MultipartReader()
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_BODY", "Kirim foto sebagai multipart/form-data")
		return
	}
	part, err := reader.NextPart()
	if err != nil || part.FormName() != "file" {
		response.Fail(c, http.StatusBadRequest, "INVALID_BODY", "Field file wajib diisi")
		return
	}
	url, err := h.auth.SetAvatar(c, middleware.UserID(c), part.FileName(), part)
	var tooLarge *http.MaxBytesError
	switch {
	case err == nil:
		response.OK(c, http.StatusOK, "Foto profil disimpan", avatarView{&url})
	case errors.Is(err, services.ErrAvatarType):
		response.Fail(c, http.StatusUnsupportedMediaType, "AVATAR_TYPE", "Foto profil harus JPG, PNG, atau WebP")
	case errors.Is(err, services.ErrAvatarSize), errors.As(err, &tooLarge):
		response.Fail(c, http.StatusRequestEntityTooLarge, "AVATAR_TOO_LARGE", "Ukuran foto profil maksimal 5 MB")
	default:
		failUser(c, err)
	}
}

func (h *Handler) deleteAvatar(c *gin.Context) {
	if err := h.auth.RemoveAvatar(c, middleware.UserID(c)); err != nil {
		failUser(c, err)
		return
	}
	response.OK(c, http.StatusOK, "Foto profil dihapus", avatarView{})
}

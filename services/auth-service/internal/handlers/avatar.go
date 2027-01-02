package handlers

import (
	"errors"
	"mime/multipart"
	"net/http"

	"github.com/gin-gonic/gin"

	"lockinspace/auth-service/internal/middleware"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/response"
	"lockinspace/auth-service/internal/services"
)

func (h *Handler) becomeSpaceowner(c *gin.Context) {
	var in models.SpaceownerInput
	if !bindInbox(c, &in) {
		return
	}
	s, err := h.auth.BecomeSpaceowner(c, middleware.UserID(c), in)
	h.partnerReply(c, "Mode space owner aktif", s, err)
}

// enableCapabilities mengaktifkan satu atau beberapa jenis hosting.
func (h *Handler) enableCapabilities(c *gin.Context) {
	var in struct {
		models.SpaceownerInput
		Capabilities []string `json:"capabilities" binding:"max=10"`
	}
	if !bindInbox(c, &in) {
		return
	}
	s, err := h.auth.BecomePartner(c, middleware.UserID(c), in.Capabilities, in.SpaceownerInput)
	h.partnerReply(c, "Fitur hosting aktif", s, err)
}

func (h *Handler) partnerReply(c *gin.Context, ok string, s services.Session, err error) {
	var invalid services.InvalidError
	switch {
	case err == nil:
		h.session(c, http.StatusOK, ok, s)
	case errors.As(err, &invalid):
		response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "Data space owner belum lengkap", invalid...)
	case errors.Is(err, services.ErrInactive):
		response.Fail(c, http.StatusForbidden, "ACCOUNT_INACTIVE", "Akun ini dinonaktifkan. Hubungi admin LockinSpace.")
	case errors.Is(err, services.ErrEmailUnverified):
		response.Fail(c, http.StatusForbidden, "EMAIL_UNVERIFIED", "Verifikasi email dulu sebelum menjadi space owner")
	case errors.Is(err, services.ErrPhoneUnverified):
		response.Fail(c, http.StatusForbidden, "PHONE_UNVERIFIED", "Verifikasi nomor WhatsApp dulu sebelum menjadi space owner")
	case errors.Is(err, services.ErrKYCMissing):
		response.Fail(c, http.StatusForbidden, "KYC_NOT_SUBMITTED", "Kirim identitas dan foto dulu sebelum menjadi space owner")
	default:
		failUser(c, err)
	}
}

type avatarView struct {
	AvatarURL *string `json:"avatar_url"`
}

// imagePart membaca satu gambar (multipart, field "file"). nil berarti error sudah dikirim.
func imagePart(c *gin.Context, maxBytes int64) *multipart.Part {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes+(1<<20))
	reader, err := c.Request.MultipartReader()
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_BODY", "Kirim foto sebagai multipart/form-data")
		return nil
	}
	part, err := reader.NextPart()
	if err != nil || part.FormName() != "file" {
		response.Fail(c, http.StatusBadRequest, "INVALID_BODY", "Field file wajib diisi")
		return nil
	}
	return part
}

func (h *Handler) uploadAvatar(c *gin.Context) {
	part := imagePart(c, services.MaxAvatarBytes)
	if part == nil {
		return
	}
	url, err := h.auth.SetAvatar(c, middleware.UserID(c), part.FileName(), part)
	var tooLarge *http.MaxBytesError
	switch {
	case err == nil:
		response.OK(c, http.StatusOK, "Foto profil disimpan", avatarView{&url})
	case errors.Is(err, services.ErrImageType):
		response.Fail(c, http.StatusUnsupportedMediaType, "AVATAR_TYPE", "Foto profil harus JPG, PNG, atau WebP")
	case errors.Is(err, services.ErrImageSize), errors.As(err, &tooLarge):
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

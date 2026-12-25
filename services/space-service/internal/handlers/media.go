package handlers

import (
	"errors"
	"mime/multipart"
	"net/http"

	"github.com/gin-gonic/gin"

	"lockinspace/space-service/internal/response"
	"lockinspace/space-service/internal/services"
)

// uploadMedia menerima satu file per request (multipart, field "file") dan langsung mengalirkannya ke disk.
func (h *Handler) uploadMedia(c *gin.Context) {
	part, ok := filePart(c, services.MaxVideoBytes)
	if !ok {
		return
	}
	m, err := h.uploads.Save(part)
	var tooLarge *http.MaxBytesError
	switch {
	case err == nil:
		response.OK(c, http.StatusCreated, "File diunggah", m)
	case errors.Is(err, services.ErrFileType):
		response.Fail(c, http.StatusUnsupportedMediaType, "UNSUPPORTED_TYPE", "Format file harus JPG, PNG, WebP, MP4, atau WebM")
	case errors.Is(err, services.ErrFileSize), errors.As(err, &tooLarge):
		response.Fail(c, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "Ukuran maksimal foto 10 MB dan video 100 MB")
	default:
		response.Internal(c, err)
	}
}

// filePart membuka field "file" dari request multipart, atau menjawab 400.
func filePart(c *gin.Context, limit int64) (*multipart.Part, bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit+(1<<20))
	reader, err := c.Request.MultipartReader()
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_BODY", "Kirim file sebagai multipart/form-data")
		return nil, false
	}
	part, err := reader.NextPart()
	if err != nil || part.FormName() != "file" {
		response.Fail(c, http.StatusBadRequest, "INVALID_BODY", "Field file wajib diisi")
		return nil, false
	}
	return part, true
}

func (h *Handler) serveMedia(c *gin.Context) {
	path, ok := h.uploads.Path(c.Param("name"))
	if !ok {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "File tidak ditemukan")
		return
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "public, max-age=31536000, immutable")
	c.File(path) // Mendukung Range, jadi video bisa di-seek.
}

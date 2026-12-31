package handlers

import (
	"errors"
	"mime/multipart"
	"net/http"
	"slices"
	"strconv"

	"github.com/gin-gonic/gin"

	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
	"lockinspace/booking-service/internal/response"
	"lockinspace/booking-service/internal/services"
	"lockinspace/booking-service/internal/storage"
)

// ComplaintUpload adalah satu-satunya rute yang menerima file, jadi batas body-nya sendiri.
const ComplaintUpload = "/api/v1/bookings/:id/complaint"

const maxComplaintBody = models.MaxEvidencePhotos*models.MaxEvidencePhoto + models.MaxEvidenceVideo + 1<<20

func (h *Handler) complaintRoutes(r *gin.Engine, secret string) {
	member := middleware.Auth(secret)
	r.POST(ComplaintUpload, middleware.Auth(secret, models.RoleCustomer), validID, h.fileComplaint)
	r.GET("/api/v1/complaints", member, h.myComplaints)
	r.POST("/api/v1/complaints/:id/respond", member, validID, h.replyComplaint)
	r.GET("/api/v1/complaints/:id/evidence/:name", member, validID, h.complaintFile)
	admin := middleware.Auth(secret, models.Admins...)
	r.GET("/api/v1/admin/complaints", admin, h.adminComplaints)
	r.PATCH("/api/v1/admin/complaints/:id", admin, validID, h.decideComplaint)
}

func failComplaint(c *gin.Context, err error) {
	var invalid services.InvalidInput
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &invalid):
		response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "Data belum lengkap atau tidak valid", invalid...)
	case errors.As(err, &tooLarge):
		response.Fail(c, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "Ukuran file bukti terlalu besar")
	case errors.Is(err, repository.ErrState):
		response.Fail(c, http.StatusConflict, "COMPLAINT_CLOSED", "Langkah ini sudah tidak bisa dilakukan. Muat ulang halaman.")
	case errors.Is(err, repository.ErrComplaintExists):
		response.Fail(c, http.StatusConflict, "COMPLAINT_EXISTS", "Booking ini sudah pernah dikomplain")
	case errors.Is(err, repository.ErrNotFound), errors.Is(err, storage.ErrNotFound):
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Komplain tidak ditemukan")
	default:
		response.Internal(c, err)
	}
}

func (h *Handler) fileComplaint(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxComplaintBody)
	// File besar dialirkan ke disk sementara, bukan ditahan di memori.
	if err := c.Request.ParseMultipartForm(8 << 20); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			failComplaint(c, err)
		} else {
			response.Fail(c, http.StatusBadRequest, "INVALID_BODY", "Kirim form sebagai multipart/form-data")
		}
		return
	}
	form := c.Request.MultipartForm
	defer form.RemoveAll()
	var opened []multipart.File
	defer func() {
		for _, f := range opened {
			f.Close()
		}
	}()
	uploads := func(field string) (out []services.Upload, err error) {
		// Jumlahnya diperiksa service; di sini cukup dibatasi supaya tidak membuka file tanpa batas.
		for _, header := range form.File[field][:min(len(form.File[field]), models.MaxEvidencePhotos+1)] {
			f, err := header.Open()
			if err != nil {
				return nil, err
			}
			opened = append(opened, f)
			out = append(out, services.Upload{File: f, Size: header.Size})
		}
		return out, nil
	}
	photos, err := uploads("photos")
	videos, errVideo := uploads("video")
	if err = errors.Join(err, errVideo); err != nil {
		failComplaint(c, err)
		return
	}
	amount, _ := strconv.ParseInt(c.Request.PostFormValue("amount"), 10, 64)
	id, err := h.svc.FileComplaint(c, middleware.UserID(c), c.Param("id"), c.Request.PostFormValue("reason"), amount, photos, videos)
	if err != nil {
		failComplaint(c, err)
		return
	}
	response.OK(c, http.StatusCreated, "Komplain dikirim", gin.H{"id": id})
}

func (h *Handler) myComplaints(c *gin.Context) {
	list, err := h.svc.Complaints(c, middleware.UserID(c))
	if err != nil {
		failComplaint(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", list)
}

func (h *Handler) adminComplaints(c *gin.Context) {
	list, err := h.svc.AllComplaints(c)
	if err != nil {
		failComplaint(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", list)
}

func (h *Handler) replyComplaint(c *gin.Context) {
	var in models.ComplaintReply
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "action wajib diisi")
		return
	}
	if err := h.svc.ReplyComplaint(c, middleware.UserID(c), c.Param("id"), in); err != nil {
		failComplaint(c, err)
		return
	}
	response.OK(c, http.StatusOK, "Jawaban disimpan", nil)
}

func (h *Handler) decideComplaint(c *gin.Context) {
	var in models.ComplaintDecision
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "amount wajib diisi")
		return
	}
	if err := h.svc.DecideComplaint(c, middleware.UserID(c), c.Param("id"), in); err != nil {
		failComplaint(c, err)
		return
	}
	response.OK(c, http.StatusOK, "Komplain diputuskan", nil)
}

func (h *Handler) complaintFile(c *gin.Context) {
	name := c.Param("name")
	file, err := h.svc.ComplaintFile(c, middleware.UserID(c), slices.Contains(models.Admins, middleware.Role(c)), c.Param("id"), name)
	if err != nil {
		failComplaint(c, err)
		return
	}
	defer file.Close()
	c.Header("Cache-Control", "private, no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	http.ServeContent(c.Writer, c.Request, name, file.Modified, file)
}

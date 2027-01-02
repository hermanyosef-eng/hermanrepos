package handlers

import (
	"lockinspace/booking-service/internal/storage"
	"slices"
	"mime/multipart"
	"mime"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
	"lockinspace/booking-service/internal/response"
	"lockinspace/booking-service/internal/services"
)

// eventRoutes: daftar publik, pengajuan oleh space owner atau admin, dan peninjauan admin.
func (h *Handler) eventRoutes(r *gin.Engine, secret string) {
	r.GET("/api/v1/events", h.publicEvents)
	r.GET("/api/v1/events/:id", h.publicEvent) // :id di sini berisi slug

	owner := r.Group("/api/v1/owner", middleware.Capability(secret, "events"))
	owner.GET("/events", h.listEvents(false))
	owner.POST("/events", h.createEvent)
	owner.GET("/events/terms", h.eventTerms)
	owner.GET("/events/:id/documents/:name", validID, h.eventDocument)
	owner.DELETE("/events/:id", validID, h.deleteEvent)

	admin := r.Group("/api/v1/admin", middleware.HiddenAdmin(secret))
	admin.GET("/events", h.listEvents(true))
	admin.POST("/events", h.createEvent)
	admin.GET("/events/terms", h.eventTerms)
	admin.GET("/events/:id/documents/:name", validID, h.eventDocument)
	admin.POST("/events/:id/cancel", validID, h.cancelEvent)
	admin.POST("/events/scan", h.scanTicket(true))
	owner.POST("/events/scan", h.scanTicket(false))
	admin.PUT("/events/commission", superadminOnly, h.setEventCommission)
	admin.POST("/events/:id/approve", validID, h.approveEvent)
	admin.POST("/events/:id/reject", validID, h.rejectEvent)
	admin.PUT("/events/:id/pin", validID, h.pinEvent)
	admin.DELETE("/events/:id", validID, h.deleteEvent)
}

func failEvent(c *gin.Context, err error) bool {
	switch {
	case errors.Is(err, services.ErrHostKYC):
		response.Fail(c, http.StatusConflict, "HOST_KYC", "Identitas penyelenggara belum terverifikasi. Setujui verifikasinya dulu.")
	case errors.Is(err, services.ErrEventOverlap), errors.Is(err, repository.ErrOverlap):
		response.Fail(c, http.StatusConflict, "EVENT_OVERLAP", "Ruangan itu sudah terisi di jam acara")
	case errors.Is(err, repository.ErrState):
		response.Fail(c, http.StatusConflict, "EVENT_CLOSED", "Event ini tidak bisa diubah lagi")
	case errors.Is(err, repository.ErrNotFound):
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Event tidak ditemukan")
	default:
		return failOrder(c, err)
	}
	return true
}

func (h *Handler) publicEvents(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", strconv.Itoa(models.EventPageSize)))
	date := c.Query("date")
	if _, err := time.Parse(time.DateOnly, date); date != "" && err != nil {
		date = ""
	}
	list, pages, err := h.svc.PublicEvents(c, date, min(max(page, 1), 10_000), min(max(perPage, 1), 100))
	if !failEvent(c, err) {
		response.OK(c, http.StatusOK, "OK", gin.H{"events": list, "total_pages": pages})
	}
}

func (h *Handler) publicEvent(c *gin.Context) {
	out, err := h.svc.PublicEvent(c, c.Param("id"))
	if !failEvent(c, err) {
		response.OK(c, http.StatusOK, "OK", out)
	}
}

func (h *Handler) listEvents(all bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		organizer := middleware.UserID(c)
		if all {
			organizer = ""
		}
		list, err := h.svc.Events(c, organizer)
		if !failEvent(c, err) {
			response.OK(c, http.StatusOK, "OK", list)
		}
	}
}

func (h *Handler) createEvent(c *gin.Context) {
	in, docs, done, ok := readEvent(c)
	defer done()
	if !ok {
		return
	}
	// Di rute owner, admin tidak lolos middleware; di rute admin, perannya pasti admin.
	role := middleware.Role(c)
	if strings.HasPrefix(c.FullPath(), "/api/v1/owner/") {
		role = models.RoleSpaceowner
	}
	out, errs, err := h.svc.CreateEvent(c, middleware.UserID(c), role, in, docs)
	if len(errs) > 0 {
		response.Fail(c, http.StatusBadRequest, "INVALID_BODY", errs[0])
		return
	}
	if !failEvent(c, err) {
		response.OK(c, http.StatusCreated, "Event disimpan", out)
	}
}

func (h *Handler) approveEvent(c *gin.Context) {
	if !failEvent(c, h.svc.ReviewEvent(c, c.Param("id"), middleware.UserID(c), "")) {
		response.OK(c, http.StatusOK, "Event disetujui", nil)
	}
}

func (h *Handler) rejectEvent(c *gin.Context) {
	var in struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&in)
	reason := strings.TrimSpace(in.Reason)
	if reason == "" || len(reason) > 500 {
		response.Fail(c, http.StatusBadRequest, "INVALID_BODY", "Alasan penolakan wajib diisi")
		return
	}
	if !failEvent(c, h.svc.ReviewEvent(c, c.Param("id"), middleware.UserID(c), reason)) {
		response.OK(c, http.StatusOK, "Event ditolak", nil)
	}
}

func (h *Handler) pinEvent(c *gin.Context) {
	var in struct {
		Pinned bool `json:"pinned"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_BODY", "Jadwal event tidak valid")
		return
	}
	if !failEvent(c, h.svc.PinEvent(c, c.Param("id"), in.Pinned)) {
		response.OK(c, http.StatusOK, "Disimpan", nil)
	}
}

func (h *Handler) deleteEvent(c *gin.Context) {
	if !failEvent(c, h.svc.DeleteEvent(c, c.Param("id"), middleware.UserID(c))) {
		response.OK(c, http.StatusOK, "Event dihapus", nil)
	}
}

// EventUpload dan AdminEventUpload menerima dokumen, jadi batas body-nya sendiri.
const (
	EventUpload      = "/api/v1/owner/events"
	AdminEventUpload = "/api/v1/admin/events"
	maxEventBody     = models.MaxEventDocuments*models.MaxEventDocument + 1<<20
)

// readEvent menerima JSON biasa, atau multipart berisi field "event" (JSON) dan file "documents".
func readEvent(c *gin.Context) (in models.EventInput, docs []services.EventFile, done func(), ok bool) {
	done = func() {}
	bad := func() {
		response.Fail(c, http.StatusBadRequest, "INVALID_BODY", "Jadwal event tidak valid")
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxEventBody)
	if !strings.HasPrefix(c.ContentType(), "multipart/") {
		if err := c.ShouldBindJSON(&in); err != nil {
			bad()
			return
		}
		return in, nil, done, true
	}
	if err := c.Request.ParseMultipartForm(8 << 20); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			response.Fail(c, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "Ukuran dokumen terlalu besar")
		} else {
			bad()
		}
		return
	}
	form := c.Request.MultipartForm
	var opened []multipart.File
	done = func() {
		for _, f := range opened {
			f.Close()
		}
		_ = form.RemoveAll()
	}
	if err := json.Unmarshal([]byte(c.Request.PostFormValue("event")), &in); err != nil {
		bad()
		return
	}
	files := form.File["documents"]
	// Jumlahnya diperiksa service; di sini cukup dibatasi supaya tidak membuka file tanpa batas.
	for _, header := range files[:min(len(files), models.MaxEventDocuments+1)] {
		f, err := header.Open()
		if err != nil {
			response.Internal(c, err)
			return
		}
		opened = append(opened, f)
		docs = append(docs, services.EventFile{Upload: services.Upload{File: f, Size: header.Size}, Name: header.Filename})
	}
	return in, docs, done, true
}

func (h *Handler) eventDocument(c *gin.Context) {
	file, name, err := h.svc.EventDocumentFile(c, middleware.UserID(c), slices.Contains(models.Admins, middleware.Role(c)), c.Param("id"), c.Param("name"))
	if errors.Is(err, storage.ErrNotFound) {
		err = repository.ErrNotFound
	}
	if failEvent(c, err) {
		return
	}
	defer file.Close()
	c.Header("Cache-Control", "private, no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	http.ServeContent(c.Writer, c.Request, c.Param("name"), file.Modified, file)
}

func (h *Handler) eventTerms(c *gin.Context) {
	pct, err := h.svc.TicketCommission(c)
	if !failEvent(c, err) {
		response.OK(c, http.StatusOK, "OK", gin.H{"commission_pct": pct})
	}
}

func (h *Handler) setEventCommission(c *gin.Context) {
	var in struct {
		Percent *int `json:"percent" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		badJSON(c)
		return
	}
	if !failOrder(c, h.svc.SetTicketCommission(c, *in.Percent, middleware.UserID(c))) {
		response.OK(c, http.StatusOK, "Bagi hasil disimpan", nil)
	}
}

func readScan(c *gin.Context) (string, bool) {
	var in struct {
		Token string `json:"token" binding:"required,max=100"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "token wajib diisi")
		return "", false
	}
	return in.Token, true
}

func scanned(c *gin.Context, out models.ScanResult, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		response.Fail(c, http.StatusNotFound, "TICKET_NOT_FOUND", "Tiket tidak ditemukan")
	case errors.Is(err, repository.ErrTicketVoid):
		response.Fail(c, http.StatusConflict, "TICKET_VOID", "Tiket ini sudah tidak berlaku")
	case errors.Is(err, repository.ErrTicketDay):
		response.Fail(c, http.StatusConflict, "TICKET_DAY", "Tiket ini tidak berlaku hari ini")
	case err != nil:
		failWebCheckin(c, err)
	default:
		response.OK(c, http.StatusOK, "OK", out)
	}
}

func (h *Handler) scanTicket(admin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := readScan(c)
		if !ok {
			return
		}
		organizer := middleware.UserID(c)
		if admin {
			organizer = ""
		}
		out, err := h.svc.ScanTicket(c, token, organizer, middleware.UserID(c))
		scanned(c, out, err)
	}
}

func (h *Handler) cancelEvent(c *gin.Context) {
	var in struct {
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		badJSON(c)
		return
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" || len([]rune(reason)) > 500 {
		response.Fail(c, http.StatusBadRequest, "INVALID_BODY", "Alasan pembatalan wajib diisi")
		return
	}
	if !failEvent(c, h.svc.CancelEvent(c, c.Param("id"), middleware.UserID(c), reason)) {
		response.OK(c, http.StatusOK, "Event dibatalkan dan tiket di-refund", nil)
	}
}

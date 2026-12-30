package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"lockinspace/auth-service/internal/middleware"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
	"lockinspace/auth-service/internal/response"
	"lockinspace/auth-service/internal/services"
)

type talentHandler struct{ talent *services.Talent }

// TalentRoutes memasang direktori talent, halaman kelolanya, job request, dan moderasi admin.
func TalentRoutes(r *gin.Engine, talent *services.Talent, jwtSecret string, gate middleware.Gate) {
	h := &talentHandler{talent}
	customer := middleware.Auth(jwtSecret, models.RoleCustomer)
	admin := middleware.Admin(jwtSecret, gate)
	v1 := r.Group("/api/v1")

	v1.GET("/talents", h.list)
	v1.GET("/talents/:slug", h.public)
	v1.POST("/talents/:slug/jobs", customer, h.requestJob)
	v1.POST("/talents/:slug/conversations", customer, h.contact)

	v1.GET("/jobs", customer, h.myJobs)
	v1.PATCH("/jobs/:id/cancel", customer, pathID, h.cancel)

	me := v1.Group("/talent", customer)
	me.GET("/me", h.mine)
	me.PUT("/me", h.save)
	me.POST("/me/submit", h.submit)
	me.PATCH("/me/availability", h.availability)
	me.POST("/photo", h.photo)
	me.POST("/portfolio/photo", h.portfolioPhoto)
	me.POST("/portfolio/link", h.portfolioLink)
	me.DELETE("/portfolio/:id", pathID, h.removePortfolio)
	me.POST("/packages", h.addPackage)
	me.PUT("/packages/:id", pathID, h.updatePackage)
	me.DELETE("/packages/:id", pathID, h.removePackage)
	me.GET("/me/jobs", h.talentJobs)
	me.PATCH("/me/jobs/:id/status", pathID, h.answer)

	v1.GET("/admin/talents", admin, h.adminList)
	v1.PATCH("/admin/talents/:id/status", admin, pathID, h.moderate)
}

var talentErrors = []struct {
	err    error
	status int
	code   string
	msg    string
}{
	{repository.ErrNotFound, http.StatusNotFound, "NOT_FOUND", "Data tidak ditemukan"},
	{repository.ErrQuota, http.StatusConflict, "TALENT_LIMIT", "Batasnya sudah penuh. Hapus salah satu dulu."},
	{repository.ErrDuplicate, http.StatusConflict, "JOB_EXISTS", "Permintaan untuk paket dan tanggal ini sudah ada"},
	{repository.ErrState, http.StatusConflict, "STATUS_CHANGED", "Statusnya sudah berubah. Muat ulang halaman."},
	{services.ErrNotCustomer, http.StatusForbidden, "FORBIDDEN", "Akun admin tidak bisa menjadi talent"},
	{services.ErrEmailUnverified, http.StatusForbidden, "EMAIL_UNVERIFIED", "Verifikasi email dulu"},
	{services.ErrPhoneUnverified, http.StatusForbidden, "PHONE_UNVERIFIED", "Verifikasi nomor WhatsApp dulu"},
	{services.ErrKYCMissing, http.StatusForbidden, "KYC_REQUIRED", "Identitas belum dikirim atau belum terverifikasi"},
	{services.ErrTalentIncomplete, http.StatusUnprocessableEntity, "PROFILE_INCOMPLETE", "Tambahkan foto dan minimal satu paket dulu"},
	{services.ErrTalentFull, http.StatusConflict, "TALENT_FULL", "Talent ini sedang penuh"},
	{services.ErrOwnTalent, http.StatusConflict, "OWN_TALENT", "Ini profilmu sendiri"},
	{services.ErrForbiddenStep, http.StatusConflict, "STEP_NOT_ALLOWED", "Langkah ini tidak bisa dilakukan untuk tanggal job tersebut"},
	{services.ErrImageType, http.StatusUnsupportedMediaType, "IMAGE_TYPE", "Foto harus JPG, PNG, atau WebP"},
	{services.ErrImageSize, http.StatusRequestEntityTooLarge, "IMAGE_TOO_LARGE", "Ukuran foto maksimal 5 MB"},
}

func replyTalent(c *gin.Context, status int, msg string, data any, err error) {
	var invalid services.InvalidError
	var tooLarge *http.MaxBytesError
	switch {
	case err == nil:
		response.OK(c, status, msg, data)
		return
	case errors.As(err, &invalid):
		response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "Data belum sesuai", invalid...)
		return
	case errors.As(err, &tooLarge):
		err = services.ErrImageSize
	}
	for _, e := range talentErrors {
		if errors.Is(err, e.err) {
			response.Fail(c, e.status, e.code, e.msg)
			return
		}
	}
	response.Internal(c, err)
}

func (h *talentHandler) list(c *gin.Context) {
	number := func(key string) int64 {
		n, _ := strconv.ParseInt(c.Query(key), 10, 64)
		return max(n, 0)
	}
	out, err := h.talent.Directory(c, models.TalentFilter{Category: c.Query("category"), City: c.Query("city"),
		MinPrice: number("min_price"), MaxPrice: number("max_price"), Page: int(min(number("page"), 1000))})
	replyTalent(c, http.StatusOK, "OK", out, err)
}

func (h *talentHandler) public(c *gin.Context) {
	out, err := h.talent.Public(c, c.Param("slug"))
	replyTalent(c, http.StatusOK, "OK", out, err)
}

func (h *talentHandler) mine(c *gin.Context) {
	out, err := h.talent.Mine(c, middleware.UserID(c))
	replyTalent(c, http.StatusOK, "OK", out, err)
}

func (h *talentHandler) save(c *gin.Context) {
	var in models.TalentInput
	if bindInbox(c, &in) {
		out, err := h.talent.Save(c, middleware.UserID(c), in)
		replyTalent(c, http.StatusOK, "Profil disimpan", out, err)
	}
}

// done mengirim profil terbaru setelah sebuah perubahan, supaya halaman tidak perlu memintanya lagi.
func (h *talentHandler) done(c *gin.Context, msg string, err error) {
	var out models.TalentDetail
	if err == nil {
		out, err = h.talent.Mine(c, middleware.UserID(c))
	}
	replyTalent(c, http.StatusOK, msg, out, err)
}

func (h *talentHandler) submit(c *gin.Context) {
	h.done(c, "Profil dikirim ke admin", h.talent.Submit(c, middleware.UserID(c)))
}

func (h *talentHandler) availability(c *gin.Context) {
	var in struct {
		Availability string `json:"availability"`
	}
	if bindInbox(c, &in) {
		h.done(c, "Status disimpan", h.talent.SetAvailability(c, middleware.UserID(c), in.Availability))
	}
}

func (h *talentHandler) photo(c *gin.Context) {
	if part := imagePart(c, services.MaxAvatarBytes); part != nil {
		h.done(c, "Foto disimpan", h.talent.SetPhoto(c, middleware.UserID(c), part.FileName(), part))
	}
}

func (h *talentHandler) portfolioPhoto(c *gin.Context) {
	if part := imagePart(c, services.MaxAvatarBytes); part != nil {
		h.done(c, "Foto ditambahkan", h.talent.AddPortfolioImage(c, middleware.UserID(c), part.FileName(), part))
	}
}

func (h *talentHandler) portfolioLink(c *gin.Context) {
	var in models.PortfolioLinkInput
	if bindInbox(c, &in) {
		h.done(c, "Link ditambahkan", h.talent.AddPortfolioLink(c, middleware.UserID(c), in))
	}
}

func (h *talentHandler) removePortfolio(c *gin.Context) {
	h.done(c, "Portofolio dihapus", h.talent.RemovePortfolio(c, middleware.UserID(c), c.Param("id")))
}

func (h *talentHandler) addPackage(c *gin.Context) {
	var in models.PackageInput
	if bindInbox(c, &in) {
		h.done(c, "Paket ditambahkan", h.talent.AddPackage(c, middleware.UserID(c), in))
	}
}

func (h *talentHandler) updatePackage(c *gin.Context) {
	var in models.PackageInput
	if bindInbox(c, &in) {
		h.done(c, "Paket disimpan", h.talent.UpdatePackage(c, middleware.UserID(c), c.Param("id"), in))
	}
}

func (h *talentHandler) removePackage(c *gin.Context) {
	h.done(c, "Paket dihapus", h.talent.RemovePackage(c, middleware.UserID(c), c.Param("id")))
}

func (h *talentHandler) requestJob(c *gin.Context) {
	var in models.JobInput
	if !bindInbox(c, &in) {
		return
	}
	if !uuidRe.MatchString(in.PackageID) {
		replyTalent(c, 0, "", nil, repository.ErrNotFound)
		return
	}
	out, err := h.talent.RequestJob(c, middleware.UserID(c), c.Param("slug"), in)
	replyTalent(c, http.StatusCreated, "Permintaan job terkirim", out, err)
}

func (h *talentHandler) contact(c *gin.Context) {
	out, err := h.talent.Contact(c, middleware.UserID(c), c.Param("slug"))
	replyTalent(c, http.StatusOK, "OK", out, err)
}

func (h *talentHandler) myJobs(c *gin.Context) {
	out, err := h.talent.CustomerJobs(c, middleware.UserID(c))
	replyTalent(c, http.StatusOK, "OK", out, err)
}

func (h *talentHandler) talentJobs(c *gin.Context) {
	out, err := h.talent.TalentJobs(c, middleware.UserID(c))
	replyTalent(c, http.StatusOK, "OK", out, err)
}

func (h *talentHandler) cancel(c *gin.Context) {
	replyTalent(c, http.StatusOK, "Job dibatalkan", nil, h.talent.Cancel(c, middleware.UserID(c), c.Param("id")))
}

type statusInput struct {
	Status string `json:"status"`
	Reason string `json:"reason"`
}

func (h *talentHandler) answer(c *gin.Context) {
	var in statusInput
	if bindInbox(c, &in) {
		replyTalent(c, http.StatusOK, "Status job disimpan", nil, h.talent.Answer(c, middleware.UserID(c), c.Param("id"), in.Status, in.Reason))
	}
}

func (h *talentHandler) adminList(c *gin.Context) {
	out, err := h.talent.AdminList(c, c.Query("status"))
	replyTalent(c, http.StatusOK, "OK", out, err)
}

func (h *talentHandler) moderate(c *gin.Context) {
	var in statusInput
	if bindInbox(c, &in) {
		replyTalent(c, http.StatusOK, "Status profil disimpan", nil, h.talent.Moderate(c, c.Param("id"), in.Status, in.Reason))
	}
}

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
	v1.GET("/talents/showcase", h.showcase)
	v1.GET("/talents/:slug", h.public)
	v1.POST("/talents/:slug/jobs", customer, h.requestJob)
	v1.POST("/talents/:slug/conversations", customer, h.contact)

	v1.GET("/jobs", customer, h.myJobs)
	v1.PATCH("/jobs/:id/cancel", customer, pathID, h.cancel)
	v1.POST("/jobs/:id/review", customer, pathID, h.review)

	me := v1.Group("/talent", customer)
	me.GET("/me", h.mine)
	me.PUT("/me", h.save)
	me.POST("/me/submit", h.submit)
	me.GET("/fee", h.fee)
	me.POST("/verification", middleware.PIN(jwtSecret), h.buyVerified)
	me.PATCH("/me/availability", h.availability)
	me.POST("/photo", h.photo)
	me.POST("/portfolio/photo", h.portfolioPhoto)
	me.POST("/certificates", h.addCertificate)
	me.DELETE("/certificates/:id", pathID, h.removeCertificate)
	me.POST("/portfolio/link", h.portfolioLink)
	me.DELETE("/portfolio/:id", pathID, h.removePortfolio)
	me.POST("/packages", h.addPackage)
	me.PUT("/packages/:id", pathID, h.updatePackage)
	me.DELETE("/packages/:id", pathID, h.removePackage)
	me.GET("/me/jobs", h.talentJobs)
	me.PATCH("/me/jobs/:id/status", pathID, h.answer)

	v1.GET("/talent-certificates/:id/file", middleware.Auth(jwtSecret), pathID, h.certificateFile)
	v1.PATCH("/admin/talents/certificates/:certificate/status", admin, h.decideCertificate)
	v1.GET("/admin/talents", admin, h.adminList)
	v1.GET("/admin/talents/reviews", admin, h.adminReviews)
	v1.PATCH("/admin/talents/reviews/:review/status", admin, h.moderateReview)
	v1.GET("/admin/talents/fees", admin, h.fees)
	v1.PUT("/admin/talents/fees", admin, h.setFee)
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
	{repository.ErrFeeChanged, http.StatusConflict, "FEE_CHANGED", "Tarifnya baru saja berubah. Muat ulang halaman."},
	{repository.ErrNotDue, http.StatusConflict, "VERIFIED_ACTIVE", "Badge verified masih berlaku. Perpanjangan dibuka 30 hari sebelum habis."},
	{repository.ErrInsufficient, http.StatusConflict, "INSUFFICIENT_BALANCE", "Saldo tidak cukup. Isi saldo dulu."},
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

func (h *talentHandler) showcase(c *gin.Context) {
	out, err := h.talent.Showcase(c)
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

func (h *talentHandler) fee(c *gin.Context) {
	out, err := h.talent.Fee(c, middleware.UserID(c))
	replyTalent(c, http.StatusOK, "OK", out, err)
}

func (h *talentHandler) buyVerified(c *gin.Context) {
	var in struct {
		Amount int64 `json:"amount"`
	}
	if bindInbox(c, &in) {
		h.done(c, "Badge verified aktif satu tahun", h.talent.BuyVerified(c, middleware.UserID(c), in.Amount))
	}
}

func (h *talentHandler) fees(c *gin.Context) {
	out, err := h.talent.Fees(c)
	replyTalent(c, http.StatusOK, "OK", out, err)
}

func (h *talentHandler) setFee(c *gin.Context) {
	var in models.TalentFee
	if bindInbox(c, &in) {
		replyTalent(c, http.StatusOK, "Tarif disimpan", nil, h.talent.SetFee(c, middleware.UserID(c), in.Currency, in.Amount))
	}
}

func (h *talentHandler) review(c *gin.Context) {
	var in models.ReviewInput
	if bindInbox(c, &in) {
		replyTalent(c, http.StatusOK, "Ulasan disimpan", nil, h.talent.Review(c, middleware.UserID(c), c.Param("id"), in))
	}
}

// addCertificate menerima multipart: title, issuer, lalu file.
func (h *talentHandler) addCertificate(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, services.MaxAvatarBytes+(1<<20))
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_BODY", "Field file wajib diisi")
		return
	}
	defer file.Close()
	in := models.CertificateInput{Title: c.Request.FormValue("title"), Issuer: c.Request.FormValue("issuer")}
	h.done(c, "Sertifikasi dikirim ke admin", h.talent.AddCertificate(c, middleware.UserID(c), header.Filename, file, in))
}

func (h *talentHandler) removeCertificate(c *gin.Context) {
	h.done(c, "Sertifikasi dihapus", h.talent.RemoveCertificate(c, middleware.UserID(c), c.Param("id")))
}

func (h *talentHandler) certificateFile(c *gin.Context) {
	file, name, err := h.talent.CertificateFile(c, middleware.UserID(c), middleware.Role(c), c.Param("id"))
	if err != nil {
		replyTalent(c, 0, "", nil, err)
		return
	}
	defer file.Close()
	c.Header("Cache-Control", "private, no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	http.ServeContent(c.Writer, c.Request, name, file.Modified, file)
}

func (h *talentHandler) decideCertificate(c *gin.Context) {
	if !uuidRe.MatchString(c.Param("certificate")) {
		replyTalent(c, 0, "", nil, repository.ErrNotFound)
		return
	}
	var in statusInput
	if bindInbox(c, &in) {
		replyTalent(c, http.StatusOK, "Keputusan disimpan", nil, h.talent.DecideCertificate(c, middleware.UserID(c), c.Param("certificate"), in.Status, in.Reason))
	}
}

func (h *talentHandler) adminReviews(c *gin.Context) {
	out, err := h.talent.AllReviews(c)
	replyTalent(c, http.StatusOK, "OK", out, err)
}

func (h *talentHandler) moderateReview(c *gin.Context) {
	if !uuidRe.MatchString(c.Param("review")) {
		replyTalent(c, 0, "", nil, repository.ErrNotFound)
		return
	}
	var in statusInput
	if bindInbox(c, &in) {
		replyTalent(c, http.StatusOK, "Ulasan diperbarui", nil, h.talent.ModerateReview(c, middleware.UserID(c), c.Param("review"), in.Status, in.Reason))
	}
}

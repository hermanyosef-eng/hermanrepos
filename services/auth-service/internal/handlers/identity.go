package handlers

import (
	"cmp"
	"errors"
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"

	"lockinspace/auth-service/internal/logger"
	"lockinspace/auth-service/internal/middleware"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
	"lockinspace/auth-service/internal/response"
	"lockinspace/auth-service/internal/services"
	"lockinspace/auth-service/internal/storage"
)

type identityHandler struct{ identity *services.Identity }

// IdentityRoutes memasang endpoint OTP, KYC, dan rekening bank.
func IdentityRoutes(r *gin.Engine, identity *services.Identity, jwtSecret string, gate middleware.Gate) {
	h := &identityHandler{identity}
	login := middleware.Auth(jwtSecret)
	member := middleware.Auth(jwtSecret, models.RoleCustomer, models.RoleSpaceowner)
	// Superadmin tidak perlu KYC.
	applicant := middleware.Auth(jwtSecret, models.RoleCustomer, models.RoleSpaceowner, models.RoleCoAdmin)
	admin := middleware.Admin(jwtSecret, gate)
	v1 := r.Group("/api/v1")

	v1.POST("/auth/otp/send", login, h.sendOTP)
	v1.POST("/auth/otp/verify", login, h.verifyOTP)

	v1.POST("/kyc/files", applicant, h.uploadKYCFile)
	v1.GET("/kyc/files/:name", login, h.kycFile)
	v1.POST("/kyc/submit", applicant, h.submitKYC)
	v1.POST("/kyc/ocr", applicant, h.readKTP)
	v1.GET("/kyc/me", login, h.myKYC)
	v1.GET("/admin/kyc", admin, h.kycQueue)
	v1.PATCH("/admin/kyc/:id/review", admin, pathID, h.reviewKYC)
	v1.GET("/admin/verifications/:id/ktp-file", admin, pathID, h.adminKYCFile)
	v1.POST("/admin/verifications/:id/archive-file", admin, pathID, h.archivedKYCFile)
	v1.POST("/admin/verifications/:id/approve", admin, pathID, h.decideKYC(models.KYCVerified))
	v1.POST("/admin/verifications/:id/reject", admin, pathID, h.decideKYC(models.KYCRejected))

	v1.GET("/banks", h.banks)
	v1.POST("/bank-accounts/link", member, middleware.PIN(jwtSecret), h.linkBank)
	v1.GET("/bank-accounts/me", member, h.bankAccounts)
	v1.DELETE("/bank-accounts/:id", member, pathID, middleware.PIN(jwtSecret), h.deleteBank)
	// Dipakai booking-service saat owner menarik saldo; tidak diteruskan api-gateway.
	r.GET("/internal/users/:id/bank-account", middleware.Internal(jwtSecret), pathID, h.payoutAccount)
}

func (h *identityHandler) payoutAccount(c *gin.Context) {
	account, err := h.identity.PayoutAccount(c, c.Param("id"))
	replyIdentity(c, http.StatusOK, "OK", account, err)
}

var otpCodeRe = regexp.MustCompile(`^[0-9]{6}$`)

func validChannel(s string) bool { return s == models.ChannelEmail || s == models.ChannelWhatsApp }

func (h *identityHandler) sendOTP(c *gin.Context) {
	var in struct {
		Channel string `json:"channel"`
	}
	if err := c.ShouldBindJSON(&in); err != nil || !validChannel(in.Channel) {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "channel harus email atau whatsapp")
		return
	}
	sent, err := h.identity.SendOTP(c, middleware.UserID(c), in.Channel)
	replyIdentity(c, http.StatusOK, "Kode dikirim", sent, err)
}

func (h *identityHandler) verifyOTP(c *gin.Context) {
	var in struct {
		Channel string `json:"channel"`
		Code    string `json:"code" binding:"max=20"`
	}
	if err := c.ShouldBindJSON(&in); err != nil || !validChannel(in.Channel) {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "channel harus email atau whatsapp")
		return
	}
	if !otpCodeRe.MatchString(in.Code) {
		replyIdentity(c, 0, "", nil, services.ErrOTPInvalid)
		return
	}
	u, err := h.identity.VerifyOTP(c, middleware.UserID(c), in.Channel, in.Code)
	replyIdentity(c, http.StatusOK, "Verifikasi berhasil", u.Profile(), err)
}

// uploadKYCFile menerima satu foto. Nama yang dikembalikan dipakai di POST /kyc/submit.
func (h *identityHandler) uploadKYCFile(c *gin.Context) {
	part := imagePart(c, services.MaxKYCBytes)
	if part == nil {
		return
	}
	name, err := h.identity.SaveKYCFile(c, middleware.UserID(c), part.FileName(), part)
	replyIdentity(c, http.StatusCreated, "Foto tersimpan", gin.H{"name": name}, err)
}

func (h *identityHandler) kycFile(c *gin.Context) {
	file, err := h.identity.KYCFile(c, middleware.UserID(c), c.Param("name"), c.ClientIP())
	if err != nil {
		replyIdentity(c, 0, "", nil, err)
		return
	}
	serveIdentityFile(c, c.Param("name"), file)
}

// serveIdentityFile mengirim foto yang sudah didekripsi di memori, tanpa boleh disimpan di cache mana pun.
func serveIdentityFile(c *gin.Context, name string, file storage.File) {
	defer file.Close()
	c.Header("Cache-Control", "no-store, no-cache, must-revalidate, private")
	c.Header("X-Content-Type-Options", "nosniff")
	http.ServeContent(c.Writer, c.Request, name, file.Modified, file)
}

// adminKYCFile: ?part=ktp (bawaan), selfie, front, left, atau right.
func (h *identityHandler) adminKYCFile(c *gin.Context) {
	name, file, err := h.identity.AdminKYCFile(c, middleware.UserID(c), c.Param("id"), c.Query("part"), c.ClientIP())
	if err != nil {
		replyIdentity(c, 0, "", nil, err)
		return
	}
	serveIdentityFile(c, name, file)
}

func (h *identityHandler) archivedKYCFile(c *gin.Context) {
	var in models.ArchiveRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		replyIdentity(c, 0, "", nil, services.InvalidError{models.ArchiveRule})
		return
	}
	in.IP = c.ClientIP()
	name, file, err := h.identity.ArchivedKYCFile(c, middleware.UserID(c), c.Param("id"), in)
	if err != nil {
		replyIdentity(c, 0, "", nil, err)
		return
	}
	serveIdentityFile(c, name, file)
}

func (h *identityHandler) decideKYC(status string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			Reason string `json:"reason" binding:"max=5000"`
		}
		if c.Request.ContentLength != 0 {
			if err := c.ShouldBindJSON(&in); err != nil {
				response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid")
				return
			}
		}
		h.review(c, models.KYCDecision{Status: status, Reason: in.Reason})
	}
}

// readKTP mengisi formulir dari foto KTP yang sudah diupload.
func (h *identityHandler) readKTP(c *gin.Context) {
	var in struct {
		File string `json:"file" binding:"required,max=200"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid")
		return
	}
	data, err := h.identity.ReadKTP(c, middleware.UserID(c), in.File)
	replyIdentity(c, http.StatusOK, "OK", data, err)
}

func (h *identityHandler) submitKYC(c *gin.Context) {
	var in models.KYCInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid")
		return
	}
	k, err := h.identity.SubmitKYC(c, middleware.UserID(c), in)
	if invalid := (services.InvalidError)(nil); errors.As(err, &invalid) {
		response.Fail(c, http.StatusBadRequest, "VALIDATION", "Data belum memenuhi syarat", invalid...)
		return
	}
	if errors.As(err, new(services.CountryError)) {
		failUser(c, err)
		return
	}
	replyIdentity(c, http.StatusCreated, "Data identitas dikirim", k, err)
}

func (h *identityHandler) myKYC(c *gin.Context) {
	k, err := h.identity.MyKYC(c, middleware.UserID(c))
	replyIdentity(c, http.StatusOK, "OK", k, err)
}

func (h *identityHandler) kycQueue(c *gin.Context) {
	status := c.Query("status")
	if !services.ValidKYCStatus(status) {
		response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "status harus PENDING, VERIFIED, atau REJECTED")
		return
	}
	list, err := h.identity.KYCQueue(c, middleware.Role(c), status)
	replyIdentity(c, http.StatusOK, "OK", list, err)
}

func (h *identityHandler) reviewKYC(c *gin.Context) {
	var in models.KYCDecision
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid")
		return
	}
	h.review(c, in)
}

func (h *identityHandler) review(c *gin.Context, in models.KYCDecision) {
	in.IP = c.ClientIP()
	k, err := h.identity.ReviewKYC(c, middleware.UserID(c), c.Param("id"), in)
	msg := "Identitas disetujui"
	if in.Status == models.KYCRejected {
		msg = "Pengajuan ditolak"
	}
	replyIdentity(c, http.StatusOK, msg, k, err)
}

func (h *identityHandler) banks(c *gin.Context) {
	country := cmp.Or(c.Query("country"), models.HomeCountry())
	if !models.ValidCountry(country) {
		response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "country tidak dilayani di sini")
		return
	}
	list, err := h.identity.Banks(c, country)
	replyIdentity(c, http.StatusOK, "OK", list, err)
}

func (h *identityHandler) linkBank(c *gin.Context) {
	var in struct {
		BankCode      string `json:"bank_code" binding:"required,max=20"`
		AccountNumber string `json:"account_number" binding:"required,max=64"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "bank_code dan account_number wajib diisi")
		return
	}
	b, err := h.identity.LinkBankAccount(c, middleware.UserID(c), in.BankCode, in.AccountNumber)
	replyIdentity(c, http.StatusCreated, "Rekening terhubung", b, err)
}

func (h *identityHandler) bankAccounts(c *gin.Context) {
	list, err := h.identity.BankAccounts(c, middleware.UserID(c))
	replyIdentity(c, http.StatusOK, "OK", list, err)
}

func (h *identityHandler) deleteBank(c *gin.Context) {
	err := h.identity.DeleteBankAccount(c, middleware.UserID(c), c.Param("id"))
	replyIdentity(c, http.StatusOK, "Rekening diputus", nil, err)
}

// replyIdentity mengirim data, atau menerjemahkan error ke status HTTP.
func replyIdentity(c *gin.Context, status int, msg string, data any, err error) {
	var invalid services.InvalidError
	var tooLarge *http.MaxBytesError
	fail := func(status int, code, msg string) { response.Fail(c, status, code, msg) }
	switch {
	case err == nil:
		response.OK(c, status, msg, data)
	case errors.As(err, &invalid):
		response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "Data belum memenuhi syarat", invalid...)
	case errors.Is(err, services.ErrDelivery):
		logger.Note(c.Writer, "kode OTP gagal dikirim: "+err.Error())
		fail(http.StatusBadGateway, "OTP_DELIVERY", "Kode gagal dikirim. Coba lagi.")
	case errors.Is(err, services.ErrOTPInvalid):
		fail(http.StatusUnprocessableEntity, "OTP_INVALID", "Kode salah. Periksa lagi.")
	case errors.Is(err, services.ErrOTPExpired):
		fail(http.StatusGone, "OTP_EXPIRED", "Kode sudah tidak berlaku. Minta kode baru.")
	case errors.Is(err, services.ErrOTPLocked):
		fail(http.StatusTooManyRequests, "OTP_LOCKED", "Terlalu banyak kode salah. Minta kode baru.")
	case errors.Is(err, repository.ErrOTPTooSoon):
		fail(http.StatusTooManyRequests, "OTP_TOO_SOON", "Kode baru saja dikirim. Tunggu sebentar sebelum meminta lagi.")
	case errors.Is(err, services.ErrAlreadyVerified):
		fail(http.StatusConflict, "ALREADY_VERIFIED", "Ini sudah terverifikasi")
	case errors.Is(err, services.ErrPhoneMissing):
		fail(http.StatusConflict, "PHONE_MISSING", "Isi nomor telepon dulu")
	case errors.Is(err, services.ErrChannelInactive):
		fail(http.StatusServiceUnavailable, "OTP_CHANNEL_UNAVAILABLE", "Verifikasi nomor telepon belum tersedia")
	case errors.Is(err, services.ErrKYCArchived):
		fail(http.StatusForbidden, "KYC_ARCHIVED", "Foto identitas sudah diarsipkan")
	case errors.Is(err, services.ErrKYCFileDeleted):
		fail(http.StatusGone, "KYC_FILE_DELETED", "Foto sudah dihapus sesudah disetujui")
	case errors.Is(err, repository.ErrKYCDuplicate):
		fail(http.StatusConflict, "KYC_DUPLICATE", "Nomor identitas ini sudah dipakai akun lain")
	case errors.Is(err, services.ErrKYCNotRequired):
		fail(http.StatusForbidden, "KYC_NOT_REQUIRED", "Superadmin tidak perlu verifikasi identitas")
	case errors.Is(err, services.ErrKYCFile):
		fail(http.StatusNotFound, "KYC_FILE_NOT_FOUND", "Foto tidak ditemukan. Upload lagi.")
	case errors.Is(err, services.ErrKYCTooManyFiles):
		fail(http.StatusTooManyRequests, "KYC_TOO_MANY_FILES", "Terlalu banyak foto diupload. Coba lagi besok.")
	case errors.Is(err, services.ErrImageType):
		fail(http.StatusUnsupportedMediaType, "KYC_FILE_TYPE", "Foto harus JPG, PNG, atau WebP")
	case errors.Is(err, services.ErrImageSize), errors.As(err, &tooLarge):
		fail(http.StatusRequestEntityTooLarge, "KYC_FILE_TOO_LARGE", "Ukuran foto maksimal 5 MB")
	case errors.Is(err, repository.ErrKYCActive):
		fail(http.StatusConflict, "KYC_ACTIVE", "Data identitasmu sudah dikirim")
	case errors.Is(err, repository.ErrKYCReviewed):
		fail(http.StatusConflict, "KYC_REVIEWED", "Pengajuan ini sudah diputuskan. Muat ulang halaman.")
	case errors.Is(err, services.ErrNotAllowed):
		fail(http.StatusForbidden, "KYC_NOT_ALLOWED", "Pengajuan ini harus diputuskan superadmin lain")
	case errors.Is(err, services.ErrBankUnknown):
		fail(http.StatusUnprocessableEntity, "BANK_UNKNOWN", "Bank tidak dikenal")
	case errors.Is(err, repository.ErrBankLinked):
		fail(http.StatusConflict, "BANK_LINKED", "Rekening ini sudah terhubung")
	case errors.Is(err, repository.ErrNotFound):
		fail(http.StatusNotFound, "NOT_FOUND", "Data tidak ditemukan")
	default:
		response.Internal(c, err)
	}
}

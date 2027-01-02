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

type communityHandler struct{ community *services.Community }

// CommunityRoutes memasang direktori komunitas, pengelolaan oleh customer, dan persetujuan admin.
func CommunityRoutes(r *gin.Engine, community *services.Community, jwtSecret string, gate middleware.Gate) {
	h := &communityHandler{community}
	customer := middleware.Auth(jwtSecret, models.RoleCustomer)
	admin := middleware.Admin(jwtSecret, gate)
	v1 := r.Group("/api/v1")

	v1.GET("/communities", h.list)
	// gin mewajibkan satu nama parameter per posisi; di rute publik isinya slug.
	v1.GET("/communities/:id", h.public)
	v1.POST("/communities/:id/join", customer, h.requestJoin)
	v1.GET("/communities/:id/membership", customer, h.membership)
	v1.GET("/communities/:id/requests", customer, pathID, h.requests)
	v1.POST("/communities/:id/requests/:member/approve", customer, pathID, h.review(true))
	v1.POST("/communities/:id/requests/:member/reject", customer, pathID, h.review(false))
	v1.POST("/communities/:id/leaders", customer, pathID, h.promote)
	v1.DELETE("/communities/:id/leaders/:member", customer, pathID, h.demote)
	v1.GET("/communities/:id/integrations", customer, pathID, h.integrations)
	v1.PUT("/communities/:id/integrations", customer, pathID, h.saveIntegrations)
	v1.POST("/communities", customer, h.create)
	v1.POST("/communities/join", customer, h.join)
	v1.PUT("/communities/:id", customer, pathID, h.update)
	v1.POST("/communities/:id/cover", customer, pathID, h.cover)
	v1.POST("/communities/:id/invite-member", customer, pathID, h.invite)
	v1.DELETE("/communities/:id/members/:member", customer, pathID, h.removeMember)
	v1.POST("/communities/:id/submit", customer, pathID, h.submit)
	v1.GET("/my-communities", customer, h.mine)
	v1.GET("/my-communities/:id", customer, pathID, h.manage)

	internal := middleware.Internal(jwtSecret)
	r.GET("/internal/communities/:id", internal, pathID, h.reference)
	r.GET("/internal/communities/:id/webhook", internal, pathID, h.webhook)

	v1.GET("/admin/communities", admin, h.adminList)
	v1.POST("/admin/communities/:id/approve", admin, pathID, h.approve)
	v1.POST("/admin/communities/:id/reject", admin, pathID, h.reject)
}

var communityErrors = []struct {
	err    error
	status int
	code   string
	msg    string
}{
	{repository.ErrNotFound, http.StatusNotFound, "NOT_FOUND", "Komunitas tidak ditemukan"},
	{repository.ErrCommunityName, http.StatusConflict, "COMMUNITY_NAME_TAKEN", "Nama komunitas sudah dipakai"},
	{repository.ErrCommunityLimit, http.StatusConflict, "COMMUNITY_LIMIT", "Satu akun paling banyak membuat 5 komunitas"},
	{repository.ErrCommunityFull, http.StatusConflict, "COMMUNITY_FULL", "Komunitas sudah penuh"},
	{repository.ErrAlreadyMember, http.StatusConflict, "ALREADY_MEMBER", "Kamu sudah menjadi anggota komunitas ini"},
	{repository.ErrRequestPending, http.StatusConflict, "REQUEST_PENDING", "Permintaanmu masih menunggu persetujuan"},
	{repository.ErrRequestTooSoon, http.StatusTooManyRequests, "REQUEST_TOO_SOON", "Permintaanmu baru saja ditolak. Coba lagi besok."},
	{services.ErrNotCustomer, http.StatusForbidden, "NOT_CUSTOMER", "Hanya akun customer yang bisa ikut komunitas"},
	{services.ErrNotLeader, http.StatusForbidden, "NOT_LEADER", "Hanya leader yang bisa melakukan ini"},
	{services.ErrCommunityLocked, http.StatusConflict, "COMMUNITY_LOCKED", "Komunitas sedang ditinjau atau sudah tayang"},
	{services.ErrCommunityTooSmall, http.StatusBadRequest, "COMMUNITY_TOO_SMALL", "Komunitas harus punya minimal 2 anggota sebelum diajukan"},
	{services.ErrInviteLimit, http.StatusTooManyRequests, "INVITE_LIMIT", "Jatah undangan hari ini sudah habis"},
	{services.ErrImageType, http.StatusUnprocessableEntity, "INVALID_IMAGE", "Foto harus JPG, PNG, atau WebP"},
	{services.ErrImageSize, http.StatusRequestEntityTooLarge, "IMAGE_TOO_LARGE", "Ukuran foto maksimal 5 MB"},
}

func replyCommunity(c *gin.Context, status int, msg string, data any, err error) {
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
	for _, e := range communityErrors {
		if errors.Is(err, e.err) {
			response.Fail(c, e.status, e.code, e.msg)
			return
		}
	}
	response.Internal(c, err)
}

func (h *communityHandler) list(c *gin.Context) {
	page, _ := strconv.Atoi(c.Query("page"))
	out, err := h.community.Directory(c, models.CommunityFilter{City: c.Query("city"), Category: c.Query("category"), Query: c.Query("q"), Page: min(page, 1000)})
	replyCommunity(c, http.StatusOK, "OK", out, err)
}

func (h *communityHandler) public(c *gin.Context) {
	out, err := h.community.Public(c, c.Param("id"))
	replyCommunity(c, http.StatusOK, "OK", out, err)
}

func (h *communityHandler) create(c *gin.Context) {
	var in models.CommunityInput
	if bindInbox(c, &in) {
		out, err := h.community.Create(c, middleware.UserID(c), in)
		replyCommunity(c, http.StatusCreated, "Komunitas dibuat", out, err)
	}
}

// done membalas komunitas terbaru sesudah perubahan.
func (h *communityHandler) done(c *gin.Context, msg string, err error) {
	var out models.MyCommunity
	if err == nil {
		out, err = h.community.Manage(c, middleware.UserID(c), c.Param("id"))
	}
	replyCommunity(c, http.StatusOK, msg, out, err)
}

func (h *communityHandler) update(c *gin.Context) {
	var in models.CommunityInput
	if bindInbox(c, &in) {
		h.done(c, "Komunitas disimpan", h.community.Update(c, middleware.UserID(c), c.Param("id"), in))
	}
}

func (h *communityHandler) cover(c *gin.Context) {
	if part := imagePart(c, services.MaxAvatarBytes); part != nil {
		h.done(c, "Cover disimpan", h.community.SetCover(c, middleware.UserID(c), c.Param("id"), part.FileName(), part))
	}
}

func (h *communityHandler) invite(c *gin.Context) {
	var in struct {
		Email string `json:"email"`
	}
	if bindInbox(c, &in) {
		err := h.community.Invite(c, middleware.UserID(c), c.Param("id"), in.Email)
		replyCommunity(c, http.StatusOK, "Kalau email itu terdaftar, undangannya sudah dikirim", nil, err)
	}
}

func (h *communityHandler) join(c *gin.Context) {
	var in struct {
		Code string `json:"code" binding:"required,max=64"`
	}
	if bindInbox(c, &in) {
		out, err := h.community.Join(c, middleware.UserID(c), in.Code)
		replyCommunity(c, http.StatusOK, "Anda sudah bergabung", out, err)
	}
}

func (h *communityHandler) removeMember(c *gin.Context) {
	member := c.Param("member")
	if !uuidRe.MatchString(member) {
		replyCommunity(c, 0, "", nil, repository.ErrNotFound)
		return
	}
	err := h.community.RemoveMember(c, middleware.UserID(c), c.Param("id"), member)
	replyCommunity(c, http.StatusOK, "Anggota dikeluarkan", nil, err)
}

func (h *communityHandler) demote(c *gin.Context) {
	member := c.Param("member")
	if !uuidRe.MatchString(member) {
		replyCommunity(c, 0, "", nil, repository.ErrNotFound)
		return
	}
	err := h.community.Demote(c, middleware.UserID(c), c.Param("id"), member)
	replyCommunity(c, http.StatusOK, "Anggota dikeluarkan", nil, err)
}

func (h *communityHandler) submit(c *gin.Context) {
	h.done(c, "Komunitas diajukan", h.community.Submit(c, middleware.UserID(c), c.Param("id")))
}

func (h *communityHandler) mine(c *gin.Context) {
	out, err := h.community.Mine(c, middleware.UserID(c))
	replyCommunity(c, http.StatusOK, "OK", out, err)
}

func (h *communityHandler) manage(c *gin.Context) {
	h.done(c, "OK", nil)
}

func (h *communityHandler) adminList(c *gin.Context) {
	out, err := h.community.AdminList(c, c.Query("status"))
	replyCommunity(c, http.StatusOK, "OK", out, err)
}

func (h *communityHandler) approve(c *gin.Context) {
	replyCommunity(c, http.StatusOK, "Komunitas disetujui", nil, h.community.Approve(c, middleware.UserID(c), c.Param("id")))
}

func (h *communityHandler) reject(c *gin.Context) {
	var in struct {
		Reason string `json:"rejection_reason"`
	}
	if bindInbox(c, &in) {
		replyCommunity(c, http.StatusOK, "Komunitas ditolak", nil, h.community.Reject(c, middleware.UserID(c), c.Param("id"), in.Reason))
	}
}

// reference dipakai booking-service untuk menautkan experience ke komunitas.
func (h *communityHandler) reference(c *gin.Context) {
	out, err := h.community.Reference(c, c.Param("id"), c.Query("user_id"))
	replyCommunity(c, http.StatusOK, "OK", out, err)
}

func (h *communityHandler) requestJoin(c *gin.Context) {
	var in struct {
		Message string `json:"message"`
	}
	if bindInbox(c, &in) {
		out, err := h.community.RequestJoin(c, middleware.UserID(c), c.Param("id"), in.Message)
		replyCommunity(c, http.StatusCreated, "Permintaan terkirim", out, err)
	}
}

func (h *communityHandler) membership(c *gin.Context) {
	out, err := h.community.Membership(c, middleware.UserID(c), c.Param("id"))
	replyCommunity(c, http.StatusOK, "OK", out, err)
}

func (h *communityHandler) requests(c *gin.Context) {
	out, err := h.community.Requests(c, middleware.UserID(c), c.Param("id"))
	replyCommunity(c, http.StatusOK, "OK", out, err)
}

// review: parameter :member di rute ini adalah ID user yang meminta.
func (h *communityHandler) review(approve bool) gin.HandlerFunc {
	msg := "Permintaan ditolak"
	if approve {
		msg = "Anggota disetujui"
	}
	return func(c *gin.Context) {
		applicant := c.Param("member")
		if !uuidRe.MatchString(applicant) {
			replyCommunity(c, 0, "", nil, repository.ErrNotFound)
			return
		}
		replyCommunity(c, http.StatusOK, msg, nil, h.community.Review(c, middleware.UserID(c), c.Param("id"), applicant, approve))
	}
}

func (h *communityHandler) promote(c *gin.Context) {
	var in struct {
		UserID string `json:"user_id" binding:"required,uuid"`
	}
	if bindInbox(c, &in) {
		h.done(c, "Leader ditambahkan", h.community.Promote(c, middleware.UserID(c), c.Param("id"), in.UserID))
	}
}

func (h *communityHandler) integrations(c *gin.Context) {
	out, err := h.community.Integrations(c, middleware.UserID(c), c.Param("id"))
	replyCommunity(c, http.StatusOK, "OK", out, err)
}

func (h *communityHandler) saveIntegrations(c *gin.Context) {
	var in struct {
		Platform string  `json:"webhook_platform"`
		URL      string  `json:"external_webhook_url"`
		Channel  *string `json:"channel_url"`
	}
	if bindInbox(c, &in) {
		out, err := h.community.SaveIntegrations(c, middleware.UserID(c), c.Param("id"), in.Platform, in.URL, in.Channel)
		replyCommunity(c, http.StatusOK, "Integrasi disimpan", out, err)
	}
}

func (h *communityHandler) webhook(c *gin.Context) {
	out, err := h.community.Webhook(c, c.Param("id"))
	replyCommunity(c, http.StatusOK, "OK", out, err)
}

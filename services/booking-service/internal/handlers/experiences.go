package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
	"lockinspace/booking-service/internal/response"
	"lockinspace/booking-service/internal/services"
)

type experienceHandler struct{ svc *services.Experiences }

// ExperienceRoutes memasang daftar publik, booking, dan pengelolaan oleh host (space owner) serta admin.
func ExperienceRoutes(r *gin.Engine, svc *services.Experiences, secret string) {
	h := &experienceHandler{svc}
	v1 := r.Group("/api/v1")
	v1.GET("/experiences", h.list)
	v1.GET("/experiences/:slug", h.detail)
	v1.GET("/experiences/:slug/slots", h.slots)
	v1.GET("/experience-slots/:id/quote", validID, h.quote)

	customer := middleware.Auth(secret, models.RoleCustomer)
	v1.POST("/experiences/bookings", customer, h.book(middleware.PIN(secret)))
	v1.GET("/my-experiences", customer, h.mine)
	v1.GET("/host/communities/:id/listings", customer, validID, func(c *gin.Context) {
		out, err := svc.CommunityListings(c, c.Param("id"), middleware.UserID(c))
		if errors.Is(err, services.ErrNotCommunityLeader) {
			response.Fail(c, http.StatusForbidden, "NOT_LEADER", "Hanya leader yang bisa melakukan ini")
			return
		}
		replyExperience(c, http.StatusOK, "OK", out, err)
	})

	admin := v1.Group("/admin", middleware.HiddenAdmin(secret))
	for _, g := range []struct {
		group *gin.RouterGroup
		admin bool
	}{{v1.Group("/host", middleware.Capability(secret, "experiences")), false}, {admin, true}} {
		actor := func(c *gin.Context) services.ExperienceActor {
			return services.ExperienceActor{UserID: middleware.UserID(c), Admin: g.admin}
		}
		g.group.GET("/experiences", func(c *gin.Context) {
			out, err := svc.List(c, actor(c))
			replyExperience(c, http.StatusOK, "OK", out, err)
		})
		g.group.GET("/experiences/:id", validID, func(c *gin.Context) {
			out, err := svc.Manage(c, actor(c), c.Param("id"))
			replyExperience(c, http.StatusOK, "OK", out, err)
		})
		g.group.POST("/experiences", func(c *gin.Context) { h.save(c, actor(c), "", http.StatusCreated) })
		g.group.PUT("/experiences/:id", validID, func(c *gin.Context) { h.save(c, actor(c), c.Param("id"), http.StatusOK) })
		g.group.POST("/experiences/:id/submit", validID, func(c *gin.Context) {
			replyExperience(c, http.StatusOK, "Experience diajukan", nil, svc.Submit(c, actor(c), c.Param("id")))
		})
		for path, paused := range map[string]bool{"pause": true, "resume": false} {
			g.group.POST("/experiences/:id/"+path, validID, func(c *gin.Context) {
				replyExperience(c, http.StatusOK, "OK", nil, svc.SetPaused(c, actor(c), c.Param("id"), paused))
			})
		}
		g.group.POST("/experiences/:id/slots", validID, func(c *gin.Context) {
			var in models.SlotBatch
			if err := c.ShouldBindJSON(&in); err != nil {
				badJSON(c)
				return
			}
			n, errs, err := svc.AddSlots(c, actor(c), c.Param("id"), in)
			if len(errs) > 0 {
				response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "Data belum sesuai", errs...)
				return
			}
			replyExperience(c, http.StatusCreated, "Jadwal dibuat", gin.H{"created": n}, err)
		})
		g.group.POST("/experience-slots/:id/cancel", validID, func(c *gin.Context) {
			replyExperience(c, http.StatusOK, "Jadwal dibatalkan", nil, svc.CancelSlot(c, actor(c), c.Param("id")))
		})
	}
	admin.POST("/experiences/:id/approve", validID, func(c *gin.Context) {
		replyExperience(c, http.StatusOK, "Experience disetujui", nil, svc.Approve(c, middleware.UserID(c), c.Param("id")))
	})
	admin.POST("/experiences/:id/reject", validID, func(c *gin.Context) {
		var in struct {
			Reason string `json:"reason"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			badJSON(c)
			return
		}
		replyExperience(c, http.StatusOK, "Experience dikembalikan", nil, svc.Reject(c, middleware.UserID(c), c.Param("id"), in.Reason))
	})
}

func replyExperience(c *gin.Context, status int, msg string, data any, err error) {
	switch {
	case err == nil:
		response.OK(c, status, msg, data)
	case errors.Is(err, repository.ErrNotFound):
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Experience tidak ditemukan")
	case errors.Is(err, services.ErrHostKYC):
		response.Fail(c, http.StatusConflict, "HOST_KYC", "Identitas penyelenggara belum terverifikasi. Setujui verifikasinya dulu.")
	case errors.Is(err, repository.ErrSlotFull):
		response.Fail(c, http.StatusConflict, "SLOT_FULL", "Jadwal itu sudah penuh atau tidak dibuka lagi")
	case errors.Is(err, repository.ErrPendingHold):
		response.Fail(c, http.StatusConflict, "PENDING_LIMIT", "Selesaikan dulu pembayaran pesanan experience yang tertunda")
	case errors.Is(err, repository.ErrState):
		response.Fail(c, http.StatusConflict, "EXPERIENCE_CLOSED", "Experience tidak bisa diubah pada status ini")
	case errors.Is(err, services.ErrOwnExperience):
		response.Fail(c, http.StatusForbidden, "OWN_EXPERIENCE", "Kamu tidak bisa membooking experience sendiri")
	default:
		failOrder(c, err)
	}
}

func (h *experienceHandler) list(c *gin.Context) {
	page, _ := strconv.Atoi(c.Query("page"))
	out, err := h.svc.Directory(c, models.ExperienceFilter{City: c.Query("city"), Category: c.Query("category"), Mode: c.Query("mode"), Query: c.Query("q"), Page: min(page, 1000)})
	replyExperience(c, http.StatusOK, "OK", out, err)
}

func (h *experienceHandler) detail(c *gin.Context) {
	out, err := h.svc.Detail(c, c.Param("slug"))
	replyExperience(c, http.StatusOK, "OK", out, err)
}

func (h *experienceHandler) slots(c *gin.Context) {
	out, err := h.svc.MonthSlots(c, c.Param("slug"), c.Query("month"))
	replyExperience(c, http.StatusOK, "OK", out, err)
}

func (h *experienceHandler) quote(c *gin.Context) {
	guests, _ := strconv.Atoi(c.DefaultQuery("guests", "1"))
	price, methods, err := h.svc.Quote(c, c.Param("id"), guests)
	replyExperience(c, http.StatusOK, "OK", gin.H{"price": price, "payment_methods": methods}, err)
}

func (h *experienceHandler) book(pin gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			SlotID string `json:"slot_id" binding:"required,uuid"`
			Guests int    `json:"guests_count"`
			Method string `json:"payment_method" binding:"max=16"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			badJSON(c)
			return
		}
		key := c.GetHeader("Idempotency-Key")
		if key != "" && !keyRe.MatchString(key) {
			response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Idempotency-Key tidak valid")
			return
		}
		if pin(c); c.IsAborted() {
			return
		}
		out, err := h.svc.Book(c, middleware.UserID(c), in.SlotID, in.Guests, in.Method, key)
		replyExperience(c, http.StatusCreated, "Experience dipesan", out, err)
	}
}

func (h *experienceHandler) mine(c *gin.Context) {
	out, err := h.svc.Mine(c, middleware.UserID(c))
	replyExperience(c, http.StatusOK, "OK", out, err)
}

func (h *experienceHandler) save(c *gin.Context, a services.ExperienceActor, id string, status int) {
	var in models.ExperienceInput
	if err := c.ShouldBindJSON(&in); err != nil {
		badJSON(c)
		return
	}
	out, errs, err := h.svc.Save(c, a, id, in)
	if len(errs) > 0 {
		response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "Data belum sesuai", errs...)
		return
	}
	replyExperience(c, status, "Experience disimpan", out, err)
}

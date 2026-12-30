package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/response"
)

// promoRoutes: daftar dan detail promo terbuka untuk umum; menyimpan voucher butuh login customer.
func (h *Handler) promoRoutes(r *gin.Engine, secret string) {
	r.GET("/api/v1/promos", func(c *gin.Context) {
		list, err := h.svc.Promos(c)
		promoReply(c, "OK", list, err)
	})
	r.GET("/api/v1/promos/:code", func(c *gin.Context) {
		p, err := h.svc.Promo(c, c.Param("code"))
		promoReply(c, "OK", p, err)
	})
	saved := r.Group("/api/v1/vouchers/saved", middleware.Auth(secret, models.RoleCustomer))
	saved.GET("", func(c *gin.Context) {
		spaceID := c.Query("space_id")
		if spaceID != "" && !uuidRe.MatchString(spaceID) {
			response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "space_id harus UUID")
			return
		}
		list, err := h.svc.SavedPromos(c, middleware.UserID(c), spaceID)
		promoReply(c, "OK", list, err)
	})
	saved.PUT("/:code", func(c *gin.Context) {
		promoReply(c, "Voucher disimpan", nil, h.svc.SavePromo(c, middleware.UserID(c), c.Param("code")))
	})
	saved.DELETE("/:code", func(c *gin.Context) {
		promoReply(c, "Voucher dihapus dari simpanan", nil, h.svc.UnsavePromo(c, middleware.UserID(c), c.Param("code")))
	})
}

func promoReply(c *gin.Context, msg string, data any, err error) {
	if err != nil {
		failFinance(c, err)
		return
	}
	response.OK(c, http.StatusOK, msg, data)
}

package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"lockinspace/auth-service/internal/middleware"
	"lockinspace/auth-service/internal/response"
	"lockinspace/auth-service/internal/services"
)

// TalentContacts menjawab apakah job antara customer dan talent sudah diterima. Implementasinya repository.Talent.
type TalentContacts interface {
	ContactOpen(ctx context.Context, customerID, talentUserID string) (bool, error)
}

// InboxInternalRoutes menyediakan data akun untuk inbox-service. Tidak diteruskan api-gateway.
func InboxInternalRoutes(r *gin.Engine, auth *services.Auth, talents TalentContacts, jwtSecret string) {
	g := r.Group("/internal", middleware.Internal(jwtSecret))
	// ID dikirim di body, karena daftarnya bisa panjang.
	g.POST("/people", func(c *gin.Context) {
		var in struct {
			IDs []string `json:"ids" binding:"required,max=500"`
		}
		if !bindInbox(c, &in) {
			return
		}
		for _, id := range in.IDs {
			if !uuidRe.MatchString(id) {
				response.Fail(c, http.StatusBadRequest, "INVALID_BODY", "ids harus daftar UUID")
				return
			}
		}
		list, err := auth.People(c, in.IDs)
		replyInternal(c, list, err)
	})
	g.GET("/admins", func(c *gin.Context) {
		list, err := auth.Admins(c)
		replyInternal(c, list, err)
	})
	g.GET("/users/:id/admin-gate", pathID, func(c *gin.Context) {
		code, err := auth.AdminGate(c, c.Param("id"))
		replyInternal(c, code, err)
	})
	g.GET("/talent-contact", func(c *gin.Context) {
		customer, owner := c.Query("customer_id"), c.Query("owner_id")
		if !uuidRe.MatchString(customer) || !uuidRe.MatchString(owner) {
			response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "customer_id dan owner_id harus UUID")
			return
		}
		open, err := talents.ContactOpen(c, customer, owner)
		replyInternal(c, open, err)
	})
}

func replyInternal(c *gin.Context, data any, err error) {
	if err != nil {
		response.Internal(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", data)
}

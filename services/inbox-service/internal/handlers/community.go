package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"lockinspace/inbox-service/internal/middleware"
	"lockinspace/inbox-service/internal/models"
	"lockinspace/inbox-service/internal/response"
	"lockinspace/inbox-service/internal/services"
)

type communityHandler struct{ community *services.Communities }

// CommunityRoutes memasang grup inbox komunitas. Keanggotaan diperiksa ke auth-service di setiap request.
func CommunityRoutes(r *gin.Engine, community *services.Communities, jwtSecret string) {
	h := &communityHandler{community}
	customer := middleware.Auth(jwtSecret, models.RoleCustomer)
	v1 := r.Group("/api/v1/inbox")
	v1.GET("/communities/:id/threads", customer, pathID, h.threads)
	v1.GET("/threads/:id/messages", customer, pathID, h.messages)
	v1.POST("/threads/:id/messages", customer, pathID, h.post)
}

func replyGroup(c *gin.Context, status int, msg string, data any, err error) {
	switch {
	case errors.Is(err, services.ErrReadOnlyThread):
		response.Fail(c, http.StatusForbidden, "THREAD_READ_ONLY", "Thread ini hanya bisa dibaca")
	case errors.Is(err, services.ErrGroupMessage):
		response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "Data belum sesuai", "Pesan 1 sampai 2000 karakter")
	default:
		replyInbox(c, status, msg, data, err)
	}
}

func (h *communityHandler) threads(c *gin.Context) {
	out, err := h.community.Threads(c, middleware.UserID(c), c.Param("id"))
	replyGroup(c, http.StatusOK, "OK", out, err)
}

func (h *communityHandler) messages(c *gin.Context) {
	out, err := h.community.Messages(c, middleware.UserID(c), c.Param("id"))
	replyGroup(c, http.StatusOK, "OK", out, err)
}

func (h *communityHandler) post(c *gin.Context) {
	var in struct {
		Body string `json:"body"`
	}
	if bindInbox(c, &in) {
		out, err := h.community.Post(c, middleware.UserID(c), c.Param("id"), in.Body)
		replyGroup(c, http.StatusCreated, "Pesan terkirim", out, err)
	}
}

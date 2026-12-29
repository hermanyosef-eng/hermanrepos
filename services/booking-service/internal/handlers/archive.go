package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"lockinspace/booking-service/internal/response"
)

// archive: GET /api/v1/admin/archive?kind=bookings|payouts&page=N. Hanya admin, lihat financeRoutes.
func (h *Handler) archive(c *gin.Context) {
	kind := c.DefaultQuery("kind", "bookings")
	if kind != "bookings" && kind != "payouts" {
		response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "kind harus bookings atau payouts")
		return
	}
	send, ok := paged(c, "1")
	if !ok {
		return
	}
	list, err := h.svc.Archived(c, kind)
	if err != nil {
		response.Internal(c, err)
		return
	}
	send()
	response.OK(c, http.StatusOK, "OK", list)
}

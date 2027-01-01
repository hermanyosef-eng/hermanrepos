package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
	"lockinspace/booking-service/internal/response"
)

func (h *Handler) ticketRoutes(r *gin.Engine, secret string) {
	g := r.Group("/api/v1/admissions", middleware.Auth(secret, models.RoleCustomer))
	g.GET("/mine", h.myTickets)
	g.POST("/:id/buy", validID, h.buyTickets(middleware.PIN(secret)))
}

func failTicket(c *gin.Context, err error) bool {
	switch {
	case errors.Is(err, repository.ErrSoldOut):
		response.Fail(c, http.StatusConflict, "SOLD_OUT", "Tiket habis atau sedang tidak dijual")
	case errors.Is(err, repository.ErrSessionRequired):
		response.Fail(c, http.StatusUnprocessableEntity, "SESSION_REQUIRED", "Pilih sesi dulu")
	case errors.Is(err, repository.ErrTicketLimit):
		response.Fail(c, http.StatusUnprocessableEntity, "TICKET_LIMIT", "Paling banyak 5 tiket per akun untuk satu event")
	case errors.Is(err, repository.ErrNotFound):
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Tiket tidak ditemukan")
	default:
		return failOrder(c, err)
	}
	return true
}

func (h *Handler) myTickets(c *gin.Context) {
	out, err := h.svc.MyTickets(c, middleware.UserID(c))
	if !failTicket(c, err) {
		response.OK(c, http.StatusOK, "OK", out)
	}
}

// buyTickets meminta PIN hanya untuk tiket berbayar; RSVP gratis tidak memindahkan uang.
func (h *Handler) buyTickets(pin gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			Quantity int    `json:"quantity"`
			Method   string `json:"payment_method" binding:"max=16"`
			Session  string `json:"session_id" binding:"omitempty,uuid"`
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
		price, err := h.svc.TicketPrice(c, c.Param("id"))
		if failTicket(c, err) {
			return
		}
		if price > 0 {
			if pin(c); c.IsAborted() {
				return
			}
		}
		out, err := h.svc.BuyTickets(c, middleware.UserID(c), c.Param("id"), in.Session, in.Quantity, in.Method, key)
		if !failTicket(c, err) {
			response.OK(c, http.StatusCreated, "Tiket dipesan", out)
		}
	}
}

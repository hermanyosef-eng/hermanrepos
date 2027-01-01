package handlers

import (
	"errors"
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"

	"lockinspace/booking-service/internal/config"
	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/response"
	"lockinspace/booking-service/internal/services"
)

var checkinCodeRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// webCheckinRoutes memasang check-in lewat QR di lokasi (customer yang login) dan portal staf (PIN, tanpa akun).
func (h *Handler) webCheckinRoutes(r *gin.Engine, cfg config.Config) {
	noStore := func(c *gin.Context) {
		c.Header("Cache-Control", "private, no-store")
		if !checkinCodeRe.MatchString(c.Param("code")) {
			failWebCheckin(c, services.ErrCheckinCode)
			c.Abort()
		}
	}
	self := r.Group("/api/v1/checkin/:code", middleware.Auth(cfg.JWTSecret, models.RoleCustomer), noStore)
	self.GET("", h.findSelfCheckin)
	self.POST("", h.selfCheckin)
	staff := r.Group("/api/v1/staff/checkin/:code", noStore)
	staff.POST("/verify", h.staffLogin)
	staff.GET("/bookings", h.staffBookings)
	staff.POST("/bookings/:id", validID, h.staffCheckin)
	staff.POST("/tickets", h.staffScan)
}

func failWebCheckin(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrCheckinCode):
		response.Fail(c, http.StatusNotFound, "CHECKIN_CODE_UNKNOWN", "Link check-in ini tidak dikenal")
	case errors.Is(err, services.ErrNoBookingNow):
		response.Fail(c, http.StatusNotFound, "CHECKIN_NO_BOOKING", "Belum ada booking yang bisa check-in sekarang")
	case errors.Is(err, services.ErrPortalOff):
		response.Fail(c, http.StatusForbidden, "STAFF_PORTAL_OFF", "Portal staf untuk space ini sedang tidak aktif")
	case errors.Is(err, services.ErrPINWrong):
		response.Fail(c, http.StatusUnauthorized, "STAFF_PIN_WRONG", "PIN salah")
	case errors.Is(err, services.ErrPINLocked):
		response.Fail(c, http.StatusTooManyRequests, "STAFF_PIN_LOCKED", "PIN terlalu sering salah. Coba lagi 15 menit lagi.")
	case errors.Is(err, services.ErrStaffSession):
		response.Fail(c, http.StatusUnauthorized, "STAFF_SESSION", "Sesi staf sudah berakhir. Masukkan PIN lagi.")
	default:
		failCheckin(c, err, "NOT_FOUND", "Booking tidak ditemukan")
	}
}

func send(c *gin.Context, msg string, out any, err error) {
	if err != nil {
		failWebCheckin(c, err)
		return
	}
	response.OK(c, http.StatusOK, msg, out)
}

func (h *Handler) findSelfCheckin(c *gin.Context) {
	out, err := h.svc.FindSelfCheckin(c, middleware.UserID(c), c.Param("code"))
	send(c, "OK", out, err)
}

func (h *Handler) selfCheckin(c *gin.Context) {
	out, err := h.svc.DoSelfCheckin(c, middleware.UserID(c), c.Param("code"))
	send(c, "Check-in berhasil", out, err)
}

func (h *Handler) staffLogin(c *gin.Context) {
	var in struct {
		PIN string `json:"pin" binding:"required,max=20"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "pin wajib diisi")
		return
	}
	out, err := h.svc.StaffLogin(c, c.Param("code"), in.PIN)
	send(c, "OK", out, err)
}

func (h *Handler) staffBookings(c *gin.Context) {
	out, err := h.svc.StaffBookings(c, c.Param("code"), c.GetHeader("Authorization"))
	send(c, "OK", out, err)
}

func (h *Handler) staffCheckin(c *gin.Context) {
	out, err := h.svc.StaffCheckin(c, c.Param("code"), c.GetHeader("Authorization"), c.Param("id"))
	send(c, "Check-in berhasil", out, err)
}

func (h *Handler) staffScan(c *gin.Context) {
	token, ok := readScan(c)
	if !ok {
		return
	}
	out, err := h.svc.StaffScan(c, c.Param("code"), c.GetHeader("Authorization"), token)
	scanned(c, out, err)
}

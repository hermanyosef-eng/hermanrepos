// Package handlers memetakan HTTP ke service booking.
package handlers

import (
	"errors"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"lockinspace/booking-service/internal/config"
	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/payment"
	"lockinspace/booking-service/internal/repository"
	"lockinspace/booking-service/internal/response"
	"lockinspace/booking-service/internal/services"
)

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)

var keyRe = regexp.MustCompile(`^[A-Za-z0-9-]{16,64}$`)

type Handler struct {
	svc    *services.Bookings
	locale string         // bahasa dokumen kalau ?lang= kosong
	home   *time.Location // menentukan "bulan ini" di laporan
	secret string         // JWT, untuk rute publik yang mengenali pemiliknya
}

func Routes(r *gin.Engine, svc *services.Bookings, cfg config.Config) {
	h := &Handler{svc, cfg.Region.DefaultLocale, time.UTC, cfg.JWTSecret}
	if loc, err := time.LoadLocation(cfg.Region.Timezone); err == nil {
		h.home = loc
	}
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "booking-service"})
	})
	// api-gateway mengarahkan path ini ke sini, bukan ke space-service, karena jadwal booking ada di sini.
	r.GET("/api/v1/spaces/:id/availability", h.availability)
	member, customer := middleware.Auth(cfg.JWTSecret), middleware.Auth(cfg.JWTSecret, models.RoleCustomer)
	g := r.Group("/api/v1/bookings")
	g.POST("", customer, middleware.PIN(cfg.JWTSecret), h.create)
	g.POST("/calculate", h.calculate)
	g.GET("", customer, h.mine)
	g.GET("/me", customer, h.mine)
	g.GET("/waitlist", customer, h.waitlist)
	g.POST("/waitlist", customer, h.joinWaitlist)
	g.DELETE("/waitlist/:id", customer, validID, h.leaveWaitlist)
	g.GET("/:id", customer, validID, h.mineByID)
	g.GET("/:id/payment", customer, validID, middleware.PIN(cfg.JWTSecret), h.resumePayment)
	g.GET("/:id/receipt", member, validID, h.receipt)
	g.PUT("/:id/billing", customer, validID, h.setBilling)
	g.GET("/:id/orders", customer, validID, h.charges)
	g.POST("/:id/orders/calculate", customer, validID, h.quoteOrder)
	g.POST("/:id/orders", customer, validID, middleware.PIN(cfg.JWTSecret), h.createOrder)
	g.GET("/methods", customer, h.paymentMethods)
	g.POST("/:id/extend/calculate", customer, validID, h.quoteExtend)
	g.POST("/:id/extend", customer, validID, middleware.PIN(cfg.JWTSecret), h.extend)
	g.GET("/:id/calendar.ics", member, validID, h.calendar)
	g.GET("/:id/checkin-qr", customer, validID, h.checkinQR)
	g.POST("/:id/reschedule/calculate", customer, validID, h.quoteReschedule)
	g.POST("/:id/reschedule", customer, validID, middleware.PIN(cfg.JWTSecret), h.reschedule)
	g.POST("/:id/cancel", customer, validID, middleware.PIN(cfg.JWTSecret), h.cancel)
	g.POST("/:id/cancel-request", member, validID, h.requestCancel)
	// Dibuka Google dan Apple Calendar tanpa login; pengamannya token di URL.
	r.GET("/api/v1/rooms/:id/calendar.ics", validID, h.roomFeed)
	r.POST("/api/v1/cancellations/:id/respond", member, validID, h.respondCancel)

	packages := r.Group("/api/v1/packages")
	packages.GET("/space/:id", validID, h.spacePackages)
	packages.GET("/mine", customer, h.purchases)
	packages.GET("/:id/quote", customer, validID, h.quotePackage)
	packages.POST("/:id/buy", customer, validID, middleware.PIN(cfg.JWTSecret), h.buyPackage)
	owner := r.Group("/api/v1/owner", middleware.Owner(cfg.JWTSecret))
	owner.GET("/analytics", h.ownerAnalytics)
	owner.GET("/blackouts", h.listBlackouts)
	owner.GET("/calendars", h.calendars)
	owner.PUT("/calendars", h.setCalendar)
	owner.GET("/orders", h.ownerOrders)
	owner.GET("/packages", h.ownerPackages)
	owner.POST("/packages", h.createPackage)
	owner.PATCH("/packages/:id", validID, h.setPackage)
	owner.POST("/orders/:id/serve", validID, h.serveOrder)
	owner.POST("/orders/:id/reject", validID, h.rejectOrder)
	owner.GET("/closure-bookings", h.closureBookings)
	owner.GET("/access-notes", h.roomAccessNotes)
	owner.PUT("/access-notes", h.setRoomAccessNote)
	owner.GET("/bookings/:id/access-note", validID, h.bookingAccessNote)
	owner.PUT("/bookings/:id/access-note", validID, h.setBookingAccessNote)
	owner.POST("/blackouts", h.addBlackout)
	owner.DELETE("/blackouts/:id", validID, h.deleteBlackout)
	// Pendapatan dan payout juga untuk penyelenggara event dan pemandu yang tidak punya space.
	partner := r.Group("/api/v1/owner", middleware.Capability(cfg.JWTSecret, "spaces", "events", "experiences"))
	partner.GET("/finance", h.ownerFinance)
	owner.GET("/cancellations", h.ownerCancellations)
	owner.POST("/checkin/verify", h.verifyCheckin)
	h.webCheckinRoutes(r, cfg)
	h.complaintRoutes(r, cfg.JWTSecret)
	h.financeRoutes(r, cfg.JWTSecret)
	h.eventRoutes(r, cfg.JWTSecret)
	h.ticketRoutes(r, cfg.JWTSecret)
	r.GET("/api/v1/admin/notifications", middleware.Auth(cfg.JWTSecret, models.Admins...), h.adminNotifications)
	// Keaslian webhook diperiksa di dalam handler. Simulasi mengirim dari network internal; gateway sungguhan lewat api-gateway.
	if cfg.Payment.Provider == "dummy" {
		r.POST("/internal/webhooks/payment", h.webhook)
	} else {
		r.POST("/api/v1/payments/webhook", h.webhook)
	}
	internal := r.Group("/internal", middleware.Internal(cfg.JWTSecret))
	internal.POST("/available-spaces", h.availableSpaces)
	internal.GET("/popular-spaces", h.popularSpaces)
	internal.GET("/bookings/:id", validID, h.bookingRef)
	internal.PUT("/users/:id/status", validID, h.userStatus)
	internal.GET("/users/:id/obligations", validID, h.obligations)
	internal.GET("/users/:id/contact-access", validID, h.contactAccess)
}

// order membaca jadwal dari body. false berarti jawabannya sudah dikirim.
func order(c *gin.Context) (services.Order, bool) {
	var in struct {
		SpaceID     string    `json:"space_id" binding:"required,max=36"`
		RoomID      string    `json:"room_id" binding:"max=36"` // boleh kosong kalau space-nya punya satu room
		StartTime   time.Time `json:"start_time"`
		EndTime     time.Time `json:"end_time"`
		VoucherCode string    `json:"voucher_code" binding:"max=64"`
		Method      string    `json:"payment_method" binding:"max=16"`
		PackageID   string    `json:"package_id" binding:"max=36"` // pembelian paket jam

		Addons []models.AddonChoice `json:"addons" binding:"max=50,dive"`
	}
	if err := c.ShouldBindJSON(&in); err != nil || !uuidRe.MatchString(in.SpaceID) || !optionalID(in.RoomID) {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "space_id, start_time, dan end_time (RFC 3339) wajib diisi")
		return services.Order{}, false
	}
	return services.Order{SpaceID: in.SpaceID, RoomID: in.RoomID, Start: in.StartTime, End: in.EndTime, VoucherCode: in.VoucherCode, Method: in.Method, Addons: in.Addons, PackageID: in.PackageID}, true
}

func (h *Handler) create(c *gin.Context) {
	o, ok := order(c)
	if !ok {
		return
	}
	if o.Key = c.GetHeader("Idempotency-Key"); o.Key != "" && !keyRe.MatchString(o.Key) {
		response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "Idempotency-Key harus 16 sampai 64 huruf, angka, atau tanda hubung")
		return
	}
	out, err := h.svc.Create(c, middleware.UserID(c), o)
	if err != nil {
		failFinance(c, err)
		return
	}
	response.OK(c, http.StatusCreated, "Slot dikunci. Selesaikan pembayaran.", out)
}

// calculate menghitung harga tanpa mengunci slot. Boleh tanpa login, supaya total bayarnya terlihat sejak awal.
func (h *Handler) calculate(c *gin.Context) {
	o, ok := order(c)
	if !ok {
		return
	}
	out, err := h.svc.Calculate(c, o)
	if err != nil {
		failFinance(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", out)
}

func failBooking(c *gin.Context, err error) {
	if errors.Is(err, payment.ErrInsufficient) {
		response.Fail(c, http.StatusConflict, "BALANCE_INSUFFICIENT", "Saldo tidak cukup. Isi saldo dulu atau pilih cara bayar lain.")
		return
	}
	var rule services.RuleError
	var item models.VoucherError // juga stok dan ketersediaan item tambahan
	switch {
	case errors.As(err, &item):
		response.Fail(c, http.StatusUnprocessableEntity, item.Code, item.Msg)
	case errors.As(err, &rule):
		response.Fail(c, http.StatusUnprocessableEntity, "BOOKING_RULE", rule.Msg)
	case errors.Is(err, models.ErrTooSoon):
		response.Fail(c, http.StatusBadRequest, "BOOKING_TOO_SOON", "Booking paling cepat untuk besok. Pilih tanggal lain.")
	case errors.Is(err, services.ErrSpaceNotFound):
		response.Fail(c, http.StatusNotFound, "SPACE_NOT_FOUND", "Space tidak ditemukan atau belum tayang")
	case errors.Is(err, services.ErrSpaceInactive):
		response.Fail(c, http.StatusForbidden, "SPACE_INACTIVE", "Space sedang tidak aktif")
	case errors.Is(err, models.ErrRoomNotFound):
		response.Fail(c, http.StatusNotFound, "ROOM_NOT_FOUND", "Room tidak ditemukan atau sudah dinonaktifkan")
	case errors.Is(err, models.ErrRoomRequired):
		response.Fail(c, http.StatusUnprocessableEntity, "ROOM_REQUIRED", "Space ini punya beberapa room. Pilih salah satu dulu.")
	case errors.Is(err, services.ErrOwnSpace):
		response.Fail(c, http.StatusForbidden, "OWN_SPACE", "Ini space milikmu sendiri")
	case errors.Is(err, services.ErrRenterInactive):
		response.Fail(c, http.StatusForbidden, "ACCOUNT_INACTIVE", "Akun ini dinonaktifkan, jadi tidak bisa membuat booking baru")
	case errors.Is(err, repository.ErrOverlap):
		response.Fail(c, http.StatusConflict, "SLOT_TAKEN", "Jam ini sudah dibooking orang lain. Pilih jam lain.")
	case errors.Is(err, repository.ErrUnpaid):
		response.Fail(c, http.StatusConflict, "TOO_MANY_UNPAID", "Masih ada 3 booking yang belum dibayar. Bayar dulu, atau tunggu sampai batas waktunya lewat.")
	case errors.Is(err, services.ErrStillCreating):
		response.Fail(c, http.StatusConflict, "BOOKING_IN_PROGRESS", "Booking ini masih diproses. Coba lagi sebentar lagi.")
	case errors.Is(err, services.ErrKeyReused):
		response.Fail(c, http.StatusConflict, "IDEMPOTENCY_CONFLICT", "Kunci permintaan ini sudah dipakai untuk booking lain")
	case errors.Is(err, services.ErrPaymentClosed):
		response.Fail(c, http.StatusConflict, "PAYMENT_CLOSED", "Booking ini tidak bisa dibayar lagi")
	default:
		response.Internal(c, err)
	}
}

func (h *Handler) mine(c *gin.Context) {
	send, ok := paged(c)
	if !ok {
		return
	}
	list, err := h.svc.Mine(c, middleware.UserID(c))
	if err != nil {
		response.Internal(c, err)
		return
	}
	send()
	response.OK(c, http.StatusOK, "OK", list)
}

func (h *Handler) resumePayment(c *gin.Context) {
	p, err := h.svc.ResumePayment(c, middleware.UserID(c), c.Param("id"))
	switch {
	case errors.Is(err, repository.ErrNotFound):
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Booking tidak ditemukan")
	case errors.Is(err, services.ErrPaymentClosed):
		response.Fail(c, http.StatusConflict, "PAYMENT_CLOSED", "Booking ini tidak bisa dibayar lagi")
	case err != nil:
		response.Internal(c, err)
	default:
		c.Header("Cache-Control", "no-store")
		response.OK(c, http.StatusOK, "OK", p)
	}
}

func (h *Handler) mineByID(c *gin.Context) {
	b, err := h.svc.MineByID(c, middleware.UserID(c), c.Param("id"))
	if errors.Is(err, repository.ErrNotFound) {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Booking tidak ditemukan")
		return
	}
	if err != nil {
		response.Internal(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", b)
}

func (h *Handler) availability(c *gin.Context) {
	id, hours := c.Param("id"), 0
	if raw := c.Query("duration"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "duration harus bilangan bulat positif (jam)")
			return
		}
		hours = n
	}
	if _, err := time.Parse(time.DateOnly, c.Query("date")); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "date wajib diisi, format YYYY-MM-DD")
		return
	}
	if !uuidRe.MatchString(id) {
		response.Fail(c, http.StatusNotFound, "SPACE_NOT_FOUND", "Space tidak ditemukan atau belum tayang")
		return
	}
	roomID := c.Query("room_id")
	if !optionalID(roomID) {
		response.Fail(c, http.StatusNotFound, "ROOM_NOT_FOUND", "Room tidak ditemukan atau sudah dinonaktifkan")
		return
	}
	except := c.Query("except_booking")
	if !optionalID(except) {
		response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "except_booking harus UUID")
		return
	}
	out, err := h.svc.Availability(c, id, roomID, c.Query("date"), hours, except, middleware.Subject(h.secret, c.GetHeader("Authorization")))
	if err != nil {
		failBooking(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", out)
}

func optionalID(id string) bool { return id == "" || uuidRe.MatchString(id) }

// availableSpaces dipakai space-service untuk menyaring hasil pencarian per tanggal. Tiap entri di spaces adalah satu room.
func (h *Handler) availableSpaces(c *gin.Context) {
	var in struct {
		Date     string              `json:"date"`
		Duration int                 `json:"duration"`
		Spaces   []models.SpaceRules `json:"spaces"`
	}
	if err := c.ShouldBindJSON(&in); err != nil || in.Duration < 0 {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Payload tidak valid")
		return
	}
	if in.Duration > models.MaxDurationHours {
		response.OK(c, http.StatusOK, "OK", gin.H{"room_ids": []string{}})
		return
	}
	ids, err := h.svc.AvailableSpaces(c, in.Spaces, in.Date, in.Duration)
	if err != nil {
		response.Internal(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", gin.H{"room_ids": ids})
}

func (h *Handler) webhook(c *gin.Context) {
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_BODY", "Body tidak terbaca")
		return
	}
	e, err := h.svc.ParseWebhook(c.Request.Header, body)
	switch {
	case errors.Is(err, payment.ErrSignature):
		response.Fail(c, http.StatusUnauthorized, "INVALID_SIGNATURE", "Signature webhook tidak valid")
		return
	case errors.Is(err, payment.ErrIgnored):
		response.OK(c, http.StatusOK, "Webhook diterima", nil)
		return
	case err != nil || !uuidRe.MatchString(e.BookingID):
		response.Fail(c, http.StatusBadRequest, "INVALID_BODY", "Payload webhook tidak valid")
		return
	}
	err = h.svc.ApplyPayment(c, e)
	var rule services.RuleError
	switch {
	case err == nil:
		response.OK(c, http.StatusOK, "Webhook diproses", nil)
	case errors.As(err, &rule):
		response.Fail(c, http.StatusUnprocessableEntity, "INVALID_STATUS", rule.Msg)
	case errors.Is(err, repository.ErrNotFound):
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Booking dengan referensi dan nominal ini tidak ditemukan")
	case errors.Is(err, repository.ErrState):
		response.Fail(c, http.StatusConflict, "INVALID_STATE", "Booking sudah final")
	default:
		response.Internal(c, err)
	}
}

func (h *Handler) popularSpaces(c *gin.Context) {
	ids, err := h.svc.PopularSpaces(c)
	if err != nil {
		response.Internal(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", ids)
}

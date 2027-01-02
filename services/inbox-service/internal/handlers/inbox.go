package handlers

import (
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"

	"lockinspace/inbox-service/internal/events"
	"lockinspace/inbox-service/internal/middleware"
	"lockinspace/inbox-service/internal/models"
	"lockinspace/inbox-service/internal/repository"
	"lockinspace/inbox-service/internal/response"
	"lockinspace/inbox-service/internal/services"
)

type inboxHandler struct{ inbox *services.Inbox }

// InboxRoutes memasang endpoint notifikasi, chat, dan tiket bantuan.
func InboxRoutes(r *gin.Engine, inbox *services.Inbox, jwtSecret string, gate middleware.Gate) {
	h := &inboxHandler{inbox}
	login := middleware.Auth(jwtSecret)
	customer := middleware.Auth(jwtSecret, models.RoleCustomer)
	member := middleware.Auth(jwtSecret, models.RoleCustomer, models.RoleSpaceowner)
	admin := middleware.Admin(jwtSecret, gate)
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "inbox-service"})
	})
	// Rute /internal/* hanya untuk service lain; tidak diteruskan api-gateway.
	internal := r.Group("/internal", middleware.Internal(jwtSecret))
	internal.POST("/space-takedowns", h.spaceTakenDown)
	internal.POST("/talent-conversations", h.talentConversation)
	internal.DELETE("/users/:id/notifications", pathID, h.deleteNotifications)
	v1 := r.Group("/api/v1")

	v1.GET("/notifications", login, h.notifications)
	v1.PATCH("/notifications/read-all", login, h.readAll)
	v1.PATCH("/notifications/:id/read", login, pathID, h.readOne)

	// Hanya customer yang memulai percakapan. Pemilik space membalas.
	v1.POST("/conversations", customer, h.startConversation)
	v1.GET("/conversations", login, h.conversations)
	v1.GET("/conversations/:id/messages", login, pathID, h.messages)
	v1.POST("/conversations/:id/messages", login, pathID, h.sendMessage)

	// Terbuka untuk tamu. Admin yang login tetap ditolak karena merekalah yang menjawab tiket.
	v1.POST("/tickets", middleware.Optional(member), h.createTicket)
	v1.GET("/tickets/me", member, h.myTickets)
	v1.GET("/tickets/:id", login, pathID, h.ticket)
	v1.POST("/tickets/:id/messages", login, pathID, h.replyTicket)
	v1.GET("/admin/tickets", admin, h.adminTickets)
	v1.PATCH("/admin/tickets/:id/status", admin, pathID, h.setTicketStatus)
}

var uuidRe = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)

func pathID(c *gin.Context) {
	if !uuidRe.MatchString(c.Param("id")) {
		replyInbox(c, 0, "", nil, repository.ErrNotFound)
	}
}

// replyInbox mengirim data, atau menerjemahkan error ke status HTTP.
func replyInbox(c *gin.Context, status int, msg string, data any, err error) {
	switch {
	case err == nil:
		response.OK(c, status, msg, data)
	case errors.Is(err, repository.ErrNotFound):
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Data tidak ditemukan")
	case errors.Is(err, services.ErrSpaceNotFound):
		response.Fail(c, http.StatusNotFound, "SPACE_NOT_FOUND", "Space tidak ditemukan")
	case errors.Is(err, services.ErrSpaceInactive):
		response.Fail(c, http.StatusForbidden, "SPACE_INACTIVE", "Space ini sedang tidak aktif, jadi pemiliknya belum bisa dihubungi")
	case errors.Is(err, services.ErrOwnSpace):
		response.Fail(c, http.StatusConflict, "OWN_SPACE", "Ini space milikmu sendiri")
	case errors.Is(err, services.ErrContactBlocked):
		response.Fail(c, http.StatusUnprocessableEntity, "CONTACT_BLOCKED", "Nomor telepon, email, dan link chat baru bisa dikirim setelah booking di space ini dibayar")
	case errors.Is(err, services.ErrRecipientInactive):
		response.Fail(c, http.StatusConflict, "RECIPIENT_INACTIVE", "Akun lawan bicaramu sedang nonaktif, jadi pesan belum bisa dikirim")
	case errors.Is(err, repository.ErrTicketClosed):
		response.Fail(c, http.StatusConflict, "TICKET_CLOSED", "Tiket ini sudah ditutup. Buat tiket baru kalau masih butuh bantuan.")
	default:
		response.Internal(c, err)
	}
}

func bindInbox(c *gin.Context, v any) bool {
	if err := c.ShouldBindJSON(v); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid")
		return false
	}
	return true
}

// messageBody membaca {"body": "..."} yang dipakai chat dan tiket.
func messageBody(c *gin.Context) (string, bool) {
	var in struct {
		Body string `json:"body" binding:"max=20000"`
	}
	if !bindInbox(c, &in) {
		return "", false
	}
	body, ok := models.CleanMessage(in.Body)
	if !ok {
		response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "Pesan harus 1 sampai 2000 karakter")
	}
	return body, ok
}

func (h *inboxHandler) notifications(c *gin.Context) {
	list, err := h.inbox.Notifications(c, middleware.UserID(c))
	replyInbox(c, http.StatusOK, "OK", list, err)
}

func (h *inboxHandler) readOne(c *gin.Context) {
	replyInbox(c, http.StatusOK, "Notifikasi ditandai dibaca", nil, h.inbox.ReadNotification(c, c.Param("id"), middleware.UserID(c)))
}

func (h *inboxHandler) readAll(c *gin.Context) {
	replyInbox(c, http.StatusOK, "Semua notifikasi ditandai dibaca", nil, h.inbox.ReadAllNotifications(c, middleware.UserID(c)))
}

func (h *inboxHandler) startConversation(c *gin.Context) {
	var in struct {
		SpaceID string `json:"space_id" binding:"max=36"`
	}
	if !bindInbox(c, &in) {
		return
	}
	id := strings.ToLower(in.SpaceID)
	if !uuidRe.MatchString(id) {
		response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "space_id wajib diisi")
		return
	}
	conv, err := h.inbox.StartConversation(c, middleware.UserID(c), id)
	replyInbox(c, http.StatusOK, "OK", conv, err)
}

func (h *inboxHandler) conversations(c *gin.Context) {
	list, err := h.inbox.Conversations(c, middleware.UserID(c))
	replyInbox(c, http.StatusOK, "OK", list, err)
}

func (h *inboxHandler) messages(c *gin.Context) {
	before := c.Query("before")
	if before != "" && !uuidRe.MatchString(before) {
		response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "before harus ID pesan")
		return
	}
	page, err := h.inbox.Messages(c, middleware.UserID(c), c.Param("id"), before)
	replyInbox(c, http.StatusOK, "OK", page, err)
}

func (h *inboxHandler) sendMessage(c *gin.Context) {
	if body, ok := messageBody(c); ok {
		m, err := h.inbox.SendMessage(c, middleware.UserID(c), c.Param("id"), body)
		replyInbox(c, http.StatusCreated, "Pesan terkirim", m, err)
	}
}

func (h *inboxHandler) createTicket(c *gin.Context) {
	var in models.TicketInput
	if !bindInbox(c, &in) {
		return
	}
	userID, status, msg := middleware.UserID(c), http.StatusUnprocessableEntity, "Tiket dikirim. Balasan akan muncul di notifikasi."
	var errs []string
	if userID == "" {
		if errs = in.NormalizeGuest(); len(errs) > 0 {
			status = http.StatusBadRequest
		}
		msg = "Tiket dikirim. Balasan akan dikirim ke emailmu."
	} else {
		// Identitas user yang login selalu dari token, bukan dari isi request.
		in.GuestName, in.GuestEmail, in.GuestPhone = "", "", ""
	}
	if errs = append(errs, in.Normalize()...); len(errs) > 0 {
		response.Fail(c, status, "VALIDATION", "Tiket belum lengkap", errs...)
		return
	}
	t, err := h.inbox.CreateTicket(c, userID, middleware.Role(c), in)
	replyInbox(c, http.StatusCreated, msg, t, err)
}

func (h *inboxHandler) myTickets(c *gin.Context) {
	list, err := h.inbox.MyTickets(c, middleware.UserID(c))
	replyInbox(c, http.StatusOK, "OK", list, err)
}

func (h *inboxHandler) ticket(c *gin.Context) {
	t, err := h.inbox.Ticket(c, middleware.UserID(c), middleware.Role(c), c.Param("id"))
	replyInbox(c, http.StatusOK, "OK", t, err)
}

func (h *inboxHandler) replyTicket(c *gin.Context) {
	if body, ok := messageBody(c); ok {
		m, err := h.inbox.ReplyTicket(c, middleware.UserID(c), middleware.Role(c), c.Param("id"), body)
		replyInbox(c, http.StatusCreated, "Balasan terkirim", m, err)
	}
}

func (h *inboxHandler) adminTickets(c *gin.Context) {
	status, category := c.Query("status"), c.Query("category")
	if status != "" && !slices.Contains(models.TicketStatuses, status) || category != "" && !slices.Contains(models.TicketCategories, category) {
		response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "Filter status atau category tidak dikenal")
		return
	}
	list, err := h.inbox.Tickets(c, status, category)
	replyInbox(c, http.StatusOK, "OK", list, err)
}

func (h *inboxHandler) setTicketStatus(c *gin.Context) {
	var in struct {
		Status string `json:"status" binding:"max=20"`
	}
	if !bindInbox(c, &in) {
		return
	}
	if !slices.Contains(models.TicketStatuses, in.Status) {
		response.Fail(c, http.StatusUnprocessableEntity, "VALIDATION", "Status harus OPEN, IN_PROGRESS, RESOLVED, atau CLOSED")
		return
	}
	replyInbox(c, http.StatusOK, "Status tiket diperbarui", nil, h.inbox.SetTicketStatus(c, c.Param("id"), in.Status))
}

// spaceTakenDown dipanggil space-service setelah admin menurunkan space.
func (h *inboxHandler) spaceTakenDown(c *gin.Context) {
	var in events.Takedown
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "owner_id, space_title, dan reason wajib diisi")
		return
	}
	if err := h.inbox.SpaceTakenDown(c, in); err != nil {
		response.Internal(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", nil)
}

// talentConversation dipanggil auth-service, yang sudah memeriksa profil talent dan customernya.
func (h *inboxHandler) talentConversation(c *gin.Context) {
	var in models.Conversation
	var host struct {
		Name string `json:"host_display_name"`
	}
	if err := c.ShouldBindBodyWithJSON(&in); err != nil || c.ShouldBindBodyWithJSON(&host) != nil || !uuidRe.MatchString(in.CustomerID) || !uuidRe.MatchString(in.OwnerID) {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "customer_id dan owner_id wajib diisi")
		return
	}
	in.HostDisplayName = host.Name
	conv, err := h.inbox.OpenTalentConversation(c, in)
	replyInbox(c, http.StatusOK, "OK", conv, err)
}

func (h *inboxHandler) deleteNotifications(c *gin.Context) {
	replyInbox(c, http.StatusOK, "OK", nil, h.inbox.DeleteNotifications(c, c.Param("id")))
}

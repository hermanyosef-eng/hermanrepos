package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"

	"lockinspace/auth-service/internal/middleware"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
	"lockinspace/auth-service/internal/response"
	"lockinspace/auth-service/internal/services"
)

var idempotencyKeyRe = regexp.MustCompile(`^[A-Za-z0-9-]{16,64}$`)

type walletHandler struct {
	wallet *services.Wallet
	auth   *services.Auth
}

// WalletRoutes memasang dompet customer. Rute /internal tidak diteruskan api-gateway.
func WalletRoutes(r *gin.Engine, wallet *services.Wallet, auth *services.Auth, jwtSecret string, gate middleware.Gate) {
	h := &walletHandler{wallet, auth}
	customer := middleware.Auth(jwtSecret, models.RoleCustomer)
	admin := middleware.Admin(jwtSecret, gate)
	v1 := r.Group("/api/v1")
	v1.GET("/wallet", customer, h.summary)
	v1.POST("/wallet/topups", customer, h.topup)
	v1.POST("/wallet/withdrawals", customer, middleware.PIN(jwtSecret), h.withdraw)
	v1.GET("/admin/withdrawals", admin, h.queue)
	v1.PATCH("/admin/withdrawals/:id", admin, pathID, h.decide)

	r.POST("/internal/debits", h.internal(h.debit))
	r.POST("/internal/debits/reverse", h.internal(h.reverse))
	r.POST("/internal/webhooks/topup", h.webhook)
}

func replyWallet(c *gin.Context, status int, msg string, data any, err error) {
	fail := func(status int, code string) { response.Fail(c, status, code, err.Error()) }
	switch {
	case err == nil:
		response.OK(c, status, msg, data)
	case errors.Is(err, repository.ErrInsufficient):
		fail(http.StatusConflict, "BALANCE_INSUFFICIENT")
	case errors.Is(err, repository.ErrExpired):
		fail(http.StatusConflict, "PAYMENT_CLOSED")
	case errors.Is(err, repository.ErrKeyReused):
		fail(http.StatusConflict, "IDEMPOTENCY_CONFLICT")
	case errors.Is(err, repository.ErrVoided):
		fail(http.StatusConflict, "BALANCE_VOIDED")
	case errors.Is(err, repository.ErrLimit):
		fail(http.StatusUnprocessableEntity, "BALANCE_LIMIT")
	case errors.Is(err, repository.ErrMove):
		fail(http.StatusConflict, "WITHDRAWAL_CLOSED")
	case errors.Is(err, repository.ErrNotFound):
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Data tidak ditemukan")
	case errors.Is(err, services.ErrWalletKYC):
		fail(http.StatusForbidden, "WITHDRAWAL_KYC")
	case errors.Is(err, services.ErrWalletBank):
		fail(http.StatusUnprocessableEntity, "WITHDRAWAL_BANK")
	case errors.Is(err, services.ErrWalletCurrency):
		fail(http.StatusUnprocessableEntity, "WITHDRAWAL_CURRENCY")
	case errors.Is(err, services.ErrMinAmount):
		fail(http.StatusUnprocessableEntity, "AMOUNT_TOO_SMALL")
	case errors.Is(err, services.ErrTopupOff):
		fail(http.StatusConflict, "TOPUP_UNAVAILABLE")
	default:
		response.Internal(c, err)
	}
}

func (h *walletHandler) summary(c *gin.Context) {
	s, err := h.wallet.Summary(c, middleware.UserID(c))
	replyWallet(c, http.StatusOK, "OK", s, err)
}

type amountInput struct {
	Amount   int64  `json:"amount" binding:"required,min=1,max=1000000000"`
	Currency string `json:"currency" binding:"required,len=3"`
}

func (h *walletHandler) topup(c *gin.Context) {
	var in amountInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "amount dan currency wajib diisi")
		return
	}
	url, err := h.wallet.Topup(c, middleware.UserID(c), in.Currency, in.Amount)
	replyWallet(c, http.StatusCreated, "Selesaikan pembayaran", gin.H{"payment_url": url}, err)
}

func (h *walletHandler) withdraw(c *gin.Context) {
	var in amountInput
	key := c.GetHeader("Idempotency-Key")
	if err := c.ShouldBindJSON(&in); err != nil || !idempotencyKeyRe.MatchString(key) {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "amount, currency, dan header Idempotency-Key wajib diisi")
		return
	}
	err := h.wallet.Withdraw(c, middleware.UserID(c), in.Currency, in.Amount, key)
	replyWallet(c, http.StatusCreated, "Penarikan diajukan", nil, err)
}

func (h *walletHandler) queue(c *gin.Context) {
	list, err := h.wallet.Queue(c)
	replyWallet(c, http.StatusOK, "OK", list, err)
}

func (h *walletHandler) decide(c *gin.Context) {
	var in struct {
		Status string `json:"status" binding:"required,oneof=PROCESSING PAID REJECTED"`
		Note   string `json:"note" binding:"max=500"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "status harus PROCESSING, PAID, atau REJECTED")
		return
	}
	err := h.wallet.Decide(c, c.Param("id"), middleware.UserID(c), in.Status, in.Note)
	replyWallet(c, http.StatusOK, "Tersimpan", nil, err)
}

// internal memeriksa tanda tangan antar service sebelum membaca isinya.
func (h *walletHandler) internal(next func(*gin.Context, []byte)) gin.HandlerFunc {
	return func(c *gin.Context) {
		body, err := io.ReadAll(io.LimitReader(c.Request.Body, 1<<16))
		if err != nil || !h.auth.VerifyInternal(body, c.GetHeader(SignatureHeader)) {
			response.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Tanda tangan tidak valid")
			return
		}
		next(c, body)
	}
}

func (h *walletHandler) debit(c *gin.Context, body []byte) {
	var in models.Debit
	if json.Unmarshal(body, &in) != nil || !uuidRe.MatchString(in.UserID) || !uuidRe.MatchString(in.BookingID) || in.Amount <= 0 || len(in.Currency) != 3 {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Data pembayaran tidak valid")
		return
	}
	replyWallet(c, http.StatusOK, "OK", nil, h.wallet.Debit(c, in))
}

func (h *walletHandler) reverse(c *gin.Context, body []byte) {
	var in models.Debit
	if json.Unmarshal(body, &in) != nil || !uuidRe.MatchString(in.BookingID) {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "booking_id tidak valid")
		return
	}
	returned, err := h.wallet.Reverse(c, in.BookingID)
	replyWallet(c, http.StatusOK, "OK", gin.H{"returned": returned}, err)
}

func (h *walletHandler) webhook(c *gin.Context) {
	body, err := io.ReadAll(io.LimitReader(c.Request.Body, 1<<16))
	if err != nil || !h.wallet.VerifyWebhook(body, c.GetHeader("X-Webhook-Signature")) {
		response.Fail(c, http.StatusUnauthorized, "INVALID_SIGNATURE", "Signature webhook tidak valid")
		return
	}
	var in struct {
		PaymentRef string `json:"payment_ref"`
		ID         string `json:"booking_id"` // id deposit
		Amount     int64  `json:"amount"`
		Currency   string `json:"currency"`
		Status     string `json:"status"`
	}
	if json.Unmarshal(body, &in) != nil || !uuidRe.MatchString(in.ID) || in.Status != "PAID" && in.Status != "FAILED" {
		response.Fail(c, http.StatusBadRequest, "INVALID_BODY", "Payload webhook tidak valid")
		return
	}
	replyWallet(c, http.StatusOK, "OK", nil, h.wallet.SettleTopup(c, in.ID, in.PaymentRef, in.Currency, in.Amount, in.Status == "PAID"))
}

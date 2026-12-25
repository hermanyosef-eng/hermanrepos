package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"lockinspace/auth-service/internal/middleware"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
	"lockinspace/auth-service/internal/response"
)

// SignatureHeader berisi HMAC-SHA256 dari body request antar service.
const SignatureHeader = "X-Internal-Signature"

func (h *Handler) balance(c *gin.Context) {
	b, err := h.auth.Balance(c, middleware.UserID(c))
	if err != nil {
		failUser(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", b)
}

// creditRefund dipanggil booking-service. Menambah uang, jadi wajib bertanda tangan walau tidak terekspos gateway.
func (h *Handler) creditRefund(c *gin.Context) {
	body, err := io.ReadAll(io.LimitReader(c.Request.Body, 1<<16))
	if err != nil || !h.auth.VerifyInternal(body, c.GetHeader(SignatureHeader)) {
		response.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "Tanda tangan tidak valid")
		return
	}
	var in models.RefundInput
	if err := json.Unmarshal(body, &in); err != nil || !in.Valid() {
		response.Fail(c, http.StatusBadRequest, "INVALID_JSON", "Data refund tidak valid")
		return
	}
	credited, err := h.auth.CreditRefund(c, in)
	if errors.Is(err, repository.ErrNotFound) {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "User tidak ditemukan")
		return
	}
	if err != nil {
		response.Internal(c, err)
		return
	}
	response.OK(c, http.StatusOK, "OK", gin.H{"credited": credited})
}

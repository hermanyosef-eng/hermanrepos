package handlers

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"lockinspace/space-service/internal/middleware"
	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/response"
)

// setUserStatus dipanggil auth-service saat admin menonaktifkan atau mengaktifkan akun.
func (h *Handler) setUserStatus(c *gin.Context) {
	var in struct {
		IsActive *bool `json:"is_active" binding:"required"`
	}
	if !bind(c, &in) {
		return
	}
	reply(c, http.StatusOK, "OK", nil, h.repo.SetUserActive(c, c.Param("id"), *in.IsActive))
}

// summaries menerima ?owner_id= atau ?ids=a,b.
func (h *Handler) summaries(c *gin.Context) {
	owner, ids := c.Query("owner_id"), strings.Split(c.Query("ids"), ",")
	if owner != "" {
		ids = []string{owner}
	}
	for _, id := range ids {
		if !models.IsUUID(id) {
			response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "owner_id atau ids harus UUID")
			return
		}
	}
	if owner != "" {
		list, err := h.repo.SummariesByOwner(c, owner)
		reply(c, http.StatusOK, "OK", list, err)
		return
	}
	list, err := h.repo.SummariesByID(c, ids)
	reply(c, http.StatusOK, "OK", list, err)
}

func (h *Handler) roomSchedules(c *gin.Context) {
	list, err := h.repo.RoomSchedules(c, c.Param("id"))
	reply(c, http.StatusOK, "OK", list, err)
}

// addView dipanggil browser saat halaman detail dibuka.
func (h *Handler) addView(c *gin.Context) {
	m := hmac.New(sha256.New, []byte(h.secret))
	m.Write([]byte("space-view:" + c.ClientIP()))
	err := h.repo.AddView(c, c.Param("slug"), middleware.UserID(c), hex.EncodeToString(m.Sum(nil)))
	reply(c, http.StatusOK, "OK", nil, err)
}

// promoSpaces dipakai halaman Promo di booking-service: space yang tayang milik ?owner_ids=a,b.
func (h *Handler) promoSpaces(c *gin.Context) {
	ids := strings.Split(c.Query("owner_ids"), ",")
	for _, id := range ids {
		if !models.IsUUID(id) {
			response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "owner_ids harus UUID")
			return
		}
	}
	list, err := h.repo.PromoSpaces(c, ids)
	reply(c, http.StatusOK, "OK", list, err)
}

// erasePersonal mengosongkan nama dan nomor khusus di space milik akun yang dihapus.
func (h *Handler) erasePersonal(c *gin.Context) {
	reply(c, http.StatusOK, "OK", nil, h.repo.ErasePersonal(c, c.Param("id")))
}

package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"lockinspace/space-service/internal/middleware"
	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/repository"
	"lockinspace/space-service/internal/response"
)

// CheckinStore menyimpan kode check-in dan PIN staf. Implementasinya repository.Repo.
type CheckinStore interface {
	CheckinSettings(ctx context.Context, id, ownerID string) (models.CheckinSettings, error)
	SetStaffPIN(ctx context.Context, id, ownerID, hash string) (models.CheckinSettings, error)
	CheckinSpace(ctx context.Context, code string) (models.CheckinSpace, error)
	StaffSpace(ctx context.Context, code string) (models.CheckinSpace, error)
	AttemptStaffPIN(ctx context.Context, code string) (hash string, out models.CheckinSpace, err error)
	ClearPINAttempts(ctx context.Context, spaceID string) error
}

type checkinHandler struct {
	store  CheckinStore
	appURL string
}

// CheckinRoutes memasang pengaturan check-in milik owner. Check-in-nya sendiri ada di booking-service, yang memakai rute internal di sini.
func CheckinRoutes(r *gin.Engine, store CheckinStore, appURL, jwtSecret string) {
	h := &checkinHandler{store, appURL}
	owner := r.Group("/api/v1/owner/spaces/:id", middleware.Owner(jwtSecret), validID)
	owner.GET("/checkin-settings", h.settings)
	owner.POST("/staff-pin", h.setPIN)
	internal := r.Group("/internal", middleware.Internal(jwtSecret))
	internal.GET("/checkin/:code", h.space(store.CheckinSpace))
	internal.GET("/staff-checkin/:code", h.space(store.StaffSpace))
	internal.POST("/staff-checkin/:code/verify-pin", h.verifyPIN)
}

func (h *checkinHandler) send(c *gin.Context, msg string, out models.CheckinSettings, err error) {
	out.CustomerURL = h.appURL + "/checkin/" + out.CheckinCode
	out.StaffURL = h.appURL + "/staff/checkin/" + out.StaffCode
	c.Header("Cache-Control", "private, no-store")
	reply(c, http.StatusOK, msg, out, err)
}

func (h *checkinHandler) settings(c *gin.Context) {
	out, err := h.store.CheckinSettings(c, c.Param("id"), middleware.UserID(c))
	h.send(c, "OK", out, err)
}

func (h *checkinHandler) setPIN(c *gin.Context) {
	var in models.StaffPINInput
	if !bind(c, &in) || invalid(c, in.Validate()) {
		return
	}
	hash, msg := "", "Portal staf dinonaktifkan"
	if !in.Disable {
		b, err := bcrypt.GenerateFromPassword([]byte(in.PIN), bcrypt.DefaultCost)
		if err != nil {
			response.Internal(c, err)
			return
		}
		hash, msg = string(b), "PIN staf disimpan"
	}
	out, err := h.store.SetStaffPIN(c, c.Param("id"), middleware.UserID(c), hash)
	h.send(c, msg, out, err)
}

func (h *checkinHandler) space(find func(context.Context, string) (models.CheckinSpace, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		out, err := find(c, c.Param("code"))
		reply(c, http.StatusOK, "OK", out, err)
	}
}

func (h *checkinHandler) verifyPIN(c *gin.Context) {
	var in models.StaffPINInput
	if !bind(c, &in) {
		return
	}
	hash, out, err := h.store.AttemptStaffPIN(c, c.Param("code"))
	switch {
	case errors.Is(err, repository.ErrPINOff):
		response.Fail(c, http.StatusForbidden, "STAFF_PORTAL_OFF", "Portal staf untuk space ini sedang tidak aktif")
		return
	case errors.Is(err, repository.ErrPINLocked):
		response.Fail(c, http.StatusTooManyRequests, "STAFF_PIN_LOCKED", "PIN terlalu sering salah. Coba lagi 15 menit lagi.")
		return
	case err != nil:
		reply(c, 0, "", nil, err)
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.PIN)) != nil {
		response.Fail(c, http.StatusUnauthorized, "STAFF_PIN_WRONG", "PIN salah")
		return
	}
	reply(c, http.StatusOK, "OK", out, h.store.ClearPINAttempts(c, out.ID))
}

package handlers

import (
	"crypto/rand"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"lockinspace/space-service/internal/middleware"
	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/repository"
	"lockinspace/space-service/internal/response"
)

func (h *Handler) internalSpace(c *gin.Context) {
	s, err := h.repo.ActiveByID(c, c.Param("id"))
	if err == nil {
		s.Addons, err = h.repo.SpaceAddons(c, s.ID)
	}
	reply(c, http.StatusOK, "OK", s, err)
}

func (h *Handler) mySpaces(c *gin.Context) {
	send, ok := paged(c)
	if !ok {
		return
	}
	list, err := h.repo.ByProvider(c, middleware.UserID(c))
	send()
	reply(c, http.StatusOK, "OK", list, err)
}

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

// makeSlug menambahkan akhiran acak agar judul yang sama tidak bentrok.
func makeSlug(title string) string {
	base := strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(title), "-"), "-")
	return strings.TrimPrefix(base+"-"+strings.ToLower(rand.Text()[:6]), "-")
}

func (h *Handler) adminSpaces(c *gin.Context) {
	const pageSize = 20
	status := c.Query("status")
	if !repository.IsAdminStatus(status) {
		response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "status harus pending, live, paused, hidden, atau down")
		return
	}
	page := max(number(c.Request.URL.Query(), "page", maxCount), 1)
	list, total, err := h.repo.AllForAdmin(c, strings.TrimSpace(c.Query("q")), status, pageSize, (page-1)*pageSize)
	c.Header(totalHeader, strconv.Itoa(total))
	reply(c, http.StatusOK, "OK", list, err)
}

func (h *Handler) moderate(c *gin.Context) {
	var in struct {
		IsActive *bool  `json:"is_active" binding:"required"`
		Reason   string `json:"reason"`
	}
	if !bind(c, &in) {
		return
	}
	in.Reason = strings.TrimSpace(in.Reason)
	if n := utf8.RuneCountInString(in.Reason); !*in.IsActive && (n < 5 || n > 500) {
		invalid(c, []string{"Alasan harus 5 sampai 500 karakter"})
		return
	}
	// Identitas pemilik diperiksa sekali, saat space pertama kali ditayangkan. Space yang sudah pernah tayang tidak terdampak.
	if *in.IsActive {
		pending, err := h.repo.FirstApproval(c, c.Param("id"))
		verified := true
		if err == nil && pending != "" {
			verified, err = h.owners.KYCVerified(c, pending)
		}
		if err != nil {
			reply(c, http.StatusOK, "", nil, err)
			return
		}
		if !verified {
			response.Fail(c, http.StatusConflict, "HOST_KYC", "Identitas penyelenggara belum terverifikasi. Setujui verifikasinya dulu.")
			return
		}
	}
	owner, title, err := h.repo.SetActive(c, c.Param("id"), middleware.UserID(c), *in.IsActive, in.Reason)
	if err == nil && !*in.IsActive {
		h.owners.TakenDown(c, owner, title, in.Reason)
	}
	reply(c, http.StatusOK, "Status space diperbarui", nil, err)
}

// setPaused menjeda atau membuka lagi space milik sendiri, terpisah dari persetujuan admin.
func (h *Handler) setPaused(c *gin.Context) {
	var in struct {
		IsPaused *bool `json:"is_paused" binding:"required"`
	}
	if !bind(c, &in) {
		return
	}
	reply(c, http.StatusOK, "Status space diperbarui", nil, h.repo.SetPaused(c, c.Param("id"), middleware.UserID(c), *in.IsPaused))
}

// updateLocation dipakai pemilik untuk space-nya sendiri, dan admin untuk semua space.
func (h *Handler) updateLocation(admin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in models.Location
		if !bind(c, &in) || invalid(c, in.Validate()) {
			return
		}
		owner := middleware.UserID(c)
		if admin {
			owner = ""
		}
		reply(c, http.StatusOK, "Lokasi disimpan", nil, h.repo.SetLocation(c, c.Param("id"), owner, in))
	}
}

// updateMedia mengganti seluruh foto dan video. Aturan minimalnya sama dengan saat space didaftarkan.
func (h *Handler) updateMedia(admin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			Media []models.Media `json:"media" binding:"max=100,dive"`
		}
		if !bind(c, &in) || invalid(c, models.ValidateMedia(in.Media)) {
			return
		}
		owner := middleware.UserID(c)
		if admin {
			owner = ""
		}
		reply(c, http.StatusOK, "Foto dan video disimpan", nil, h.repo.ReplaceMedia(c, c.Param("id"), owner, in.Media))
	}
}

func (h *Handler) updateHours(c *gin.Context) {
	var in struct {
		Timezone       string                  `json:"timezone" binding:"max=40"`
		OperatingHours []models.OperatingHours `json:"operating_hours" binding:"max=50,dive"`
	}
	if !bind(c, &in) {
		return
	}
	space, err := h.repo.OwnedBy(c, c.Param("id"), middleware.UserID(c))
	if err != nil {
		reply(c, 0, "", nil, err)
		return
	}
	if in.Timezone == "" {
		in.Timezone = space.Timezone
	}
	errs := models.ValidateHours(in.OperatingHours, space.MinDurationHours)
	if !models.ValidTimezone(space.Country, in.Timezone) {
		errs = append(errs, "Zona waktu tidak sesuai dengan negara space")
	}
	if invalid(c, errs) {
		return
	}
	reply(c, http.StatusOK, "Jam operasional disimpan", nil, h.repo.ReplaceHours(c, space.ID, in.Timezone, in.OperatingHours))
}

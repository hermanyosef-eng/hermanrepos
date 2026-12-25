package handlers

import (
	"crypto/rand"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"lockinspace/space-service/internal/middleware"
	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/repository"
	"lockinspace/space-service/internal/response"
)

func (h *Handler) categories(c *gin.Context) {
	list, err := h.repo.Categories(c)
	reply(c, http.StatusOK, "OK", list, err)
}

// cities mengisi pilihan lokasi di Explore.
func (h *Handler) cities(c *gin.Context) {
	list, err := h.repo.Cities(c)
	reply(c, http.StatusOK, "OK", list, err)
}

// maxDateCandidates membatasi jumlah space yang dicek ketersediaannya dalam satu pencarian.
const maxDateCandidates = 1000

func (h *Handler) search(c *gin.Context) {
	const pageSize = 24
	query := c.Request.URL.Query()
	f, ok := searchFilter(query)
	if !ok {
		response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "sort harus "+strings.Join(repository.Sorts(), ", "))
		return
	}
	f.Limit, f.Offset = pageSize, (max(number(query, "page", maxCount), 1)-1)*pageSize
	date := c.Query("date")
	if date == "" {
		list, err := h.repo.Search(c, f)
		reply(c, http.StatusOK, "OK", list, err)
		return
	}
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "date harus berformat YYYY-MM-DD")
		return
	}
	// Ketersediaan disaring sebelum dibagi per halaman, jadi ambil semua kandidat dulu.
	offset := f.Offset
	f.Limit, f.Offset = maxDateCandidates, 0
	list, err := h.repo.Search(c, f)
	if err != nil {
		response.Internal(c, err)
		return
	}
	list, err = h.avail.Filter(c, list, date, f.Hours)
	if err != nil {
		// Lebih baik gagal daripada menampilkan space penuh sebagai tersedia.
		slog.Error("cek ketersediaan gagal", "err", err)
		response.Fail(c, http.StatusServiceUnavailable, "AVAILABILITY_UNAVAILABLE", "Ketersediaan tanggal belum bisa dicek. Coba lagi, atau cari tanpa tanggal.")
		return
	}
	response.OK(c, http.StatusOK, "OK", list[min(offset, len(list)):min(offset+pageSize, len(list))])
}

func (h *Handler) detail(c *gin.Context) {
	s, err := h.repo.ActiveBySlug(c, c.Param("slug"))
	if err == nil {
		s.Owner = h.owners.Get(c, s.ProviderID)
	}
	reply(c, http.StatusOK, "OK", s, err)
}

func (h *Handler) internalSpace(c *gin.Context) {
	s, err := h.repo.ActiveByID(c, c.Param("id"))
	reply(c, http.StatusOK, "OK", s, err)
}

func (h *Handler) mySpaces(c *gin.Context) {
	list, err := h.repo.ByProvider(c, middleware.UserID(c))
	reply(c, http.StatusOK, "OK", list, err)
}

func (h *Handler) createSpace(c *gin.Context) {
	var in models.SpaceInput
	if !bind(c, &in) || invalid(c, in.Validate()) {
		return
	}
	// Space milik admin langsung tayang: yang menyetujuinya memang admin juga.
	live, msg := middleware.IsAdmin(c), "Space dikirim. Tayang setelah disetujui admin."
	if live {
		msg = "Space sudah tayang"
	}
	s, err := h.repo.CreateSpace(c, middleware.UserID(c), makeSlug(in.Title), live, in)
	reply(c, http.StatusCreated, msg, s, err)
}

func (h *Handler) updateSpace(c *gin.Context) {
	var in models.SpaceInput
	if !bind(c, &in) || invalid(c, in.Validate()) {
		return
	}
	s, err := h.repo.UpdateSpace(c, c.Param("id"), middleware.UserID(c), in)
	reply(c, http.StatusOK, "Space disimpan", s, err)
}

// patchSpace mengubah kolom yang dikirim saja; sisanya tetap. Hasil akhirnya diperiksa dengan aturan pendaftaran.
func (h *Handler) patchSpace(c *gin.Context) {
	s, err := h.repo.OwnedBy(c, c.Param("id"), middleware.UserID(c))
	if err != nil {
		reply(c, 0, "", nil, err)
		return
	}
	in := s.Input()
	in.Media, in.OperatingHours = nil, nil // Daftar diganti utuh, bukan digabung per item.
	if !bind(c, &in) {
		return
	}
	if in.Media == nil {
		in.Media = s.Media
	}
	if in.OperatingHours == nil {
		in.OperatingHours = s.OperatingHours
	}
	if invalid(c, in.Validate()) {
		return
	}
	s, err = h.repo.UpdateSpace(c, s.ID, s.ProviderID, in)
	reply(c, http.StatusOK, "Space disimpan", s, err)
}

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

// makeSlug menambahkan akhiran acak agar judul yang sama tidak bentrok.
func makeSlug(title string) string {
	base := strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(title), "-"), "-")
	return strings.TrimPrefix(base+"-"+strings.ToLower(rand.Text()[:6]), "-")
}

func (h *Handler) adminSpaces(c *gin.Context) {
	list, err := h.repo.AllForAdmin(c)
	reply(c, http.StatusOK, "OK", list, err)
}

func (h *Handler) moderate(c *gin.Context) {
	var in struct {
		IsActive *bool `json:"is_active" binding:"required"`
	}
	if !bind(c, &in) {
		return
	}
	reply(c, http.StatusOK, "Status space diperbarui", nil, h.repo.SetActive(c, c.Param("id"), *in.IsActive))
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

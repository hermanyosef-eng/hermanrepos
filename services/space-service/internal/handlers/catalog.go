package handlers

import (
	"context"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"lockinspace/space-service/internal/geoip"
	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/repository"
	"lockinspace/space-service/internal/response"
)

// Catalog membaca space yang tayang di satu negara. Implementasinya repository.Repo.
type Catalog interface {
	Search(ctx context.Context, f repository.Filter) ([]models.Space, error)
	ActiveBySlug(ctx context.Context, slug, country string) (models.Space, error)
	Cities(ctx context.Context, country string) ([]models.City, error)
}

// Schedules menyaring space yang masih kosong di suatu tanggal. Implementasinya services.Availability.
type Schedules interface {
	Filter(ctx context.Context, spaces []models.Space, date string, hours, minCapacity int) ([]models.Space, error)
}

// OwnerCards mengisi kartu pemilik di detail space. host adalah nama yang diisi khusus untuk space itu, boleh kosong. Implementasinya services.Owners.
type OwnerCards interface {
	Get(ctx context.Context, id, host string) *models.Owner
	Cards(ctx context.Context, ids []string) map[string]*models.Owner
}

type catalogHandler struct {
	store  Catalog
	avail  Schedules
	owners OwnerCards
}

// CatalogRoutes memasang halaman publik space. Semuanya hanya menampilkan space di negara pengunjung, siapa pun yang login;
// admin melihat semua negara lewat /admin/spaces.
func CatalogRoutes(r *gin.Engine, store Catalog, avail Schedules, owners OwnerCards) {
	h := &catalogHandler{store, avail, owners}
	v1 := r.Group("/api/v1", perCountry)
	v1.GET("/geo/me", h.region)
	v1.GET("/cities", h.cities)
	v1.GET("/spaces", h.search)
	v1.GET("/spaces/:slug", h.detail)
}

// perCountry mencegah cache bersama (CDN) menyajikan jawaban satu negara ke negara lain.
func perCountry(c *gin.Context) { c.Header("Cache-Control", "private, no-store") }

func (h *catalogHandler) region(c *gin.Context) {
	country := geoip.Country(c)
	currency := models.Currency(country)
	response.OK(c, http.StatusOK, "OK", gin.H{"country": country, "supported": currency != "", "currency": currency})
}

// cities mengisi pilihan lokasi di Explore.
func (h *catalogHandler) cities(c *gin.Context) {
	list, err := h.store.Cities(c, geoip.Country(c))
	reply(c, http.StatusOK, "OK", list, err)
}

// maxDateCandidates membatasi jumlah space yang dicek ketersediaannya dalam satu pencarian.
const maxDateCandidates = 1000

func (h *catalogHandler) search(c *gin.Context) {
	const pageSize = 24
	query := c.Request.URL.Query()
	f, ok := searchFilter(query, geoip.Country(c))
	if !ok {
		response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "sort harus "+strings.Join(repository.Sorts(), ", "))
		return
	}
	f.Limit, f.Offset = pageSize, (max(number(query, "page", maxCount), 1)-1)*pageSize
	date := c.Query("date")
	if date == "" {
		list, err := h.store.Search(c, f)
		h.publish(c, list)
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
	list, err := h.store.Search(c, f)
	if err != nil {
		response.Internal(c, err)
		return
	}
	list, err = h.avail.Filter(c, list, date, f.Hours, f.MinCapacity)
	if err != nil {
		// Lebih baik gagal daripada menampilkan space penuh sebagai tersedia.
		slog.Error("cek ketersediaan gagal", "err", err)
		response.Fail(c, http.StatusServiceUnavailable, "AVAILABILITY_UNAVAILABLE", "Ketersediaan tanggal belum bisa dicek. Coba lagi, atau cari tanpa tanggal.")
		return
	}
	list = list[min(offset, len(list)):min(offset+pageSize, len(list))]
	h.publish(c, list)
	response.OK(c, http.StatusOK, "OK", list)
}

// publish mengisi kontak publik di daftar space, dengan satu permintaan ke auth-service untuk semua pemiliknya.
func (h *catalogHandler) publish(c *gin.Context, list []models.Space) {
	var ids []string
	for _, s := range list {
		if !slices.Contains(ids, s.ProviderID) {
			ids = append(ids, s.ProviderID)
		}
	}
	owners := h.owners.Cards(c, ids)
	for i := range list {
		list[i].Publish(owners[list[i].ProviderID])
	}
}

func (h *catalogHandler) detail(c *gin.Context) {
	s, err := h.store.ActiveBySlug(c, c.Param("slug"), geoip.Country(c))
	if err == nil {
		s.Owner = h.owners.Get(c, s.ProviderID, s.HostDisplayName)
		s.Publish(s.Owner)
	}
	reply(c, http.StatusOK, "OK", s, err)
}

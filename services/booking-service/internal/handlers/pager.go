package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/response"
)

// paged memasang halaman yang diminta. send mengisi header X-Total-Count; panggil sebelum menulis jawaban.
// ok false berarti ?page tidak sah dan jawabannya sudah ditulis.
func paged(c *gin.Context, fallback ...string) (send func(), ok bool) {
	raw := c.Query("page")
	if raw == "" && len(fallback) > 0 {
		raw = fallback[0] // untuk daftar yang selalu dibagi per halaman
	}
	if raw == "" {
		return func() {}, true
	}
	page, err := strconv.Atoi(raw)
	if err != nil || page < 1 || page > 1_000_000 {
		response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "page harus bilangan bulat positif")
		return nil, false
	}
	p := &models.Pager{Page: page}
	c.Set(models.PagerKey, p)
	return func() { c.Header("X-Total-Count", strconv.Itoa(p.Total)) }, true
}

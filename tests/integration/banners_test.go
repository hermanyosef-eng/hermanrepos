//go:build integration

package integration

import (
	"bytes"
	"image"
	"image/png"
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type banner struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	ImageURL  string  `json:"image_url"`
	Width     int     `json:"image_width"`
	LinkURL   *string `json:"link_url"`
	Order     int     `json:"display_order"`
	IsActive  bool    `json:"is_active"`
	CreatedBy *string `json:"created_by"`
}

type bannerList struct {
	Banners []banner `json:"banners"`
	Active  int      `json:"active_count"`
}

func pngOf(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, image.NewGray(image.Rect(0, 0, w, h))))
	return buf.Bytes()
}

func TestBannerHalamanUtama(t *testing.T) {
	admin := superadmin(t)
	const path = "/admin/banners"
	for _, token := range []string{"", register(t, "customer").Token, register(t, "spaceowner").Token} {
		call(t, http.StatusNotFound, http.MethodGet, path, token, nil)
		call(t, http.StatusNotFound, http.MethodPost, path, token, map[string]string{})
	}
	require.Empty(t, get[[]banner](t, "/banners/active", ""))

	status, e := uploadFile(t, gatewayURL, path+"/image", admin.Token, "a.png", pngOf(t, 1199, 400))
	require.Equal(t, http.StatusBadRequest, status)
	assert.Equal(t, "BANNER_TOO_SMALL", e.code())
	status, e = uploadFile(t, gatewayURL, path+"/image", admin.Token, "a.png", pngOf(t, 1500, 500))
	require.Equal(t, http.StatusCreated, status, e.Message)
	img := decode[banner](t, e).ImageURL

	body := func(title string, extra map[string]any) map[string]any {
		in := map[string]any{"title": title, "image_url": img, "image_width": 9}
		for k, v := range extra {
			in[k] = v
		}
		return in
	}
	call(t, http.StatusUnprocessableEntity, http.MethodPost, path, admin.Token, body("Jahat", map[string]any{"link_url": "javascript:alert(1)"}))

	// Delapan admin menambah bersamaan: hanya lima yang boleh aktif.
	codes := make([]int, 8)
	var wg sync.WaitGroup
	for i := range codes {
		wg.Go(func() { codes[i], _, _ = send(http.MethodPost, gatewayURL+"/api/v1"+path, admin.Token, body("Promo", nil)) })
	}
	wg.Wait()
	slices.Sort(codes)
	assert.Equal(t, []int{201, 201, 201, 201, 201, 409, 409, 409}, codes)
	list := get[bannerList](t, path, admin.Token)
	require.Equal(t, 5, list.Active)
	require.Len(t, list.Banners, 5)
	assert.Equal(t, 1500, list.Banners[0].Width, "ukuran dibaca server, bukan dari client")
	assert.Equal(t, admin.User.ID, *list.Banners[0].CreatedBy)
	for i, b := range list.Banners {
		assert.Equal(t, i, b.Order, "banner baru masuk di urutan terakhir")
	}

	patch := func(want int, id string, change map[string]any) envelope {
		return call(t, want, http.MethodPatch, path+"/"+id, admin.Token, change)
	}
	off := decode[banner](t, call(t, http.StatusCreated, http.MethodPost, path, admin.Token, body("Cadangan", map[string]any{"is_active": false, "link_url": "/explore"})))
	assert.Equal(t, "BANNER_LIMIT", patch(http.StatusConflict, off.ID, map[string]any{"is_active": true}).code())
	patch(http.StatusOK, list.Banners[0].ID, map[string]any{"title": "Masih boleh diedit saat penuh", "is_active": true})

	// Yang jadwalnya belum mulai atau sudah lewat tidak tampil.
	patch(http.StatusOK, list.Banners[0].ID, map[string]any{"starts_at": time.Now().Add(time.Hour).Format(time.RFC3339)})
	patch(http.StatusOK, list.Banners[1].ID, map[string]any{"ends_at": time.Now().Add(-time.Hour).Format(time.RFC3339)})
	patch(http.StatusOK, list.Banners[2].ID, map[string]any{"is_active": false})
	patch(http.StatusOK, off.ID, map[string]any{"is_active": true, "display_order": 0})
	patch(http.StatusOK, list.Banners[3].ID, map[string]any{"ends_at": time.Now().Add(time.Hour).Format(time.RFC3339)})
	public := get[[]banner](t, "/banners/active", "")
	require.Len(t, public, 3)
	assert.Equal(t, []string{"Cadangan", "Promo", "Promo"}, []string{public[0].Title, public[1].Title, public[2].Title})
	assert.Equal(t, "/explore", *public[0].LinkURL)
	assert.Nil(t, public[0].CreatedBy)
	assert.Nil(t, decode[banner](t, patch(http.StatusOK, off.ID, map[string]any{"link_url": nil})).LinkURL)

	// Yang kedaluwarsa tidak memakai kuota, sampai masa tayangnya diperpanjang.
	require.Equal(t, 4, get[bannerList](t, path, admin.Token).Active)
	call(t, http.StatusCreated, http.MethodPost, path, admin.Token, body("Kelima", nil))
	assert.Equal(t, "BANNER_LIMIT", patch(http.StatusConflict, list.Banners[1].ID, map[string]any{"ends_at": nil}).code())
	patch(http.StatusOK, list.Banners[1].ID, map[string]any{"title": "Tetap bisa diedit"})
	assert.Equal(t, "BANNER_SCHEDULE", patch(http.StatusBadRequest, list.Banners[0].ID, map[string]any{"ends_at": time.Now().Format(time.RFC3339)}).code())

	for _, b := range get[bannerList](t, path, admin.Token).Banners {
		call(t, http.StatusOK, http.MethodDelete, path+"/"+b.ID, admin.Token, nil)
	}
	call(t, http.StatusNotFound, http.MethodDelete, path+"/"+off.ID, admin.Token, nil)
	assert.Empty(t, get[[]banner](t, "/banners/active", ""))
}

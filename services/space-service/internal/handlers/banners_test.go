package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/repository"
	"lockinspace/space-service/internal/services"
	"lockinspace/space-service/internal/storage"
)

type memBanners struct{ list []models.Banner }

func (m *memBanners) ActiveBanners(_ context.Context, limit int) (out []models.PublicBanner, _ error) {
	for _, b := range m.list {
		if b.UsesQuota(time.Now()) && len(out) < limit {
			out = append(out, b.PublicBanner)
		}
	}
	return out, nil
}

func (m *memBanners) Banners(context.Context) ([]models.Banner, error) { return m.list, nil }

func (m *memBanners) CreateBanner(_ context.Context, userID string, in models.BannerInput, width, height int) (b models.Banner, _ error) {
	b.ID, b.Title, b.Category, b.LinkURL, b.IsActive, b.CreatedBy = bannerID, in.Title, in.Category, in.LinkURL, in.IsActive, &userID
	b.StartsAt, b.EndsAt = in.StartsAt, in.EndsAt
	b.ImageURL, b.ImageWidth, b.ImageHeight = in.ImageURL, width, height
	m.list = append(m.list, b)
	return b, nil
}

func (m *memBanners) UpdateBanner(_ context.Context, id string, change func(*models.Banner) error) (models.Banner, error) {
	for i := range m.list {
		if m.list[i].ID == id {
			b := m.list[i]
			if err := change(&b); err != nil {
				return b, err
			}
			m.list[i] = b
			return b, nil
		}
	}
	return models.Banner{}, repository.ErrNotFound
}

func (m *memBanners) DeleteBanner(context.Context, string) error { m.list = nil; return nil }

const (
	bannerID  = "11111111-1111-4111-8111-111111111111"
	bannerAPI = "http://api.test/api/v1"
)

type bannerApp struct {
	t     *testing.T
	store *memBanners
	r     *gin.Engine
	dir   string
}

func newBannerApp(t *testing.T) *bannerApp {
	gin.SetMode(gin.TestMode)
	a := &bannerApp{t, &memBanners{}, gin.New(), t.TempDir()}
	files, err := storage.NewLocal(a.dir)
	require.NoError(t, err)
	BannerRoutes(a.r, a.store, services.NewUploads(files, bannerAPI), pageSecret)
	return a
}

func (a *bannerApp) do(req *http.Request, role string) *httptest.ResponseRecorder {
	if role != "" {
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"sub": "u-" + role, "role": role, "typ": "access", "is_spaceowner": role != "customer", "exp": time.Now().Add(time.Hour).Unix(),
		}).SignedString([]byte(pageSecret))
		require.NoError(a.t, err)
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	a.r.ServeHTTP(w, req)
	return w
}

func (a *bannerApp) call(method, path, role, body string) *httptest.ResponseRecorder {
	return a.do(httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body)), role)
}

func (a *bannerApp) upload(content []byte) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	form := multipart.NewWriter(&buf)
	part, err := form.CreateFormFile("file", "banner.png")
	require.NoError(a.t, err)
	_, _ = part.Write(content)
	require.NoError(a.t, form.Close())
	req := httptest.NewRequest(http.MethodPost, BannerImagePath, &buf)
	req.Header.Set("Content-Type", form.FormDataContentType())
	return a.do(req, "co_admin")
}

func (a *bannerApp) image() string {
	w := a.upload(pngOf(a.t, 1200, 400))
	require.Equal(a.t, http.StatusCreated, w.Code, w.Body.String())
	var out struct{ Data services.UploadedImage }
	require.NoError(a.t, json.Unmarshal(w.Body.Bytes(), &out))
	assert.Equal(a.t, []int{1200, 400}, []int{out.Data.ImageWidth, out.Data.ImageHeight})
	return out.Data.ImageURL
}

func pngOf(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, image.NewGray(image.Rect(0, 0, w, h))))
	return buf.Bytes()
}

// webpOf menulis header WebP lossless; DecodeConfig tidak membaca lebih jauh dari itu.
func webpOf(w, h int) []byte {
	bits := uint32(w-1) | uint32(h-1)<<14
	data := []byte{0x2f, byte(bits), byte(bits >> 8), byte(bits >> 16), byte(bits >> 24), 0}
	return append([]byte("RIFF\x12\x00\x00\x00WEBPVP8L\x05\x00\x00\x00"), data...)
}

func TestGambarBannerDiperiksa(t *testing.T) {
	a := newBannerApp(t)
	mp4 := append([]byte("\x00\x00\x00\x18ftypmp42\x00\x00\x00\x00mp42isom"), make([]byte, 600)...)
	for name, tc := range map[string]struct {
		content []byte
		status  int
		code    string
	}{
		"kurang lebar":     {pngOf(t, 1199, 400), 400, "BANNER_TOO_SMALL"},
		"kurang tinggi":    {pngOf(t, 1200, 399), 400, "BANNER_TOO_SMALL"},
		"webp kecil":       {webpOf(800, 300), 400, "BANNER_TOO_SMALL"},
		"svg":              {[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1200" height="400"/>`), 415, "BANNER_TYPE"},
		"svg dengan xml":   {[]byte(`<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg"/>`), 415, "BANNER_TYPE"},
		"html":             {[]byte("<html><script>alert(1)</script></html>"), 415, "BANNER_TYPE"},
		"video":            {mp4, 415, "BANNER_TYPE"},
		"gif":              {[]byte("GIF89a\xb0\x04\x90\x01\x00\x00\x00"), 415, "BANNER_TYPE"},
		"png rusak":        {append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 100)...), 415, "BANNER_TYPE"},
	} {
		w := a.upload(tc.content)
		assert.Equal(t, tc.status, w.Code, name)
		assert.Contains(t, w.Body.String(), `"code":"`+tc.code+`"`, name)
	}
	left, err := os.ReadDir(a.dir)
	require.NoError(t, err)
	assert.Empty(t, left, "file yang ditolak tidak tertinggal")
	assert.Equal(t, http.StatusCreated, a.upload(webpOf(1600, 500)).Code)
	assert.True(t, strings.HasPrefix(a.image(), bannerAPI+"/media/"))
}

func TestLinkBanner(t *testing.T) {
	a := newBannerApp(t)
	img := a.image()
	body := func(link string) string {
		raw, _ := json.Marshal(map[string]any{"title": "Promo", "image_url": img, "link_url": link})
		return string(raw)
	}
	for _, bad := range []string{"javascript:alert(1)", " JaVaScRiPt:alert(1)", "java\tscript:alert(1)", "data:text/html,x", "vbscript:x", "//evil.test", `/\evil.test`, "explore", "ftp://a/b"} {
		assert.Equal(t, http.StatusUnprocessableEntity, a.call(http.MethodPost, "/admin/banners", "superadmin", body(bad)).Code, bad)
	}
	assert.Empty(t, a.store.list)
	for link, want := range map[string]any{"https://a.test/x?y=1": "https://a.test/x?y=1", "http://a.test": "http://a.test", "/explore?city=Bandung": "/explore?city=Bandung", "  ": nil} {
		a.store.list = nil
		w := a.call(http.MethodPost, "/admin/banners", "superadmin", body(link))
		require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
		var out struct{ Data map[string]any }
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out))
		assert.Equal(t, want, out.Data["link_url"])
		assert.Equal(t, "u-superadmin", out.Data["created_by"], "created_by berasal dari JWT")
	}
}

// Ukuran selalu diukur server, jadi gambar dari luar atau angka karangan client tidak diterima.
func TestGambarHarusHasilUpload(t *testing.T) {
	a := newBannerApp(t)
	for _, url := range []string{"", "https://evil.test/x.png", bannerAPI + "/media/../rahasia.png", bannerAPI + "/media/tidak-ada.png"} {
		w := a.call(http.MethodPost, "/admin/banners", "superadmin", fmt.Sprintf(`{"title":"A","image_url":%q,"image_width":5000,"image_height":5000}`, url))
		assert.Contains(t, w.Body.String(), "BANNER_IMAGE_REQUIRED", url)
	}
	require.NoError(t, os.WriteFile(a.dir+"/kecil.png", pngOf(t, 100, 100), 0o600))
	assert.Equal(t, http.StatusBadRequest, a.call(http.MethodPost, "/admin/banners", "superadmin", `{"title":"A","image_url":"`+bannerAPI+`/media/kecil.png"}`).Code)
}

func TestPatchBannerHanyaMengubahYangDikirim(t *testing.T) {
	a := newBannerApp(t)
	created := a.call(http.MethodPost, "/admin/banners", "superadmin", `{"title":"Lama","link_url":"/explore","image_url":"`+a.image()+`"}`)
	require.Equal(t, http.StatusCreated, created.Code)
	path := "/admin/banners/" + bannerID
	require.Equal(t, http.StatusOK, a.call(http.MethodPatch, path, "co_admin", `{"title":"Baru"}`).Code)
	b := a.store.list[0]
	assert.Equal(t, "Baru", b.Title)
	assert.Equal(t, "/explore", *b.LinkURL)
	assert.True(t, b.IsActive)
	require.Equal(t, http.StatusOK, a.call(http.MethodPatch, path, "co_admin", `{"link_url":null,"is_active":false}`).Code)
	assert.Nil(t, a.store.list[0].LinkURL)
	assert.False(t, a.store.list[0].IsActive)
	for body, want := range map[string]int{
		`{"link_url":"javascript:alert(1)"}`: 422, `{"category":"lain"}`: 422, `{"title":" "}`: 422, `{"display_order":-1}`: 422, `bukan json`: 400,
	} {
		assert.Equal(t, want, a.call(http.MethodPatch, path, "co_admin", body).Code, body)
	}
	assert.Equal(t, "Baru", a.store.list[0].Title)
}

func TestBannerAktifMaksimalLima(t *testing.T) {
	a := newBannerApp(t)
	w := a.call(http.MethodGet, "/banners/active", "", "")
	assert.Equal(t, http.StatusOK, w.Code)
	for i := range 7 {
		by := "u-rahasia"
		a.store.list = append(a.store.list, models.Banner{PublicBanner: models.PublicBanner{ID: fmt.Sprint(i)}, IsActive: true, CreatedBy: &by})
	}
	w = a.call(http.MethodGet, "/banners/active", "", "")
	var out struct{ Data []map[string]any }
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out))
	assert.Len(t, out.Data, models.MaxActiveBanners)
	assert.NotContains(t, w.Body.String(), "u-rahasia", "identitas admin tidak bocor ke publik")
}

func TestAdminBannerTersembunyi(t *testing.T) {
	a := newBannerApp(t)
	for _, role := range []string{"", "customer", "spaceowner"} {
		for _, r := range [][2]string{{"GET", ""}, {"POST", ""}, {"POST", "/image"}, {"PATCH", "/" + bannerID}, {"DELETE", "/" + bannerID}} {
			assert.Equal(t, http.StatusNotFound, a.call(r[0], "/admin/banners"+r[1], role, "{}").Code, "%s %v", role, r)
		}
	}
	for _, role := range []string{"superadmin", "co_admin"} {
		assert.Contains(t, a.call(http.MethodGet, "/admin/banners", role, "").Body.String(), `"active_count":0`)
	}
}

// Penyaringan di database sendiri diuji di tests/integration/banners_test.go.
func TestBannerKedaluwarsa(t *testing.T) {
	a := newBannerApp(t)
	at := func(d time.Duration) *time.Time { v := time.Now().Add(d); return &v }
	for id, ends := range map[string]*time.Time{"lewat": at(-time.Minute), "nanti": at(time.Hour), "selamanya": nil} {
		a.store.list = append(a.store.list, models.Banner{PublicBanner: models.PublicBanner{ID: id, EndsAt: ends}, IsActive: true})
	}
	body := a.call(http.MethodGet, "/banners/active", "", "").Body.String()
	assert.NotContains(t, body, `"id":"lewat"`)
	assert.Contains(t, body, `"id":"nanti"`)
	assert.Contains(t, body, `"id":"selamanya"`)
	assert.Contains(t, a.call(http.MethodGet, "/admin/banners", "superadmin", "").Body.String(), `"active_count":2`, "yang kedaluwarsa tidak memakai kuota")
}

func TestJadwalBanner(t *testing.T) {
	a := newBannerApp(t)
	img := a.image()
	post := func(starts, ends string) *httptest.ResponseRecorder {
		return a.call(http.MethodPost, "/admin/banners", "superadmin", fmt.Sprintf(`{"title":"A","image_url":%q,"starts_at":%s,"ends_at":%s}`, img, starts, ends))
	}
	const early, late = `"2030-01-01T00:00:00Z"`, `"2030-01-02T00:00:00Z"`
	for _, x := range [][2]string{{late, early}, {early, early}} {
		w := post(x[0], x[1])
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "BANNER_SCHEDULE")
	}
	assert.Empty(t, a.store.list)
	assert.Equal(t, http.StatusCreated, post("null", early).Code)
	assert.Equal(t, http.StatusCreated, post(late, "null").Code)
	a.store.list = nil
	require.Equal(t, http.StatusCreated, post(early, late).Code)
	// Hanya satu sisi yang dikirim, tetapi dibandingkan dengan yang sudah tersimpan.
	path := "/admin/banners/" + bannerID
	assert.Equal(t, http.StatusBadRequest, a.call(http.MethodPatch, path, "superadmin", `{"ends_at":`+early+`}`).Code)
	assert.Equal(t, http.StatusOK, a.call(http.MethodPatch, path, "superadmin", `{"ends_at":null}`).Code)
	assert.Nil(t, a.store.list[0].EndsAt)
}

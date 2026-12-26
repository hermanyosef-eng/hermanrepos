package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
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

// memFAQs meniru aturan SQL-nya. SQL yang sebenarnya diuji di tests/integration/faqs_test.go.
type memFAQs struct{ list []models.FAQ }

func (m *memFAQs) ActiveFAQs(_ context.Context, f models.FAQFilter) (out []models.FAQ, _ error) {
	for _, x := range m.list {
		text := strings.ToLower(x.Question + "\n" + x.Answer)
		miss := slices.ContainsFunc(f.Words, func(w string) bool { return !strings.Contains(text, strings.ToLower(w)) })
		if x.IsActive && x.Locale == f.Locale && (f.Category == "" || x.Category == f.Category) && !miss {
			out = append(out, x)
		}
	}
	return out, nil
}

func (m *memFAQs) FAQs(_ context.Context, locale string) (out []models.FAQ, _ error) {
	for _, x := range m.list {
		if x.Locale == locale {
			out = append(out, x)
		}
	}
	return out, nil
}

func (m *memFAQs) CreateFAQ(_ context.Context, userID string, in models.FAQInput) (f models.FAQ, _ error) {
	f.ID = fmt.Sprintf("11111111-1111-4111-8111-%012d", len(m.list)+1)
	f.Locale, f.Category, f.Question, f.Answer, f.ImageURL, f.IsActive = in.Locale, in.Category, in.Question, in.Answer, in.ImageURL, in.IsActive
	f.DisplayOrder, f.UpdatedBy = len(m.list), &userID
	m.list = append(m.list, f)
	return f, nil
}

func (m *memFAQs) UpdateFAQ(_ context.Context, id, userID string, change func(*models.FAQ) error) (models.FAQ, error) {
	for i := range m.list {
		if m.list[i].ID == id {
			f := m.list[i]
			if err := change(&f); err != nil {
				return f, err
			}
			f.UpdatedBy = &userID
			m.list[i] = f
			return f, nil
		}
	}
	return models.FAQ{}, repository.ErrNotFound
}

func (m *memFAQs) DeleteFAQ(_ context.Context, id string) error {
	n := len(m.list)
	m.list = slices.DeleteFunc(m.list, func(f models.FAQ) bool { return f.ID == id })
	if len(m.list) == n {
		return repository.ErrNotFound
	}
	return nil
}

type faqApp struct {
	t     *testing.T
	store *memFAQs
	r     *gin.Engine
	dir   string
}

func newFAQApp(t *testing.T) *faqApp {
	gin.SetMode(gin.TestMode)
	a := &faqApp{t, &memFAQs{}, gin.New(), t.TempDir()}
	files, err := storage.NewLocal(a.dir)
	require.NoError(t, err)
	FAQRoutes(a.r, a.store, services.NewUploads(files, bannerAPI), pageSecret)
	return a
}

func (a *faqApp) do(req *http.Request, role string) *httptest.ResponseRecorder {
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

func (a *faqApp) call(method, path, role, body string) *httptest.ResponseRecorder {
	return a.do(httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body)), role)
}

func (a *faqApp) upload(content []byte) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	form := multipart.NewWriter(&buf)
	part, err := form.CreateFormFile("file", "panduan.png")
	require.NoError(a.t, err)
	_, _ = part.Write(content)
	require.NoError(a.t, form.Close())
	req := httptest.NewRequest(http.MethodPost, FAQImagePath, &buf)
	req.Header.Set("Content-Type", form.FormDataContentType())
	return a.do(req, "co_admin")
}

func (a *faqApp) add(category, question, answer string) models.FAQ {
	raw, _ := json.Marshal(map[string]any{"locale": "id", "category": category, "question": question, "answer": answer})
	w := a.call(http.MethodPost, "/admin/faqs", "superadmin", string(raw))
	require.Equal(a.t, http.StatusCreated, w.Code, w.Body.String())
	return decodeData[models.FAQ](a.t, w)
}

func decodeData[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var out struct{ Data T }
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out), w.Body.String())
	return out.Data
}

func TestCRUDFAQ(t *testing.T) {
	a := newFAQApp(t)
	f := a.add("Payment", "  Kapan refund masuk? ", "**Tiga** hari")
	assert.Equal(t, "Kapan refund masuk?", f.Question)
	assert.Equal(t, "u-superadmin", *f.UpdatedBy, "updated_by berasal dari JWT")
	assert.True(t, f.IsActive)
	assert.Contains(t, f.HTML, "<strong>Tiga</strong>")

	path := "/admin/faqs/" + f.ID
	w := a.call(http.MethodPatch, path, "co_admin", `{"is_active":false,"locale":"en"}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	got := a.store.list[0]
	assert.False(t, got.IsActive)
	assert.Equal(t, []string{"Kapan refund masuk?", "Payment", "id"}, []string{got.Question, got.Category, got.Locale}, "kolom lain tidak berubah, bahasanya juga")
	assert.Equal(t, "u-co_admin", *got.UpdatedBy)
	assert.Len(t, decodeData[[]models.FAQ](t, a.call(http.MethodGet, "/admin/faqs?locale=id", "co_admin", "")), 1, "admin tetap melihat yang nonaktif")
	assert.Equal(t, "[]", string(decodeData[json.RawMessage](t, a.call(http.MethodGet, "/faqs?locale=id", "", ""))))

	require.Equal(t, http.StatusOK, a.call(http.MethodPatch, path, "co_admin", `{"category":"Booking","question":"Baru","answer":"Isi","display_order":7}`).Code)
	assert.Equal(t, 7, a.store.list[0].DisplayOrder)
	require.Equal(t, http.StatusOK, a.call(http.MethodDelete, path, "co_admin", "").Code)
	assert.Equal(t, http.StatusNotFound, a.call(http.MethodDelete, path, "co_admin", "").Code)
	assert.Equal(t, http.StatusNotFound, a.call(http.MethodPatch, path, "co_admin", `{}`).Code)
}

func TestIsianFAQ(t *testing.T) {
	a := newFAQApp(t)
	f := a.add("General", "A", "B")
	for body, want := range map[string]int{
		`{"locale":"es"}`: 422, `{"category":"Lain"}`: 422, `{"question":" "}`: 422, `{"answer":""}`: 422, `{"display_order":-1}`: 422,
		`{"question":"` + strings.Repeat("a", 301) + `"}`: 422, `bukan json`: 400,
	} {
		if !strings.Contains(body, "locale") {
			assert.Equal(t, want, a.call(http.MethodPatch, "/admin/faqs/"+f.ID, "superadmin", body).Code, body)
		}
		full := strings.Replace(`{"locale":"id","question":"A","answer":"B",`+strings.TrimPrefix(body, "{"), "bukan json", "x", 1)
		assert.Equal(t, want, a.call(http.MethodPost, "/admin/faqs", "superadmin", full).Code, full)
	}
	assert.Len(t, a.store.list, 1)
	assert.Equal(t, 422, a.call(http.MethodGet, "/admin/faqs?locale=es", "superadmin", "").Code)
}

func TestCariFAQ(t *testing.T) {
	a := newFAQApp(t)
	a.add("Booking", "Berapa lama durasi booking?", "Maksimal 72 jam")
	a.add("Cancellation & Refund", "Kapan refund masuk?", "Setelah booking dibatalkan")
	for query, want := range map[string][]string{
		"":                                  {"Berapa lama durasi booking?", "Kapan refund masuk?"},
		"&q=REFUND":                         {"Kapan refund masuk?"},
		"&q=72":                             {"Berapa lama durasi booking?"},
		"&q=masuk+dibatalkan":               {"Kapan refund masuk?"},
		"&q=tidak+ada":                      {},
		"&category=Booking":                 {"Berapa lama durasi booking?"},
		"&category=Cancellation+%26+Refund": {"Kapan refund masuk?"},
		"&category=Booking&q=refund":        {},
	} {
		w := a.call(http.MethodGet, "/faqs?locale=id"+query, "", "")
		require.Equal(t, http.StatusOK, w.Code, query)
		got := []string{}
		for _, f := range decodeData[[]models.PublicFAQ](t, w) {
			got = append(got, f.Question)
		}
		assert.Equal(t, want, got, query)
		assert.NotContains(t, w.Body.String(), "updated_by", "identitas admin tidak bocor ke publik")
	}
	assert.Equal(t, 422, a.call(http.MethodGet, "/faqs?q="+strings.Repeat("a", 101), "", "").Code)
}

func TestAdminFAQTersembunyi(t *testing.T) {
	a := newFAQApp(t)
	id := a.add("General", "A", "B").ID
	for _, role := range []string{"", "customer", "spaceowner"} {
		for _, r := range [][2]string{{"GET", ""}, {"POST", ""}, {"POST", "/image"}, {"PATCH", "/" + id}, {"DELETE", "/" + id}} {
			assert.Equal(t, http.StatusNotFound, a.call(r[0], "/admin/faqs"+r[1], role, `{"question":"X"}`).Code, "%s %v", role, r)
		}
	}
	assert.Equal(t, "A", a.store.list[0].Question)
}

func TestJawabanFAQAman(t *testing.T) {
	a := newFAQApp(t)
	f := a.add("General", "A", "<script>alert(1)</script><img src=x onerror=alert(1)>\n\n[klik](javascript:alert(1)) **aman**")
	assert.Contains(t, f.HTML, "<strong>aman</strong>")
	for _, bad := range []string{"<script", "onerror", "javascript:"} {
		assert.NotContains(t, f.HTML, bad)
	}
}

func TestGambarFAQ(t *testing.T) {
	a := newFAQApp(t)
	for name, content := range map[string][]byte{
		"svg":       []byte(`<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"/>`),
		"html":      []byte("<html><script>alert(1)</script></html>"),
		"gif":       []byte("GIF89a\xb0\x04\x90\x01\x00\x00\x00"),
		"video":     append([]byte("\x00\x00\x00\x18ftypmp42\x00\x00\x00\x00mp42isom"), make([]byte, 600)...),
		"png rusak": append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 100)...),
	} {
		w := a.upload(content)
		assert.Equal(t, http.StatusUnsupportedMediaType, w.Code, name)
		assert.Contains(t, w.Body.String(), "FAQ_IMAGE_TYPE", name)
	}
	left, err := os.ReadDir(a.dir)
	require.NoError(t, err)
	assert.Empty(t, left, "file yang ditolak tidak tertinggal")

	assert.Equal(t, http.StatusCreated, a.upload(webpOf(300, 200)).Code)
	w := a.upload(pngOf(t, 40, 30))
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	img := decodeData[services.UploadedImage](t, w).ImageURL

	path := "/admin/faqs/" + a.add("General", "A", "B").ID
	for _, bad := range []string{"https://evil.test/x.png", "javascript:alert(1)", bannerAPI + "/media/../rahasia.png", bannerAPI + "/media/tidak-ada.png"} {
		w := a.call(http.MethodPatch, path, "superadmin", fmt.Sprintf(`{"image_url":%q}`, bad))
		assert.Contains(t, w.Body.String(), "FAQ_IMAGE_INVALID", bad)
	}
	require.Equal(t, http.StatusOK, a.call(http.MethodPatch, path, "superadmin", fmt.Sprintf(`{"image_url":%q}`, img)).Code)
	require.Equal(t, http.StatusOK, a.call(http.MethodPatch, path, "superadmin", `{"question":"Tanpa menyebut gambar"}`).Code)
	assert.Equal(t, img, *a.store.list[0].ImageURL)
	require.Equal(t, http.StatusOK, a.call(http.MethodPatch, path, "superadmin", `{"image_url":null}`).Code)
	assert.Nil(t, a.store.list[0].ImageURL)
}

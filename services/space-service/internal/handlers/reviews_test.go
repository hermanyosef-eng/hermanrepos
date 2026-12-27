package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"math"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/repository"
	"lockinspace/space-service/internal/services"
	"lockinspace/space-service/internal/storage"
)

const (
	doneID   = "11111111-1111-4111-8111-111111111111"
	done2ID  = "22222222-2222-4222-8222-222222222222"
	activeID = "33333333-3333-4333-8333-333333333333"
	alienID  = "44444444-4444-4444-8444-444444444444"
	ratedID  = "55555555-5555-4555-8555-555555555555"
)

// memReviews meniru transaksi dan aturan kepemilikannya. SQL yang sebenarnya diuji di tests/integration/reviews_test.go.
type memReviews struct {
	list  []models.Review
	taken map[string]bool // booking yang sudah diulas
	space models.Space
}

func (m *memReviews) CreateReview(_ context.Context, b models.BookingRef, in models.ReviewInput) (models.Review, error) {
	if m.taken[b.ID] {
		return models.Review{}, repository.ErrDuplicate
	}
	v := models.Review{ID: b.ID, UserID: b.RenterID, Rating: in.Rating, Comment: in.Comment, PhotoURLs: in.PhotoURLs, CreatedAt: time.Now()}
	m.taken[b.ID], m.list = true, append(m.list, v)
	sum := 0
	for _, x := range m.list {
		sum += x.Rating
	}
	m.space.ReviewCount = len(m.list)
	m.space.AvgRating = math.Round(float64(sum)/float64(len(m.list))*100) / 100
	return v, nil
}
func (m *memReviews) HasReview(_ context.Context, id string) (bool, error) { return m.taken[id], nil }
func (m *memReviews) SpaceReviews(_ context.Context, id, _ string, _ int) (models.ReviewPage, error) {
	if id != m.space.ID {
		return models.ReviewPage{}, repository.ErrNotFound
	}
	return models.ReviewPage{Reviews: m.list, Total: len(m.list)}, nil
}
func (m *memReviews) OwnerReviews(_ context.Context, owner string, _ int) (models.ReviewPage, error) {
	if owner != m.space.ProviderID {
		return models.ReviewPage{Reviews: []models.Review{}}, nil
	}
	return models.ReviewPage{Reviews: m.list, Total: len(m.list)}, nil
}
func (m *memReviews) ReplyReview(_ context.Context, id, owner, text string) (models.Review, error) {
	for i := range m.list {
		if m.list[i].ID == id && owner == m.space.ProviderID {
			now := time.Now()
			m.list[i].OwnerReply, m.list[i].OwnerRepliedAt = &text, &now
			return m.list[i], nil
		}
	}
	return models.Review{}, repository.ErrNotFound
}
func (m *memReviews) ReviewedBookings(context.Context, string) ([]string, error) { return nil, nil }

// ratedCatalog membaca space yang sama dengan memReviews, supaya GET /spaces memperlihatkan rating terbarunya.
type ratedCatalog struct {
	*memSpaces
	reviews *memReviews
}

func (c ratedCatalog) Search(context.Context, repository.Filter) ([]models.Space, error) {
	return []models.Space{c.reviews.space}, nil
}

func (c ratedCatalog) Count(context.Context, repository.Filter) (int, error) { return 1, nil }

type memBookings map[string]models.BookingRef

func (m memBookings) Get(_ context.Context, id string) (models.BookingRef, error) {
	b, ok := m[id]
	if !ok {
		return b, services.ErrBookingNotFound
	}
	return b, nil
}

type fakeNames struct{}

func (fakeNames) PublicNames(context.Context, []string) map[string]string {
	return map[string]string{"u-customer": "Sari"}
}

type reviewApp struct {
	*faqApp
	reviews *memReviews
}

func newReviewApp(t *testing.T) *reviewApp {
	gin.SetMode(gin.TestMode)
	files, err := storage.NewLocal(t.TempDir())
	require.NoError(t, err)
	a := &reviewApp{&faqApp{t: t, r: gin.New()}, &memReviews{taken: map[string]bool{}, space: models.Space{ID: ratedID, ProviderID: "u-spaceowner"}}}
	bookings := memBookings{}
	for id, status := range map[string]string{doneID: "COMPLETED", done2ID: "COMPLETED", activeID: "CONFIRMED"} {
		bookings[id] = models.BookingRef{ID: id, SpaceID: ratedID, RoomID: ratedID, RenterID: "u-customer", Status: status}
	}
	bookings[alienID] = models.BookingRef{ID: alienID, SpaceID: ratedID, RoomID: ratedID, RenterID: "u-lain", Status: "COMPLETED"}
	CatalogRoutes(a.r, ratedCatalog{&memSpaces{}, a.reviews}, nil, noOwners{})
	ReviewRoutes(a.r, a.reviews, bookings, fakeNames{}, services.NewUploads(files, bannerAPI), pageSecret)
	return a
}

// write mengirim ulasan untuk booking. fields adalah isi JSON selain booking_id.
func (a *reviewApp) write(booking, role, fields string) *httptest.ResponseRecorder {
	return a.call(http.MethodPost, "/spaces/"+ratedID+"/reviews", role, `{"booking_id":"`+booking+`",`+fields+`}`)
}

// listed adalah rating space di GET /spaces.
func (a *reviewApp) listed() (avg float64, count int) {
	a.t.Helper()
	w := a.call(http.MethodGet, "/spaces", "", "")
	require.Equal(a.t, 200, w.Code, w.Body.String())
	list := decodeData[[]models.Space](a.t, w)
	require.Len(a.t, list, 1)
	return list[0].AvgRating, list[0].ReviewCount
}

func (a *reviewApp) photo(booking string, content []byte) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	form := multipart.NewWriter(&buf)
	part, err := form.CreateFormFile("file", "foto.png")
	require.NoError(a.t, err)
	_, _ = part.Write(content)
	require.NoError(a.t, form.Close())
	req := httptest.NewRequest(http.MethodPost, strings.Replace(ReviewPhotoPath, ":id", booking, 1), &buf)
	req.Header.Set("Content-Type", form.FormDataContentType())
	return a.do(req, "customer")
}

func errorCode(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var e struct{ Error *struct{ Code string } }
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &e), w.Body.String())
	if e.Error == nil {
		return ""
	}
	return e.Error.Code
}

func TestUlasanHanyaUntukBookingSelesaiMilikSendiri(t *testing.T) {
	const good = `"rating":5,"comment":"Akustiknya bagus"`
	for _, tc := range []struct {
		name, id, role, body string
		want                 int
		code                 string
	}{
		{"belum selesai", activeID, "customer", good, 400, "BOOKING_NOT_COMPLETED"},
		{"milik orang lain", alienID, "customer", good, 404, "NOT_FOUND"},
		{"pemilik space", doneID, "spaceowner", good, 404, "NOT_FOUND"},
		{"booking tidak ada", ratedID, "customer", good, 404, "NOT_FOUND"},
		{"tanpa booking_id", "", "customer", good, 400, "VALIDATION"},
		{"tanpa login", doneID, "", good, 401, "UNAUTHORIZED"},
		{"tanpa rating", doneID, "customer", `"comment":"x"`, 400, "VALIDATION"},
		{"rating null", doneID, "customer", `"rating":null,"comment":"x"`, 400, "VALIDATION"},
		{"rating 0", doneID, "customer", `"rating":0,"comment":"x"`, 400, "VALIDATION"},
		{"rating 6", doneID, "customer", `"rating":6,"comment":"x"`, 400, "VALIDATION"},
		{"rating pecahan", doneID, "customer", `"rating":4.5,"comment":"x"`, 400, "INVALID_JSON"},
		{"komentar kosong", doneID, "customer", `"rating":5,"comment":"  "`, 400, "VALIDATION"},
		{"empat foto", doneID, "customer", `"rating":5,"comment":"x","photo_urls":["a","b","c","d"]`, 400, "VALIDATION"},
		{"foto dari luar", doneID, "customer", `"rating":5,"comment":"x","photo_urls":["https://jahat.test/a.png"]`, 422, "REVIEW_PHOTO_INVALID"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newReviewApp(t)
			w := a.write(tc.id, tc.role, tc.body)
			assert.Equal(t, tc.want, w.Code, w.Body.String())
			assert.Equal(t, tc.code, errorCode(t, w))
			assert.Empty(t, a.reviews.list)
			assert.Zero(t, a.reviews.space.ReviewCount)
		})
	}
}

func TestUlasanDiSpaceLainDitolak(t *testing.T) {
	a := newReviewApp(t)
	body := `{"booking_id":"` + doneID + `","rating":5,"comment":"Bagus"}`
	for _, path := range []string{"/spaces/" + alienID + "/reviews", "/spaces/bukan-uuid/reviews"} {
		assert.Equal(t, 404, a.call(http.MethodPost, path, "customer", body).Code, path)
	}
	assert.Empty(t, a.reviews.list)
}

func TestUlasanMemperbaruiRatingSpace(t *testing.T) {
	a := newReviewApp(t)
	photo := a.photo(doneID, pngOf(t, 4, 3))
	require.Equal(t, 201, photo.Code, photo.Body.String())
	url := decodeData[services.UploadedImage](t, photo).ImageURL

	w := a.write(doneID, "customer", `"rating":5,"comment":" Bagus ","photo_urls":["`+url+`"]`)
	require.Equal(t, 201, w.Code, w.Body.String())
	v := decodeData[models.Review](t, w)
	assert.Equal(t, "Bagus", v.Comment)
	assert.Equal(t, "Sari", v.ReviewerName)
	assert.Equal(t, []string{url}, v.PhotoURLs)

	avg, count := a.listed()
	assert.Equal(t, 5.0, avg)
	assert.Equal(t, 1, count)

	require.Equal(t, 201, a.write(done2ID, "customer", `"rating":4,"comment":"Oke"`).Code)
	avg, count = a.listed()
	assert.Equal(t, 4.5, avg)
	assert.Equal(t, 2, count)

	// Satu booking, satu ulasan. Fotonya juga tidak bisa ditambah lagi.
	again := a.write(doneID, "customer", `"rating":1,"comment":"Ganti"`)
	assert.Equal(t, 409, again.Code)
	assert.Equal(t, "REVIEW_EXISTS", errorCode(t, again))
	assert.Equal(t, 409, a.photo(doneID, pngOf(t, 4, 3)).Code)
	assert.Equal(t, 2, a.reviews.space.ReviewCount)

	public := a.call(http.MethodGet, "/spaces/"+ratedID+"/reviews", "", "")
	require.Equal(t, 200, public.Code)
	assert.Len(t, decodeData[models.ReviewPage](t, public).Reviews, 2)
	assert.NotContains(t, public.Body.String(), "u-customer", "ID user tidak dikirim ke publik")
	assert.Equal(t, 404, a.call(http.MethodGet, "/spaces/"+alienID+"/reviews", "", "").Code)
}

func TestFotoUlasanDiperiksaIsinya(t *testing.T) {
	a := newReviewApp(t)
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)
	mp4 := append([]byte{0, 0, 0, 0x18}, []byte("ftypmp42\x00\x00\x00\x00mp42isom")...)
	for name, content := range map[string][]byte{"svg": svg, "video": mp4, "teks": []byte("halo"), "png palsu": []byte("\x89PNG\r\n\x1a\nbukan")} {
		w := a.photo(doneID, content)
		assert.Equal(t, 415, w.Code, name)
		assert.Equal(t, "REVIEW_PHOTO_TYPE", errorCode(t, w), name)
	}
	assert.Equal(t, 400, a.photo(activeID, pngOf(t, 4, 3)).Code, "booking belum selesai")
	assert.Equal(t, 404, a.photo(alienID, pngOf(t, 4, 3)).Code, "booking orang lain")
}

func TestBalasanHanyaDariPemilikSpace(t *testing.T) {
	a := newReviewApp(t)
	require.Equal(t, 201, a.write(doneID, "customer", `"rating":3,"comment":"AC kurang dingin"`).Code)
	path := "/owner/reviews/" + doneID + "/reply"
	const body = `{"reply":"Terima kasih, sudah kami perbaiki."}`

	assert.Equal(t, 401, a.call(http.MethodPost, path, "", body).Code)
	assert.Equal(t, 403, a.call(http.MethodPost, path, "customer", body).Code)
	assert.Equal(t, 404, a.call(http.MethodPost, path, "superadmin", body).Code, "punya akses owner, tapi bukan pemilik space ini")
	assert.Equal(t, 422, a.call(http.MethodPost, path, "spaceowner", `{"reply":" "}`).Code)
	assert.Nil(t, a.reviews.list[0].OwnerReply)

	require.Equal(t, 200, a.call(http.MethodPost, path, "spaceowner", body).Code)
	require.Equal(t, 200, a.call(http.MethodPost, path, "spaceowner", `{"reply":"Sudah diperbaiki."}`).Code)
	assert.Equal(t, "Sudah diperbaiki.", *a.reviews.list[0].OwnerReply)

	assert.Len(t, decodeData[models.ReviewPage](t, a.call(http.MethodGet, "/owner/reviews", "spaceowner", "")).Reviews, 1)
	assert.Empty(t, decodeData[models.ReviewPage](t, a.call(http.MethodGet, "/owner/reviews", "superadmin", "")).Reviews)
}

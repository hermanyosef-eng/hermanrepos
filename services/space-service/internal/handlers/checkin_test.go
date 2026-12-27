package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/space-service/internal/middleware"
	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/repository"
)

// memCheckin meniru satu space milik u-spaceowner. SQL-nya diuji di tests/integration/webcheckin_test.go.
type memCheckin struct {
	hash     string
	version  int64
	attempts int
}

const (
	checkinCode = "a1b2c3d4e5f6"
	staffCode   = "0f1e2d3c4b5a69788796a5b4c3d2e1f0"
)

func (m *memCheckin) CheckinSettings(_ context.Context, id, owner string) (models.CheckinSettings, error) {
	if id != ratedID || owner != "u-spaceowner" {
		return models.CheckinSettings{}, repository.ErrNotFound
	}
	return models.CheckinSettings{SpaceTitle: "Ruang", CheckinCode: checkinCode, StaffCode: staffCode, StaffPINSet: m.hash != ""}, nil
}
func (m *memCheckin) SetStaffPIN(ctx context.Context, id, owner, hash string) (models.CheckinSettings, error) {
	if _, err := m.CheckinSettings(ctx, id, owner); err != nil {
		return models.CheckinSettings{}, err
	}
	m.hash, m.version, m.attempts = hash, time.Now().UnixNano(), 0
	return m.CheckinSettings(ctx, id, owner)
}
func (m *memCheckin) CheckinSpace(_ context.Context, code string) (models.CheckinSpace, error) {
	if code != checkinCode {
		return models.CheckinSpace{}, repository.ErrNotFound
	}
	return models.CheckinSpace{ID: ratedID, StaffPINVersion: m.version}, nil
}
func (m *memCheckin) StaffSpace(_ context.Context, code string) (models.CheckinSpace, error) {
	if code != staffCode {
		return models.CheckinSpace{}, repository.ErrNotFound
	}
	return models.CheckinSpace{ID: ratedID, StaffPINVersion: m.version}, nil
}
func (m *memCheckin) AttemptStaffPIN(ctx context.Context, code string) (string, models.CheckinSpace, error) {
	out, err := m.StaffSpace(ctx, code)
	switch {
	case err != nil:
	case m.hash == "":
		err = repository.ErrPINOff
	case m.attempts >= models.MaxPINAttempts:
		err = repository.ErrPINLocked
	default:
		m.attempts++
	}
	return m.hash, out, err
}
func (m *memCheckin) ClearPINAttempts(context.Context, string) error { m.attempts = 0; return nil }

func newCheckinApp(t *testing.T) (*faqApp, *memCheckin) {
	gin.SetMode(gin.TestMode)
	a, m := &faqApp{t: t, r: gin.New()}, &memCheckin{}
	CheckinRoutes(a.r, m, "https://app.test", pageSecret)
	return a, m
}

func verifyPIN(a *faqApp, code, pin string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/internal/staff-checkin/"+code+"/verify-pin", strings.NewReader(`{"pin":"`+pin+`"}`))
	req.Header.Set(middleware.InternalHeader, middleware.InternalToken(pageSecret))
	return a.do(req, "")
}

const (
	settingsPath = "/owner/spaces/" + ratedID + "/checkin-settings"
	pinPath      = "/owner/spaces/" + ratedID + "/staff-pin"
)

func TestPengaturanCheckinHanyaUntukPemilik(t *testing.T) {
	a, m := newCheckinApp(t)
	w := a.call(http.MethodGet, settingsPath, "spaceowner", "")
	require.Equal(t, 200, w.Code, w.Body.String())
	got := decodeData[models.CheckinSettings](t, w)
	assert.Equal(t, "https://app.test/checkin/"+checkinCode, got.CustomerURL)
	assert.Equal(t, "https://app.test/staff/checkin/"+staffCode, got.StaffURL)
	assert.False(t, got.StaffPINSet)

	for role, want := range map[string]int{"": 401, "customer": 403, "superadmin": 404} { // admin ini bukan pemiliknya
		assert.Equal(t, want, a.call(http.MethodGet, settingsPath, role, "").Code, role)
		assert.Equal(t, want, a.call(http.MethodPost, pinPath, role, `{"pin":"482913"}`).Code, role)
	}
	assert.Empty(t, m.hash)
	assert.Equal(t, 401, a.do(httptest.NewRequest(http.MethodGet, "/internal/checkin/"+checkinCode, nil), "spaceowner").Code, "rute internal")
}

func TestPINStafDisimpanSebagaiHash(t *testing.T) {
	a, m := newCheckinApp(t)
	for _, pin := range []string{"", "12345", "1234567", "12a456", "١٢٣٤٥٦", "111111", "123456", "654321", "567890"} {
		assert.Equal(t, 422, a.call(http.MethodPost, pinPath, "spaceowner", `{"pin":"`+pin+`"}`).Code, pin)
	}
	assert.Empty(t, m.hash)

	w := a.call(http.MethodPost, pinPath, "spaceowner", `{"pin":"482913"}`)
	require.Equal(t, 200, w.Code, w.Body.String())
	assert.True(t, decodeData[models.CheckinSettings](t, w).StaffPINSet)
	assert.True(t, strings.HasPrefix(m.hash, "$2a$"), "bcrypt")
	assert.NotContains(t, w.Body.String(), "482913")
	assert.NotContains(t, w.Body.String(), m.hash)
}

func TestResetPINMenggagalkanPINLama(t *testing.T) {
	a, _ := newCheckinApp(t)
	assert.Equal(t, "STAFF_PORTAL_OFF", errorCode(t, verifyPIN(a, staffCode, "482913")))
	set := func(body string) { require.Equal(t, 200, a.call(http.MethodPost, pinPath, "spaceowner", body).Code) }

	set(`{"pin":"482913"}`)
	first := verifyPIN(a, staffCode, "482913")
	require.Equal(t, 200, first.Code, first.Body.String())
	assert.Equal(t, 404, verifyPIN(a, checkinCode, "482913").Code, "kode di poster customer tidak membuka portal staf")

	set(`{"pin":"730164"}`)
	old := verifyPIN(a, staffCode, "482913")
	assert.Equal(t, 401, old.Code)
	assert.Equal(t, "STAFF_PIN_WRONG", errorCode(t, old))
	second := verifyPIN(a, staffCode, "730164")
	require.Equal(t, 200, second.Code)
	assert.NotEqual(t, decodeData[models.CheckinSpace](t, first).StaffPINVersion, decodeData[models.CheckinSpace](t, second).StaffPINVersion)

	set(`{"disable":true}`)
	assert.Equal(t, 403, verifyPIN(a, staffCode, "730164").Code)
}

func TestTebakanPINDibatasi(t *testing.T) {
	a, _ := newCheckinApp(t)
	require.Equal(t, 200, a.call(http.MethodPost, pinPath, "spaceowner", `{"pin":"482913"}`).Code)
	for range models.MaxPINAttempts {
		assert.Equal(t, 401, verifyPIN(a, staffCode, "000001").Code)
	}
	w := verifyPIN(a, staffCode, "482913")
	assert.Equal(t, 429, w.Code, "PIN yang benar pun ditahan setelah batasnya habis")
	assert.Equal(t, "STAFF_PIN_LOCKED", errorCode(t, w))
}

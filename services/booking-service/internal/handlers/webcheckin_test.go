package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lockinspace/booking-service/internal/config"
	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/services"
)

func (s *store) ByRenter(_ context.Context, renter string) ([]models.Booking, error) {
	var out []models.Booking
	for _, b := range s.bookings {
		if b.RenterID == renter {
			out = append(out, b)
		}
	}
	return out, nil
}

func (s *store) PaidBetween(_ context.Context, space string, from, to time.Time) ([]models.Booking, error) {
	out := []models.Booking{}
	for _, b := range s.bookings {
		if b.SpaceID == space && b.StartTime.Before(to) && b.EndTime.After(from) && b.Status != models.StatusPending && b.Status != models.StatusCancelled {
			out = append(out, b)
		}
	}
	slices.SortFunc(out, func(a, b models.Booking) int { return a.StartTime.Compare(b.StartTime) })
	return out, nil
}

const (
	deskCode  = "a1b2c3d4e5f6"
	deskOther = "ffffffffffff" // space lain
	thirdID   = "99999999-9999-4999-8999-999999999999"
)

// desk adalah booking-service dengan space-service palsu yang PIN-nya bisa diganti.
type desk struct {
	client
	store   *store
	pin     string
	version int64
}

func newDesk(t *testing.T, bookings ...models.Booking) *desk {
	t.Helper()
	gin.SetMode(gin.TestMode)
	d := &desk{pin: "482913", version: 1}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, middleware.InternalToken(secret), r.Header.Get(middleware.InternalHeader))
		space := map[string]any{"id": spaceID, "title": "Ruang", "timezone": "Asia/Jakarta", "staff_pin_version": d.version, "rooms": map[string]string{spaceID: "Studio B"}}
		var data any = space
		switch r.URL.Path {
		case "/internal/users":
			data = []map[string]any{{"id": "customer", "name": "Sari Rahasia", "public_name": "Sari R.", "contact_phone": "+628111"}}
		case "/internal/checkin/" + deskCode, "/internal/staff-checkin/" + deskCode:
		case "/internal/checkin/" + deskOther, "/internal/staff-checkin/" + deskOther:
			space["id"] = thirdID
		case "/internal/staff-checkin/" + deskCode + "/verify-pin":
			var in struct{ PIN string }
			_ = json.NewDecoder(r.Body).Decode(&in)
			switch {
			case d.pin == "":
				w.WriteHeader(http.StatusForbidden)
			case in.PIN == "999999":
				w.WriteHeader(http.StatusTooManyRequests)
			case in.PIN != d.pin:
				w.WriteHeader(http.StatusUnauthorized)
			}
		default:
			w.WriteHeader(http.StatusNotFound)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	}))
	t.Cleanup(upstream.Close)
	cfg := config.Config{JWTSecret: secret, AuthServiceURL: upstream.URL, SpaceServiceURL: upstream.URL,
		Region: config.Region{Country: "ID", Currency: "IDR", Timezone: "Asia/Jakarta"}, Payment: config.Payment{Provider: "dummy"}}
	d.store = &store{bookings: map[string]models.Booking{}}
	for _, b := range bookings {
		d.store.bookings[b.ID] = b
	}
	r := gin.New()
	Routes(r, services.NewBookings(cfg, d.store, silentBus{}, d.store), cfg)
	d.client = client{t, r}
	return d
}

func (d *desk) staff(token, method, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/api/v1/staff/checkin/"+path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	d.r.ServeHTTP(w, req)
	return w
}

func (d *desk) login(pin string) *httptest.ResponseRecorder {
	return d.do("", "POST", "/staff/checkin/"+deskCode+"/verify", `{"pin":"`+pin+`"}`)
}

func (d *desk) token() string {
	d.t.Helper()
	w := d.login(d.pin)
	require.Equal(d.t, 200, w.Code, w.Body.String())
	var e struct{ Data services.StaffSession }
	require.NoError(d.t, json.Unmarshal(w.Body.Bytes(), &e))
	assert.WithinDuration(d.t, time.Now().Add(8*time.Hour), e.Data.ExpiresAt, time.Minute)
	return e.Data.Token
}

// in membuat booking lunas 2 jam yang mulai sekian lama dari sekarang.
func in(d time.Duration, change ...func(*models.Booking)) models.Booking {
	b := confirmed(paidID, time.Now().Add(d))
	for _, f := range change {
		f(&b)
	}
	return b
}

func TestSelfCheckinHanyaUntukBookingSekarang(t *testing.T) {
	status := func(s string) func(*models.Booking) { return func(b *models.Booking) { b.Status = s } }
	for _, tc := range []struct {
		name    string
		booking models.Booking
		who     string
		code    string
		want    int
		err     string
	}{
		{"50 menit sebelum mulai", in(50 * time.Minute), "customer:customer", deskCode, 200, ""},
		{"sesi sedang berjalan", in(-time.Hour), "customer:customer", deskCode, 200, ""},
		{"masih 70 menit lagi", in(70 * time.Minute), "customer:customer", deskCode, 404, "CHECKIN_NO_BOOKING"},
		{"besok", in(24 * time.Hour), "customer:customer", deskCode, 404, "CHECKIN_NO_BOOKING"},
		{"sudah lewat", in(-3 * time.Hour), "customer:customer", deskCode, 404, "CHECKIN_NO_BOOKING"},
		{"belum dibayar", in(0, status(models.StatusPending)), "customer:customer", deskCode, 404, "CHECKIN_NO_BOOKING"},
		{"dibatalkan", in(0, status(models.StatusCancelled)), "customer:customer", deskCode, 404, "CHECKIN_NO_BOOKING"},
		{"booking orang lain", in(0), "customer:lain", deskCode, 404, "CHECKIN_NO_BOOKING"},
		{"QR space lain", in(0), "customer:customer", deskOther, 404, "CHECKIN_NO_BOOKING"},
		{"kode tidak dikenal", in(0), "customer:customer", "tidakada", 404, "CHECKIN_CODE_UNKNOWN"},
		{"kode berisi karakter lain", in(0), "customer:customer", "a.b%3Fx", 404, "CHECKIN_CODE_UNKNOWN"},
		{"tanpa login", in(0), "", deskCode, 401, "UNAUTHORIZED"},
		{"admin", in(0), "superadmin:admin", deskCode, 403, "FORBIDDEN"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDesk(t, tc.booking)
			w := d.do(tc.who, "POST", "/checkin/"+tc.code, "")
			require.Equal(t, tc.want, w.Code, w.Body.String())
			assert.Equal(t, tc.err, code(t, w.Body.Bytes()))
			got := d.store.bookings[paidID]
			if tc.want == 200 {
				assert.Equal(t, models.StatusCheckedIn, got.Status)
				assert.NotNil(t, got.CheckedInAt)
			} else {
				assert.Equal(t, tc.booking.Status, got.Status)
				assert.Nil(t, got.CheckedInAt)
			}
		})
	}
}

func TestHalamanSelfCheckin(t *testing.T) {
	find := func(d *desk) (out services.SelfCheckin) {
		t.Helper()
		w := d.do("customer:customer", "GET", "/checkin/"+deskCode, "")
		require.Equal(t, 200, w.Code, w.Body.String())
		var e struct{ Data services.SelfCheckin }
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &e))
		return e.Data
	}
	later := in(5*time.Hour, func(b *models.Booking) { b.ID = otherID })
	got := find(newDesk(t, later))
	assert.Equal(t, "Ruang", got.SpaceTitle)
	assert.Nil(t, got.Booking)
	require.NotNil(t, got.OpensAt)
	assert.True(t, got.OpensAt.Equal(later.StartTime.Add(-time.Hour)))

	// Dua booking berurutan: yang belum check-in didahulukan, lalu yang sudah tetap bisa dilihat.
	d := newDesk(t, in(-90*time.Minute), in(30*time.Minute, func(b *models.Booking) { b.ID = otherID }))
	assert.Equal(t, paidID, find(d).Booking.BookingID)
	require.Equal(t, 200, d.do("customer:customer", "POST", "/checkin/"+deskCode, "").Code)
	assert.Equal(t, otherID, find(d).Booking.BookingID)
	require.Equal(t, 200, d.do("customer:customer", "POST", "/checkin/"+deskCode, "").Code)
	at := *d.store.bookings[paidID].CheckedInAt
	again := d.do("customer:customer", "POST", "/checkin/"+deskCode, "")
	assert.Contains(t, again.Body.String(), `"already_checked_in":true`)
	assert.True(t, at.Equal(*d.store.bookings[paidID].CheckedInAt))
}

func TestPortalStafMenolakPINSalah(t *testing.T) {
	d := newDesk(t)
	for pin, want := range map[string]struct {
		status int
		code   string
	}{"000001": {401, "STAFF_PIN_WRONG"}, "999999": {429, "STAFF_PIN_LOCKED"}, "": {400, "INVALID_JSON"}} {
		w := d.login(pin)
		assert.Equal(t, want.status, w.Code, pin)
		assert.Equal(t, want.code, code(t, w.Body.Bytes()))
		assert.NotContains(t, w.Body.String(), "token")
	}
	d.pin = ""
	assert.Equal(t, "STAFF_PORTAL_OFF", code(t, d.login("482913").Body.Bytes()))
}

func TestDaftarStafTanpaDataUangDanKontak(t *testing.T) {
	d := newDesk(t, in(0),
		in(0, func(b *models.Booking) { b.ID, b.SpaceID = otherID, thirdID }),
		in(48*time.Hour, func(b *models.Booking) { b.ID = thirdID }))
	w := d.staff(d.token(), "GET", deskCode+"/bookings")
	require.Equal(t, 200, w.Code, w.Body.String())
	assert.Equal(t, "private, no-store", w.Header().Get("Cache-Control"))
	var e struct {
		Data struct{ Bookings []map[string]any }
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &e))
	require.Len(t, e.Data.Bookings, 1, "hanya hari ini dan hanya space ini")
	row := e.Data.Bookings[0]
	keys := []string{}
	for k := range row {
		keys = append(keys, k)
	}
	assert.ElementsMatch(t, []string{"id", "booking_code", "room_name", "customer_display_name", "start_at", "end_at", "status", "checked_in_at"}, keys)
	assert.Equal(t, "Studio B", row["room_name"])
	assert.Equal(t, "Sari R.", row["customer_display_name"])
	assert.Equal(t, "INV-ID-202612-0009", row["booking_code"])
	for _, secret := range []string{"price", "amount", "commission", "fee", "currency", "phone", "email", "renter", "owner", "Rahasia", "+628111"} {
		assert.NotContains(t, strings.ToLower(w.Body.String()), strings.ToLower(secret))
	}
}

func TestStafCheckinDanBatasSpace(t *testing.T) {
	d := newDesk(t, in(0), in(0, func(b *models.Booking) { b.ID, b.SpaceID = otherID, thirdID }), in(48*time.Hour, func(b *models.Booking) { b.ID = thirdID }))
	token := d.token()
	w := d.staff(token, "POST", deskCode+"/bookings/"+paidID)
	require.Equal(t, 200, w.Code, w.Body.String())
	assert.Equal(t, models.StatusCheckedIn, d.store.bookings[paidID].Status)
	at := *d.store.bookings[paidID].CheckedInAt
	assert.Equal(t, 200, d.staff(token, "POST", deskCode+"/bookings/"+paidID).Code)
	assert.True(t, at.Equal(*d.store.bookings[paidID].CheckedInAt), "klik kedua tidak menimpa jam kedatangan")

	assert.Equal(t, 404, d.staff(token, "POST", deskCode+"/bookings/"+otherID).Code, "booking di space lain")
	assert.Equal(t, 404, d.staff(token, "POST", deskCode+"/bookings/"+thirdID).Code, "booking lusa")
	assert.Equal(t, 401, d.staff(token, "GET", deskOther+"/bookings").Code, "token hanya untuk satu space")
	assert.Equal(t, models.StatusConfirmed, d.store.bookings[otherID].Status)
}

func TestSesiStafTerpisahDariLogin(t *testing.T) {
	d := newDesk(t, in(0))
	token := d.token()
	for _, path := range []string{"/owner/finance", "/bookings/me", "/checkin/" + deskCode} {
		req := httptest.NewRequest("GET", "/api/v1"+path, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		d.r.ServeHTTP(w, req)
		assert.Equal(t, 401, w.Code, path)
	}
	login, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": "owner", "role": "spaceowner", "typ": "access", "space_id": spaceID, "pin_version": 1,
		"exp": time.Now().Add(time.Hour).Unix()}).SignedString([]byte(secret))
	require.NoError(t, err)
	expired, _, err := middleware.StaffToken(secret, spaceID, 1, time.Now().Add(-9*time.Hour))
	require.NoError(t, err)
	for name, bad := range map[string]string{"login": login, "kedaluwarsa": expired, "kosong": "", "rusak": token + "x"} {
		w := d.staff(bad, "GET", deskCode+"/bookings")
		assert.Equal(t, 401, w.Code, name)
		assert.Equal(t, "STAFF_SESSION", code(t, w.Body.Bytes()), name)
	}
}

func TestResetPINMemutusSesiStaf(t *testing.T) {
	d := newDesk(t, in(0))
	old := d.token()
	require.Equal(t, 200, d.staff(old, "GET", deskCode+"/bookings").Code)
	d.pin, d.version = "730164", 2
	assert.Equal(t, 401, d.login("482913").Code)
	assert.Equal(t, 401, d.staff(old, "GET", deskCode+"/bookings").Code)
	assert.Equal(t, 401, d.staff(old, "POST", deskCode+"/bookings/"+paidID).Code)
	assert.Equal(t, models.StatusConfirmed, d.store.bookings[paidID].Status)
	assert.Equal(t, 200, d.staff(d.token(), "GET", deskCode+"/bookings").Code)
}

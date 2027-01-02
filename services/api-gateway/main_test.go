package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
)

func TestRuteRawanDibatasi(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	r := chi.NewRouter()
	mount(r, ok, "/auth", "/users", "/tickets", "/kyc", "/provider", "/admin")
	limited(r, ok, ok, ok, ok)
	for _, tc := range []struct {
		method, path string
		limit        int
	}{
		{http.MethodPost, "/auth/login", loginPerMinute},
		{http.MethodPost, "/auth/otp/send", otpPerMinute},
		{http.MethodPost, "/auth/otp/verify", 0}, // satu jatah dengan otp/send, yang sudah habis
		{http.MethodPost, "/auth/register", 0},
		{http.MethodPost, "/auth/refresh", authPerMinute},
		{http.MethodPatch, "/users/me/password", authPerMinute},
		{http.MethodPost, "/tickets", ticketsPerMinute},
		{http.MethodPost, "/users/me/avatar", photosPerMinute},
		{http.MethodPost, "/kyc/files", 0},
		{http.MethodPost, "/bookings/b1/review/photos", photosPerMinute},
		{http.MethodPost, "/admin/banners/image", imagesPerMinute},
		{http.MethodPost, "/admin/faqs/image", 0},
		{http.MethodPost, "/provider/media", mediaPerMinute},
		{http.MethodPost, "/vouchers/validate", vouchersPerMinute},
		{http.MethodPost, "/bookings/calculate", pricesPerMinute},
		{http.MethodPost, "/staff/checkin/abc/verify", pinsPerMinute},
	} {
		t.Run(tc.path, func(t *testing.T) {
			status := 0
			for range tc.limit + 1 {
				w := httptest.NewRecorder()
				r.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
				if status != 0 && status != http.StatusOK {
					t.Fatalf("ditolak sebelum mencapai batas %d", tc.limit)
				}
				status = w.Code
			}
			if status != http.StatusTooManyRequests {
				t.Fatalf("request ke-%d dijawab %d, seharusnya 429", tc.limit+1, status)
			}
		})
	}
}

// Tamu boleh membuat tiket, tapi tidak membaca tiket. Token yang rusak tidak dianggap tamu.
func TestTiketTanpaLogin(t *testing.T) {
	h := checkJWT("rahasia", newSessions("http://127.0.0.1:1"), cookies{})(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
	for _, tc := range []struct {
		method, path, auth string
		want               int
	}{
		{http.MethodPost, "/api/v1/tickets", "", http.StatusOK},
		{http.MethodPost, "/api/v1/tickets", "Bearer rusak", http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/tickets/me", "", http.StatusUnauthorized},
		{http.MethodPost, "/api/v1/tickets/x/messages", "", http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/admin/tickets", "", http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/admin/banners", "", http.StatusNotFound},
		{http.MethodDelete, "/api/v1/admin/banners/x", "", http.StatusNotFound},
		{http.MethodGet, "/api/v1/banners/active", "", http.StatusOK},
		{http.MethodGet, "/api/v1/admin/faqs", "", http.StatusNotFound},
		{http.MethodGet, "/api/v1/admin/categories", "", http.StatusNotFound},
		{http.MethodPost, "/api/v1/admin/faqs/image", "", http.StatusNotFound},
		{http.MethodGet, "/api/v1/admin/vouchers", "", http.StatusNotFound},
		{http.MethodGet, "/api/v1/admin/reports/finance", "", http.StatusNotFound},
		{http.MethodPut, "/api/v1/admin/commission-tiers", "", http.StatusNotFound},
		{http.MethodGet, "/api/v1/owner/vouchers", "", http.StatusUnauthorized},
		{http.MethodPost, "/api/v1/owner/checkin/verify", "", http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/owner/spaces/x/checkin-settings", "", http.StatusUnauthorized},
		{http.MethodPost, "/api/v1/checkin/x", "", http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/staff/checkin/x/bookings", "Bearer token-staf", http.StatusOK},
		{http.MethodPost, "/api/v1/owner/reviews/x/reply", "", http.StatusUnauthorized},
		{http.MethodPatch, "/api/v1/owner/profile", "", http.StatusUnauthorized},
		{http.MethodPost, "/api/v1/spaces/x/reviews", "", http.StatusUnauthorized},
		{http.MethodPost, "/api/v1/bookings/x/review/photos", "", http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/spaces/x/reviews", "", http.StatusOK},
		{http.MethodGet, "/api/v1/faqs", "", http.StatusOK},
		{http.MethodGet, "/api/v1/careers", "", http.StatusOK},
		{http.MethodGet, "/api/v1/admin/careers", "", http.StatusNotFound},
		{http.MethodPatch, "/api/v1/admin/careers/x", "", http.StatusNotFound},
		{http.MethodGet, "/api/v1/admin/logs", "", http.StatusNotFound},
		{http.MethodDelete, "/api/v1/admin/logs", "", http.StatusNotFound},
		{http.MethodGet, "/api/v1/admin/metrics", "", http.StatusNotFound},
		{http.MethodGet, "/api/v1/admin/metrics/prometheus", "", http.StatusNotFound},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		if tc.auth != "" {
			req.Header.Set("Authorization", tc.auth)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Errorf("%s %s (%q): %d, seharusnya %d", tc.method, tc.path, tc.auth, w.Code, tc.want)
		}
	}
}

// Area admin ada di tiga service, jadi co_admin yang tertahan harus sudah ditolak di gateway.
func TestCoAdminTertahanDiGateway(t *testing.T) {
	const secret = "rahasia"
	gate := "PASSWORD_CHANGE_REQUIRED"
	auth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if gate != "" {
			w.Header().Set("X-Admin-Gate", gate)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer auth.Close()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"exp": time.Now().Add(time.Hour).Unix()}).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	h := checkJWT(secret, newSessions(auth.URL), cookies{})(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
	status := func(path string) int {
		req := httptest.NewRequest(http.MethodGet, "/api/v1"+path, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w.Code
	}
	for path, want := range map[string]int{"/admin/spaces": 403, "/admin/notifications": 403, "/admin/users": 403, "/users/me/password": 200, "/kyc/me": 200} {
		if got := status(path); got != want {
			t.Errorf("%s: %d, seharusnya %d", path, got, want)
		}
	}
	gate = ""
	if got := status("/admin/spaces"); got != http.StatusOK {
		t.Errorf("setelah password diganti: %d, seharusnya langsung 200", got)
	}
}

func TestRouteRoomButuhLogin(t *testing.T) {
	for route, want := range map[string]bool{
		"POST /spaces": true, "PATCH /spaces/s1": true, "POST /spaces/s1/rooms": true, "PATCH /rooms/r1": true, "DELETE /rooms/r1": true,
		"GET /provider/spaces/s1/rooms": true, "GET /spaces/s1/rooms": false, "GET /spaces": false, "POST /spaces/studio/views": false,
		"POST /bookings/calculate": false, "GET /bookings/calculate": true, "POST /vouchers/validate": true, "GET /bookings/b1/receipt": true,
		"GET /rooms/r1/calendar.ics": false, "POST /rooms/r1/calendar-token": true, "POST /rooms/r1/calendar.ics": true, "GET /bookings/b1/calendar.ics": true,
		"GET /rooms/r1/x/calendar.ics": true, "POST /bookings/b1/cancel": true,
		"POST /profile/delete-account": true, "GET /owner/payouts": true, "GET /admin/analytics": true,
		"GET /communities": false, "GET /communities/lensa": false, "GET /communities/lensa/membership": true,
		"POST /communities": true, "POST /communities/lensa/join": true, "PUT /communities/c1": true,
		"GET /my-communities": true, "GET /inbox/threads/t1/messages": true,
	} {
		method, path, _ := strings.Cut(route, " ")
		if got := isPrivate(httptest.NewRequest(method, "/api/v1"+path, nil)); got != want {
			t.Errorf("%s: butuh login %v, seharusnya %v", route, got, want)
		}
	}
}

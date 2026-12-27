package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"

	"lockinspace/api-gateway/internal/metrics"
)

func TestAdminMetrics(t *testing.T) {
	const secret = "rahasia-khusus-unit-test"
	scrapeToken := strings.Repeat("s", minTokenLength)
	auth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	defer auth.Close()
	m := metrics.NewMonitor(internalToken(secret))
	m.Observe("GET", "/api/v1/spaces", 200, 20*time.Millisecond)
	m.Sample(1, 1)

	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		r.Use(scrape(m, scrapeToken), checkJWT(secret, newSessions(auth.URL), cookies{}))
		mount(r, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) }), "/admin")
		r.Handle("/admin/metrics", metricsHandler(m, secret))
		r.Handle("/admin/metrics/prometheus", metricsHandler(m, secret))
	})
	token := func(role, typ string) string {
		s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": "u1", "role": role, "typ": typ, "exp": time.Now().Add(time.Hour).Unix()}).SignedString([]byte(secret))
		if err != nil {
			t.Fatal(err)
		}
		return "Bearer " + s
	}
	do := func(method, path, auth string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	admin := token("superadmin", "access")
	for _, tc := range []struct {
		name, method, path, auth string
		want                     int
	}{
		{"tamu", "GET", metricsPath, "", 404},
		{"customer", "GET", metricsPath, token("customer", "access"), 404},
		{"spaceowner", "GET", metricsPath, token("spaceowner", "access"), 404},
		{"refresh token admin", "GET", metricsPath, token("superadmin", "refresh"), 404},
		{"customer menulis", "DELETE", metricsPath, token("customer", "access"), 404},
		{"superadmin", "GET", metricsPath, admin, 200},
		{"co_admin", "GET", metricsPath, token("co_admin", "access"), 200},
		{"admin menulis", "DELETE", metricsPath, admin, 405},
		{"prometheus tamu", "GET", prometheusPath, "", 404},
		{"prometheus customer", "GET", prometheusPath, token("customer", "access"), 404},
		{"prometheus admin", "GET", prometheusPath, admin, 200},
		{"prometheus METRICS_TOKEN", "GET", prometheusPath, "Bearer " + scrapeToken, 200},
		{"prometheus token salah", "GET", prometheusPath, "Bearer " + scrapeToken + "x", 401},
		{"METRICS_TOKEN hanya untuk prometheus", "GET", metricsPath, "Bearer " + scrapeToken, 401},
	} {
		if w := do(tc.method, tc.path, tc.auth); w.Code != tc.want {
			t.Errorf("%s: %d, seharusnya %d", tc.name, w.Code, tc.want)
		}
	}

	var body struct {
		Success bool
		Data    map[string]json.RawMessage
	}
	if err := json.Unmarshal(do("GET", metricsPath, admin).Body.Bytes(), &body); err != nil || !body.Success {
		t.Fatal(err)
	}
	for _, key := range []string{"uptime_seconds", "http_summary", "runtime", "db_health", "services", "top_endpoints", "slowest_endpoints", "failing_endpoints", "timeseries"} {
		if v := string(body.Data[key]); v == "" || v == "null" {
			t.Errorf("%s: %q", key, v)
		}
	}
	if !strings.Contains(string(body.Data["http_summary"]), `"p95_ms":20`) || !strings.Contains(string(body.Data["top_endpoints"]), `"/api/v1/spaces"`) {
		t.Errorf("isi: %s %s", body.Data["http_summary"], body.Data["top_endpoints"])
	}
}

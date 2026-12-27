package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"

	"lockinspace/api-gateway/internal/metrics"
)

const (
	metricsPath    = "/api/v1/admin/metrics"
	prometheusPath = metricsPath + "/prometheus"
	minTokenLength = 32
)

// internalToken sama dengan middleware.InternalToken di auth-service, space-service, dan booking-service.
func internalToken(secret string) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte("lockinspace-internal"))
	return hex.EncodeToString(m.Sum(nil))
}

// metricsHandler dijawab gateway sendiri, jadi role-nya diperiksa di sini. Token sudah divalidasi checkJWT,
// termasuk apakah sesinya masih berlaku. Selain superadmin dan co_admin mendapat 404.
func metricsHandler(m *metrics.Monitor, secret string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var c struct {
			Role string `json:"role"`
			Type string `json:"typ"`
			jwt.RegisteredClaims
		}
		_, err := jwt.ParseWithClaims(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), &c, func(*jwt.Token) (any, error) { return []byte(secret), nil },
			jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
		if err != nil || c.Type != "access" || c.Role != "superadmin" && c.Role != "co_admin" {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "Endpoint tidak ditemukan")
			return
		}
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Metrik hanya bisa dibaca")
			return
		}
		if r.URL.Path == prometheusPath {
			writePrometheus(w, r, m)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, map[string]any{"success": true, "message": "OK", "data": m.Overview(r.Context()), "error": nil})
	})
}

func writePrometheus(w http.ResponseWriter, r *http.Request, m *metrics.Monitor) {
	w.Header().Set("Content-Type", metrics.ContentType)
	w.Header().Set("Cache-Control", "no-store")
	m.WritePrometheus(r.Context(), w)
}

// scrape melayani server Prometheus, yang memakai METRICS_TOKEN karena token admin cepat kedaluwarsa.
// Tanpa METRICS_TOKEN, endpoint-nya hanya bisa dibuka admin.
func scrape(m *metrics.Monitor, token string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if token != "" && r.Method == http.MethodGet && r.URL.Path == prometheusPath &&
				hmac.Equal([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) {
				writePrometheus(w, r, m)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

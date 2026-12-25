// Command api-gateway adalah single entry point: CORS, rate limit, validasi awal JWT, reverse proxy.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	"github.com/golang-jwt/jwt/v5"
)

const (
	maxBodyBytes   = 1 << 20
	maxUploadBytes = 101 << 20 // Video 100 MB ditambah pembungkus multipart; batas pasti ada di space-service.
	maxAvatarBytes = 6 << 20   // Foto profil 5 MB ditambah pembungkus multipart; batas pasti ada di auth-service.
	uploadPath     = "/api/v1/provider/media"
	avatarPath     = "/api/v1/users/me/avatar"
	maxKYCBytes    = 11 << 20  // Foto KYC 10 MB ditambah pembungkus multipart; batas pasti ada di auth-service.
	kycPath        = "/api/v1/kyc/files"
	logoutPath     = "/api/v1/auth/logout"

	// Batas per IP.
	authPerMinute    = 20
	ticketsPerMinute = 10
)

func main() {
	secret := mustEnv("JWT_SECRET")
	authURL := mustEnv("AUTH_SERVICE_URL")
	auth := newProxy(authURL)
	space := newProxy(mustEnv("SPACE_SERVICE_URL"))
	booking := newProxy(mustEnv("BOOKING_SERVICE_URL"))

	limit, err := strconv.Atoi(mustEnv("RATE_LIMIT_PER_MINUTE"))
	if err != nil || limit < 1 {
		fatal("RATE_LIMIT_PER_MINUTE harus bilangan bulat positif")
	}

	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.Logger, middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: strings.Split(mustEnv("CORS_ALLOWED_ORIGINS"), ","),
		AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		AllowedHeaders: []string{"Authorization", "Content-Type"},
		MaxAge:         300,
	}))
	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "api-gateway"})
	})

	// Hanya prefix di bawah ini yang diteruskan. Rute /internal/* milik service tidak pernah terekspos.
	r.Route("/api/v1", func(r chi.Router) {
		r.Use(limiter(limit), limitBody, checkJWT(secret, newSessions(authURL)))

		// /admin/users, /admin/invitations, /admin/tickets, /admin/kyc, dan /admin/notifications lebih spesifik dari /admin/*, jadi diutamakan router.
		mount(r, auth, "/auth", "/users", "/admin/users", "/admin/invitations",
			"/notifications", "/conversations", "/tickets", "/admin/tickets",
			"/kyc", "/admin/kyc", "/banks", "/bank-accounts")
		// Lebih spesifik dari /spaces/*, jadi diutamakan router. Jadwal booking ada di booking-service.
		r.Handle("/spaces/{id}/availability", booking)
		mount(r, space, "/categories", "/cities", "/spaces", "/landing", "/highlights", "/media", "/provider", "/blog", "/pages", "/admin")
		mount(r, booking, "/bookings", "/cancellations", "/owner", "/admin/notifications")
		limited(r, auth)
	})
	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Endpoint tidak ditemukan")
	})

	serve(r)
}

// limited membatasi rute yang rawan disalahgunakan. Harus dipasang setelah mount, karena Handle untuk path yang sama
// menimpa handler per method yang sudah ada.
func limited(r chi.Router, auth http.Handler) {
	// Login, register, dan ganti password dibatasi untuk menahan brute force.
	r.With(limiter(authPerMinute)).Post("/auth/*", auth.ServeHTTP)
	r.With(limiter(authPerMinute)).Patch("/users/me/password", auth.ServeHTTP)
	// Tiket bisa dikirim tanpa login, jadi dibatasi supaya tidak dipakai mengirim spam.
	r.With(limiter(ticketsPerMinute)).Post("/tickets", auth.ServeHTTP)
}

func mount(r chi.Router, h http.Handler, prefixes ...string) {
	for _, p := range prefixes {
		r.Handle(p, h)
		r.Handle(p+"/*", h)
	}
}

func newProxy(target string) *httputil.ReverseProxy {
	u, err := url.Parse(target)
	if err != nil || u.Host == "" {
		fatal("URL service tidak valid: " + target)
	}
	return &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(u)
			pr.SetXForwarded()
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				writeError(w, http.StatusRequestEntityTooLarge, "BODY_TOO_LARGE", "Ukuran request melebihi batas")
				return
			}
			slog.Error("upstream error", "target", target, "path", r.URL.Path, "err", err)
			writeError(w, http.StatusBadGateway, "UPSTREAM_UNAVAILABLE", "Layanan sedang tidak tersedia, coba lagi sebentar lagi")
		},
	}
}

func limiter(perMinute int) func(http.Handler) http.Handler {
	return httprate.Limit(perMinute, time.Minute,
		httprate.WithKeyFuncs(httprate.KeyByIP),
		httprate.WithLimitHandler(func(w http.ResponseWriter, _ *http.Request) {
			writeError(w, http.StatusTooManyRequests, "RATE_LIMITED", "Terlalu banyak request, tunggu sekitar satu menit")
		}))
}

func limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		limit := int64(maxBodyBytes)
		switch r.URL.Path {
		case uploadPath:
			limit = maxUploadBytes
		case avatarPath:
			limit = maxAvatarBytes
		case kycPath:
			limit = maxKYCBytes
		}
		r.Body = http.MaxBytesReader(w, r.Body, limit)
		next.ServeHTTP(w, r)
	})
}

// checkJWT menolak token yang rusak/kedaluwarsa dan mewajibkan token di area privat.
// Otorisasi per role tetap menjadi tugas masing-masing service.
func checkJWT(secret string, live *sessions) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" {
				if isPrivate(r) && !isNewTicket(r) {
					writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Silakan login terlebih dahulu")
					return
				}
				next.ServeHTTP(w, r)
				return
			}
			raw, ok := strings.CutPrefix(header, "Bearer ")
			_, err := jwt.Parse(raw, func(*jwt.Token) (any, error) { return []byte(secret), nil },
				jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
			if !ok || err != nil {
				writeError(w, http.StatusUnauthorized, "INVALID_TOKEN", "Sesi tidak valid atau sudah berakhir, silakan login lagi")
				return
			}
			if isPrivate(r) || isNewTicket(r) {
				active, gate, err := live.check(r.Context(), raw)
				if err != nil {
					slog.Error("cek sesi gagal", "err", err)
					writeError(w, http.StatusBadGateway, "UPSTREAM_UNAVAILABLE", "Layanan sedang tidak tersedia, coba lagi sebentar lagi")
					return
				}
				if !active {
					writeError(w, http.StatusUnauthorized, "INVALID_TOKEN", "Sesi tidak berlaku lagi, silakan login lagi")
					return
				}
				// Area admin tersebar di tiga service, jadi co_admin yang tertahan ditolak di sini untuk semuanya.
				if gate != "" && strings.HasPrefix(r.URL.Path, "/api/v1/admin") {
					writeError(w, http.StatusForbidden, gate, gateMessage(gate))
					return
				}
			}
			next.ServeHTTP(w, r)
			if r.URL.Path == logoutPath {
				live.forget(raw)
			}
		})
	}
}

func gateMessage(gate string) string {
	if gate == "PASSWORD_CHANGE_REQUIRED" {
		return "Ganti password dulu sebelum memakai halaman admin"
	}
	return "Lengkapi verifikasi KTP dulu sebelum memakai halaman admin"
}

// isNewTicket: membuat tiket boleh tanpa login, tapi token yang dikirim tetap harus berlaku.
func isNewTicket(r *http.Request) bool {
	return r.Method == http.MethodPost && r.URL.Path == "/api/v1/tickets"
}

func isPrivate(r *http.Request) bool {
	p := strings.TrimPrefix(r.URL.Path, "/api/v1")
	for _, prefix := range []string{"/bookings", "/cancellations", "/users", "/provider", "/owner", "/admin",
		"/notifications", "/conversations", "/tickets", "/kyc", "/bank-accounts", "/auth/otp"} {
		if strings.HasPrefix(p, prefix) {
			return true
		}
	}
	// Membuat space butuh login; membaca space dan mencatat kunjungan tidak.
	return r.Method == http.MethodPost && strings.TrimSuffix(p, "/") == "/spaces"
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]any{
		"success": false, "message": msg, "data": nil, "error": map[string]any{"code": code},
	})
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		fatal("environment variable wajib diisi: " + key)
	}
	return v
}

func fatal(msg string) {
	slog.Error(msg)
	os.Exit(1)
}

func serve(h http.Handler) {
	srv := &http.Server{Addr: os.Getenv("HOST") + ":" + mustEnv("PORT"), Handler: h, ReadHeaderTimeout: 5 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		_ = srv.Shutdown(sctx)
	}()
	slog.Info("api-gateway listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		fatal(err.Error())
	}
}

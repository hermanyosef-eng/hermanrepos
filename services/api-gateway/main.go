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
	"regexp"
	"os"
	"os/signal"
	"strconv"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	httprateredis "github.com/go-chi/httprate-redis"
	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"

	"lockinspace/api-gateway/internal/logger"
	"lockinspace/api-gateway/internal/metrics"
)

const (
	maxBodyBytes   = 1 << 20
	maxUploadBytes = 101 << 20 // Video 100 MB ditambah pembungkus multipart; batas pasti ada di space-service.
	maxAvatarBytes = 6 << 20   // Foto profil 5 MB ditambah pembungkus multipart; batas pasti ada di auth-service.
	uploadPath     = "/api/v1/provider/media"
	maxEvidence    = 80 << 20 // bukti komplain: 5 foto dan 1 video
	avatarPath     = "/api/v1/users/me/avatar"
	maxKYCBytes    = 6 << 20   // Foto KYC 5 MB ditambah pembungkus multipart; batas pasti ada di auth-service.
	kycPath        = "/api/v1/kyc/files"
	maxAdminImage  = 11 << 20 // Banner dan gambar panduan FAQ: gambar 10 MB ditambah pembungkus multipart; batas pasti ada di space-service.
	bannersPath    = "/api/v1/admin/banners"
	faqsPath       = "/api/v1/admin/faqs"
	reviewPhotos   = "/review/photos" // akhiran /api/v1/bookings/{id}/review/photos; batasnya sama dengan maxAdminImage
	staffPath      = "/api/v1/staff/"
	logoutPath     = "/api/v1/auth/logout"
	deletePath     = "/api/v1/profile/delete-account"

	// Batas per IP.
	loginPerMinute    = 10 // login dan register
	otpPerMinute      = 10
	authPerMinute     = 20 // endpoint auth lainnya
	ticketsPerMinute  = 10
	photosPerMinute   = 30 // foto profil dan foto KYC
	imagesPerMinute   = 30 // banner dan gambar panduan FAQ
	mediaPerMinute    = 60 // satu listing bisa berisi puluhan foto
	vouchersPerMinute = 20
	pinsPerMinute     = 10 // PIN portal staf; space-service juga membatasi per space
	pricesPerMinute   = 60 // dipanggil setiap kali customer memilih jam
)

func main() {
	logger.Setup("api-gateway")
	secret := mustEnv("JWT_SECRET")
	production := mustEnv("APP_ENV") == "production"
	if len(secret) < 32 || production && strings.Contains(secret, "change_this") {
		fatal("JWT_SECRET harus nilai acak minimal 32 karakter, bukan contoh dari .env.example")
	}
	origins, err := parseOrigins(os.Getenv("ALLOWED_ORIGINS"), production)
	if err != nil {
		fatal(err.Error())
	}
	authURL := mustEnv("AUTH_SERVICE_URL")
	trustProxy := os.Getenv("TRUST_PROXY_HEADERS") == "true"
	auth := newProxy(authURL, trustProxy)
	spaceURL, bookingURL := mustEnv("SPACE_SERVICE_URL"), mustEnv("BOOKING_SERVICE_URL")
	space := newProxy(spaceURL, trustProxy)
	booking := newProxy(bookingURL, trustProxy)
	inboxURL := mustEnv("INBOX_SERVICE_URL")
	inbox := newProxy(inboxURL, trustProxy)
	monitor := metrics.NewMonitor(internalToken(secret), metrics.Target{Name: "auth-service", URL: authURL},
		metrics.Target{Name: "space-service", URL: spaceURL}, metrics.Target{Name: "booking-service", URL: bookingURL},
		metrics.Target{Name: "inbox-service", URL: inboxURL})
	metricsToken := os.Getenv("METRICS_TOKEN")
	if metricsToken != "" && len(metricsToken) < minTokenLength {
		fatal("METRICS_TOKEN harus kosong atau nilai acak minimal 32 karakter")
	}

	ssrToken := os.Getenv("SSR_TOKEN")
	if ssrToken != "" && len(ssrToken) < minTokenLength {
		fatal("SSR_TOKEN harus kosong atau nilai acak minimal 32 karakter")
	}

	if raw := os.Getenv("REDIS_URL"); raw != "" {
		opts, err := redis.ParseURL(raw)
		if err != nil {
			fatal("REDIS_URL tidak valid")
		}
		limitStore = redis.NewClient(opts)
	}

	limit, err := strconv.Atoi(mustEnv("RATE_LIMIT_PER_MINUTE"))
	if err != nil || limit < 1 {
		fatal("RATE_LIMIT_PER_MINUTE harus bilangan bulat positif")
	}

	r := chi.NewRouter()
	r.Use(monitor.Middleware, securityHeaders(production))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   origins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		AllowedHeaders:   []string{"Authorization", "Content-Type", "Idempotency-Key", "X-PIN-Token"},
		AllowCredentials: true, // Sesi browser ada di cookie HttpOnly.
		ExposedHeaders:   []string{"X-Total-Count"}, // jumlah semua hasil GET /spaces
		MaxAge:           300,
	}))
	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "api-gateway"})
	})

	// Hanya prefix di bawah ini yang diteruskan. Rute /internal/* milik service tidak pernah terekspos.
	r.Route("/api/v1", func(r chi.Router) {
		r.Use(visitorAddr(trustProxy), exceptSSR(ssrToken, limiter(limit)), scrape(monitor, metricsToken), limitBody, checkOrigin(origins),
			checkJWT(secret, newSessions(authURL), cookies{os.Getenv("COOKIE_DOMAIN"), production}))

		// /admin/users, /admin/invitations, /admin/tickets, /admin/kyc, /admin/logs, dan /admin/notifications lebih spesifik dari /admin/*, jadi diutamakan router.
		mount(r, auth, "/auth", "/users", "/profile", "/owner/profile", "/admin/users", "/admin/invitations",
			"/kyc", "/admin/kyc", "/admin/verifications", "/admin/logs", "/talents", "/talent", "/talent-certificates", "/jobs", "/admin/talents", "/communities", "/my-communities", "/admin/communities", "/banks", "/bank-accounts", "/pin", "/config", "/history/account", "/wallet", "/admin/withdrawals")
		mount(r, inbox, "/notifications", "/conversations", "/tickets", "/admin/tickets", "/inbox")
		// Lebih spesifik dari /spaces/*, jadi diutamakan router. Jadwal booking ada di booking-service.
		r.Handle("/spaces/{id}/availability", booking)
		r.Get("/rooms/{id}/calendar.ics", booking.ServeHTTP)
		// Ulasan disimpan space-service bersama rating space, jadi rutenya dipisahkan dari /owner/*, begitu juga kode dan PIN check-in. Upload fotonya dipasang di limited.
		mount(r, space, "/owner/reviews", "/owner/spaces")
		mount(r, space, "/geo", "/categories", "/cities", "/spaces", "/rooms", "/landing", "/highlights", "/media", "/provider", "/blog", "/pages", "/banners", "/faqs", "/careers", "/admin")
		mount(r, booking, "/bookings", "/checkin", "/staff", "/cancellations", "/complaints", "/admin/complaints", "/owner", "/vouchers", "/promos", "/packages", "/admin/notifications", "/admin/vouchers", "/admin/reports", "/admin/tax", "/events", "/admissions", "/admin/events", "/experiences", "/experience-slots", "/my-experiences", "/host", "/admin/experiences", "/admin/commission-tiers", "/admin/payouts", "/admin/analytics", "/admin/archive", "/history/booking")
		mount(r, space, "/history/space")
		r.Handle("/admin/metrics", metricsHandler(monitor, secret))
		r.Handle("/admin/metrics/prometheus", metricsHandler(monitor, secret))
		// Dipanggil payment gateway sungguhan. Keasliannya diperiksa booking-service; saat PAYMENT_PROVIDER=dummy rutenya tidak ada.
		r.Post("/payments/webhook", booking.ServeHTTP)
		limited(r, auth, space, booking, inbox)
	})
	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Endpoint tidak ditemukan")
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var background sync.WaitGroup
	background.Go(func() { monitor.Run(ctx) })
	startAlerts(ctx, logger.Dir())
	serve(ctx, logger.Edge(r, func(r *http.Request) string {
		if ip := visitorIP(r); trustProxy && ip != "" {
			return ip
		}
		return logger.RemoteIP(r)
	}))
	background.Wait()
}

// limited membatasi rute yang rawan disalahgunakan. Harus dipasang setelah mount, karena Handle untuk path yang sama
// menimpa handler per method yang sudah ada.
func limited(r chi.Router, auth, space, booking, inbox http.Handler) {
	// Login, register, OTP, dan ganti password dibatasi untuk menahan brute force. auth-service juga membatasi per akun.
	login := r.With(limiter(loginPerMinute))
	login.Post("/auth/login", auth.ServeHTTP)
	login.Post("/auth/admin/login", auth.ServeHTTP)
	login.Post("/auth/register", auth.ServeHTTP)
	passwords := r.With(limiter(loginPerMinute))
	passwords.Post("/auth/code/*", auth.ServeHTTP)
	// PIN punya jatah sendiri supaya tidak menghabiskan jatah reset password.
	pins := r.With(limiter(loginPerMinute))
	pins.Post("/pin/*", auth.ServeHTTP)
	pins.Put("/pin", auth.ServeHTTP)
	r.With(limiter(loginPerMinute)).Post("/profile/delete-account", auth.ServeHTTP)
	r.With(limiter(otpPerMinute)).Post("/auth/otp/*", auth.ServeHTTP)
	r.With(limiter(authPerMinute)).Post("/auth/*", auth.ServeHTTP)
	r.With(limiter(authPerMinute)).Patch("/users/me/password", auth.ServeHTTP)
	// Tiket bisa dikirim tanpa login, jadi dibatasi supaya tidak dipakai mengirim spam.
	r.With(limiter(ticketsPerMinute)).Post("/tickets", inbox.ServeHTTP)
	photos := r.With(limiter(photosPerMinute))
	photos.Post("/users/me/avatar", auth.ServeHTTP)
	photos.Post("/kyc/files", auth.ServeHTTP)
	photos.Post("/talent/photo", auth.ServeHTTP)
	photos.Post("/talent/portfolio/photo", auth.ServeHTTP)
	photos.Post("/talent/certificates", auth.ServeHTTP)
	photos.Post("/communities/{id}/cover", auth.ServeHTTP)
	photos.Post("/communities/{id}/invite-member", auth.ServeHTTP)
	// Permintaan bergabung memberi tahu leader lewat notifikasi dan webhook, jadi dibatasi.
	r.With(limiter(authPerMinute)).Post("/communities/{id}/join", auth.ServeHTTP)
	r.With(limiter(mediaPerMinute)).Post("/inbox/threads/{id}/messages", inbox.ServeHTTP)
	photos.Post("/owner/events", booking.ServeHTTP)
	r.With(limiter(mediaPerMinute)).Post("/provider/media", space.ServeHTTP)
	// Keduanya menjawab apakah sebuah kode voucher berlaku, jadi dibatasi supaya kodenya tidak bisa ditebak satu per satu.
	r.With(limiter(vouchersPerMinute)).Post("/vouchers/validate", booking.ServeHTTP)
	r.With(limiter(pinsPerMinute)).Post("/staff/checkin/{code}/verify", booking.ServeHTTP)
	r.With(limiter(pricesPerMinute)).Post("/bookings/calculate", booking.ServeHTTP)
	r.With(limiter(photosPerMinute)).Post("/bookings/{id}/review/photos", space.ServeHTTP)
	r.With(limiter(photosPerMinute)).Post("/bookings/{id}/complaint", booking.ServeHTTP)
	images := r.With(limiter(imagesPerMinute))
	images.Post("/admin/banners/image", space.ServeHTTP)
	images.Post("/admin/faqs/image", space.ServeHTTP)
}

func mount(r chi.Router, h http.Handler, prefixes ...string) {
	for _, p := range prefixes {
		r.Handle(p, h)
		r.Handle(p+"/*", h)
	}
}

func newProxy(target string, trustProxy bool) *httputil.ReverseProxy {
	u, err := url.Parse(target)
	if err != nil || u.Host == "" {
		fatal("URL service tidak valid: " + target)
	}
	return &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(u)
			pr.SetXForwarded()
			forwardVisitor(pr, trustProxy)
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				writeError(w, http.StatusRequestEntityTooLarge, "BODY_TOO_LARGE", "Ukuran request melebihi batas")
				return
			}
			logger.Note(w, "upstream "+u.Host+": "+err.Error())
			writeError(w, http.StatusBadGateway, "UPSTREAM_UNAVAILABLE", "Layanan sedang tidak tersedia, coba lagi sebentar lagi")
		},
	}
}

// limitStore diisi kalau REDIS_URL ada, supaya hitungan bertahan setelah restart. Tanpa itu hitungannya di memori.
var (
	limitStore redis.UniversalClient
	limiters   int
)

func limiter(perMinute int) func(http.Handler) http.Handler {
	options := []httprate.Option{}
	if limitStore != nil {
		// Tiap limiter punya prefix sendiri, supaya jatahnya tidak tercampur. Redis mati: otomatis memakai memori.
		limiters++
		counter, err := httprateredis.NewRedisLimitCounter(&httprateredis.Config{Client: limitStore, PrefixKey: "rl:" + strconv.Itoa(limiters)})
		if err != nil {
			fatal("REDIS_URL tidak bisa dipakai untuk rate limit")
		}
		options = append(options, httprate.WithLimitCounter(counter))
	}
	return httprate.Limit(perMinute, time.Minute, append(options,
		httprate.WithKeyFuncs(httprate.KeyByIP),
		httprate.WithLimitHandler(func(w http.ResponseWriter, _ *http.Request) {
			writeError(w, http.StatusTooManyRequests, "RATE_LIMITED", "Terlalu banyak request, tunggu sekitar satu menit")
		}))...)
}

func limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		limit := int64(maxBodyBytes)
		switch r.URL.Path {
		case uploadPath:
			limit = maxUploadBytes
		case avatarPath:
			limit = maxAvatarBytes
		case "/api/v1/talent/photo", "/api/v1/talent/portfolio/photo", "/api/v1/talent/certificates":
			limit = maxAvatarBytes
		case kycPath:
			limit = maxKYCBytes
		case "/api/v1/owner/events", "/api/v1/admin/events":
			limit = maxEvidence
		case bannersPath + "/image", faqsPath + "/image":
			limit = maxAdminImage
		default:
			if strings.HasPrefix(r.URL.Path, "/api/v1/communities/") && strings.HasSuffix(r.URL.Path, "/cover") {
				limit = maxAvatarBytes
			}
			if strings.HasPrefix(r.URL.Path, "/api/v1/bookings/") && strings.HasSuffix(r.URL.Path, "/complaint") {
				limit = maxEvidence
			}
			if strings.HasPrefix(r.URL.Path, "/api/v1/bookings/") && strings.HasSuffix(r.URL.Path, reviewPhotos) {
				limit = maxAdminImage
			}
		}
		r.Body = http.MaxBytesReader(w, r.Body, limit)
		next.ServeHTTP(w, r)
	})
}

// isHidden: area admin yang menjawab 404 kepada tamu, supaya keberadaannya tidak terlihat.
func isHidden(path string) bool {
	return slices.ContainsFunc([]string{bannersPath, faqsPath, "/api/v1/admin/careers", "/api/v1/admin/categories", "/api/v1/admin/vouchers", "/api/v1/admin/reports", "/api/v1/admin/tax", "/api/v1/admin/events", "/api/v1/admin/commission-tiers",
		"/api/v1/admin/payouts", "/api/v1/admin/analytics", "/api/v1/admin/logs", metricsPath}, func(p string) bool { return path == p || strings.HasPrefix(path, p+"/") })
}

// checkJWT menolak token yang rusak/kedaluwarsa dan mewajibkan token di area privat. Token dibaca dari header Authorization,
// atau dari cookie login lalu diteruskan ke service sebagai header Authorization.
// Otorisasi per role tetap menjadi tugas masing-masing service.
func checkJWT(secret string, live *sessions, cookie cookies) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, staffPath) { // Token staf bukan token login; booking-service yang memeriksanya.
				r.Header.Del("Cookie")
				next.ServeHTTP(w, r)
				return
			}
			header, fromCookie := r.Header.Get("Authorization"), false
			if c, err := r.Cookie(tokenCookie); err == nil && header == "" && c.Value != "" {
				header, fromCookie = "Bearer "+c.Value, true
			}
			// Hanya cookie browser yang dikenali yang diteruskan, sebagai header. Header kiriman client dibuang.
			r.Header.Del(deviceHeader)
			if c, err := r.Cookie(deviceCookie); err == nil {
				r.Header.Set(deviceHeader, c.Value)
			}
			r.Header.Del("Cookie") // Service tidak memerlukannya.
			reject := func(code, msg string) {
				if fromCookie {
					cookie.clear(w)
				}
				writeError(w, http.StatusUnauthorized, code, msg)
			}
			if header == "" {
				if isHidden(r.URL.Path) {
					writeError(w, http.StatusNotFound, "NOT_FOUND", "Endpoint tidak ditemukan")
					return
				}
				if isPrivate(r) && !isNewTicket(r) {
					writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Silakan login terlebih dahulu")
					return
				}
				next.ServeHTTP(w, r)
				return
			}
			raw, ok := strings.CutPrefix(header, "Bearer ")
			token, err := jwt.Parse(raw, func(*jwt.Token) (any, error) { return []byte(secret), nil },
				jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
			if !ok || err != nil {
				// Cookie terkirim otomatis, jadi cookie basi tidak boleh menutup halaman publik.
				if fromCookie && !isPrivate(r) {
					cookie.clear(w)
					next.ServeHTTP(w, r)
					return
				}
				reject("INVALID_TOKEN", "Sesi tidak valid atau sudah berakhir, silakan login lagi")
				return
			}
			r.Header.Set("Authorization", header)
			if id, err := token.Claims.GetSubject(); err == nil {
				logger.SetUser(w, id)
			}
			if isPrivate(r) || isNewTicket(r) {
				// Hanya token admin yang punya sid.
				claims, _ := token.Claims.(jwt.MapClaims)
				active, gate, err := live.check(r.Context(), raw, claims["sid"] == nil)
				if err != nil {
					logger.Note(w, "cek sesi gagal: "+err.Error())
					writeError(w, http.StatusBadGateway, "UPSTREAM_UNAVAILABLE", "Layanan sedang tidak tersedia, coba lagi sebentar lagi")
					return
				}
				if !active {
					if msg := sessionMessages[gate]; msg != "" {
						reject(gate, msg)
						return
					}
					reject("INVALID_TOKEN", "Sesi tidak berlaku lagi, silakan login lagi")
					return
				}
				// Area admin tersebar di tiga service, jadi co_admin yang tertahan ditolak di sini untuk semuanya.
				if gate != "" && strings.HasPrefix(r.URL.Path, "/api/v1/admin") {
					writeError(w, http.StatusForbidden, gate, gateMessage(gate))
					return
				}
			}
			next.ServeHTTP(w, r)
			if r.URL.Path == logoutPath || r.URL.Path == deletePath {
				live.forget(raw)
			}
		})
	}
}

// sessionMessages: alasan penolakan dari auth-service yang diteruskan ke client.
var sessionMessages = map[string]string{
	"SESSION_REPLACED": "Akunmu baru saja login di perangkat lain, jadi sesi ini diakhiri",
	"SESSION_IDLE":     "Sesi diakhiri karena terlalu lama tidak ada aktivitas",
}

func gateMessage(gate string) string {
	if gate == "PASSWORD_CHANGE_REQUIRED" {
		return "Ganti password dulu sebelum memakai halaman admin"
	}
	return "Lengkapi verifikasi identitas dulu sebelum memakai halaman admin"
}

// isNewTicket: membuat tiket boleh tanpa login, tapi token yang dikirim tetap harus berlaku.
func isNewTicket(r *http.Request) bool {
	return r.Method == http.MethodPost && r.URL.Path == "/api/v1/tickets"
}

var calendarFeed = regexp.MustCompile(`^/rooms/[^/]+/calendar\.ics$`)

func isPrivate(r *http.Request) bool {
	p := strings.TrimPrefix(r.URL.Path, "/api/v1")
	if r.Method == http.MethodPost && p == "/bookings/calculate" { // Hanya menghitung harga.
		return false
	}
	if r.Method == http.MethodGet && calendarFeed.MatchString(p) { // Dibuka aplikasi kalender; booking-service memeriksa token di URL.
		return false
	}
	for _, prefix := range []string{"/bookings", "/checkin", "/cancellations", "/complaints", "/users", "/profile", "/provider", "/owner", "/vouchers", "/admin",
		"/notifications", "/conversations", "/tickets", "/kyc", "/bank-accounts", "/pin", "/history", "/auth/otp", "/wallet", "/talent/", "/talent-certificates/", "/jobs", "/host", "/my-experiences", "/experiences/bookings", "/inbox", "/my-communities"} {
		if strings.HasPrefix(p, prefix) {
			return true
		}
	}
	// Direktori komunitas dan halamannya terbuka; bergabung dan mengelolanya butuh login.
	if p == "/communities" || strings.HasPrefix(p, "/communities/") {
		return r.Method != http.MethodGet || strings.Count(strings.TrimSuffix(p, "/"), "/") > 2
	}
	// Menulis ulasan serta membuat dan mengubah space atau room butuh login; membaca space dan mencatat kunjungan tidak.
	p = strings.TrimSuffix(p, "/")
	return strings.HasPrefix(p, "/rooms/") || r.Method == http.MethodPatch && strings.HasPrefix(p, "/spaces/") ||
		r.Method == http.MethodPost && (p == "/spaces" || strings.HasPrefix(p, "/spaces/") && (strings.HasSuffix(p, "/rooms") || strings.HasSuffix(p, "/reviews")))
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	logger.Note(w, code+": "+msg)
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

func serve(ctx context.Context, h http.Handler) {
	srv := &http.Server{Addr: os.Getenv("HOST") + ":" + mustEnv("PORT"), Handler: h, ReadHeaderTimeout: 5 * time.Second}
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

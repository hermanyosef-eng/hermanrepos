// Command space-service mengelola space, kategori, media, serta CMS landing page.
// Jalankan "server seed" untuk memuat SEED_FILE lalu keluar.
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"lockinspace/space-service/internal/config"
	"lockinspace/space-service/internal/db"
	"lockinspace/space-service/internal/geoip"
	"lockinspace/space-service/internal/handlers"
	"lockinspace/space-service/internal/logger"
	"lockinspace/space-service/internal/middleware"
	"lockinspace/space-service/internal/models"
	"lockinspace/space-service/internal/repository"
	"lockinspace/space-service/internal/services"
	"lockinspace/space-service/internal/storage"
)

func main() {
	time.Local = time.UTC // Waktu disimpan dan dikirim dalam UTC; zona kota space hanya dipakai saat menghitung jadwal dan tampilan.
	if err := run(); err != nil {
		slog.Error("space-service berhenti", "err", err)
		os.Exit(1)
	}
}

func run() error {
	logger.Setup("space-service")
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	models.UseRegion(cfg.Region)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	geo, err := geoip.New(cfg.Geo)
	if err != nil {
		return err
	}
	defer geo.Close()
	if cfg.Production && cfg.Region.Mode == config.ModeGlobal && !cfg.Geo.TrustHeaders {
		slog.Warn("TRUST_PROXY_HEADERS belum aktif: halaman yang dirender server frontend memakai DEV_DEFAULT_COUNTRY untuk semua pengunjung")
	}

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	repo := repository.New(pool)

	seedOnly := len(os.Args) > 1 && os.Args[1] == "seed"
	if (seedOnly || cfg.SeedDemo) && !models.CountryEnabled("ID") {
		slog.Warn("space demo dilewati: isinya hanya ada untuk Indonesia", "negara", cfg.Region.Country)
	} else if seedOnly || cfg.SeedDemo {
		if err := services.Seed(ctx, repo, cfg.SeedFile, cfg.AuthServiceURL, middleware.InternalToken(cfg.JWTSecret)); err != nil {
			if seedOnly {
				return err
			}
			slog.Warn("space demo tidak dimuat; service tetap berjalan", "err", err) // Misalnya auth-service sedang mati.
		}
	}
	if err := repo.BackfillHours(ctx); err != nil {
		return err
	}
	if seedOnly {
		if cfg.Production {
			return errors.New("data simulasi tidak boleh dibuat di production")
		}
		if cfg.Region.Country != "ID" { // Akun simulasi hanya dibuat di deployment Indonesia.
			return nil
		}
		return services.SeedSimulation(ctx, repo, filepath.Join(filepath.Dir(cfg.SeedFile), services.SimulationFile), cfg.AuthServiceURL, middleware.InternalToken(cfg.JWTSecret))
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(middleware.Route, middleware.LimitBody("/api/v1/provider/media", handlers.BannerImagePath, handlers.FAQImagePath, handlers.ReviewPhotoPath), geoip.GeoIPMiddleware(geo))
	if cfg.RedisURL != "" {
		opts, err := redis.ParseURL(cfg.RedisURL)
		if err != nil {
			return errors.New("REDIS_URL tidak valid") // Isi err memuat password.
		}
		rdb := redis.NewClient(opts)
		defer rdb.Close()
		r.Use(middleware.CatalogCache(rdb))
	}
	internal := middleware.InternalToken(cfg.JWTSecret)
	media, err := storage.New(ctx, cfg.Media)
	if err != nil {
		return err
	}
	uploads := services.NewUploads(media, cfg.PublicAPIURL)
	cms := services.NewCMSProvider(cfg.CMSProvider, cfg.WordPressURL, cfg.WordPressUser, cfg.WordPressAppPassword)
	if cfg.CMSProvider == "wordpress" && !cms.Enabled() {
		slog.Warn("WORDPRESS_APP_USER atau WORDPRESS_APP_PASSWORD kosong: artikel dari /admin/blog tidak disalin ke WordPress")
	}
	owners := services.NewOwners(cfg.AuthServiceURL, internal)
	handlers.Routes(r, repo, uploads, owners, cfg.JWTSecret)
	handlers.CatalogRoutes(r, repo, services.NewAvailability(cfg.BookingServiceURL, internal), owners)
	handlers.CategoryRoutes(r, repo, cfg.JWTSecret)
	handlers.SpaceRoutes(r, repo, owners, cfg.JWTSecret)
	handlers.BlogRoutes(r, services.NewBlog(repo, cms), cfg.JWTSecret)
	handlers.PageRoutes(r, services.NewPages(repo, owners), cfg.JWTSecret)
	handlers.BannerRoutes(r, repo, uploads, cfg.JWTSecret)
	handlers.FAQRoutes(r, repo, uploads, cfg.JWTSecret)
	handlers.CareerRoutes(r, repo, cfg.JWTSecret)
	handlers.ReviewRoutes(r, repo, services.NewBookings(cfg.BookingServiceURL, internal), owners, uploads, cfg.JWTSecret)
	handlers.CheckinRoutes(r, repo, cfg.PublicAppURL, cfg.JWTSecret)
	handlers.History(r, pool, middleware.Auth(cfg.JWTSecret))
	handlers.MetricsRoutes(r, pool, cfg.JWTSecret)
	return serve(ctx, cfg.Port, r)
}

// Command space-service mengelola space, kategori, media, serta CMS landing page.
// Jalankan "server seed" untuk memuat SEED_FILE lalu keluar.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"lockinspace/space-service/internal/config"
	"lockinspace/space-service/internal/db"
	"lockinspace/space-service/internal/geoip"
	"lockinspace/space-service/internal/handlers"
	"lockinspace/space-service/internal/middleware"
	"lockinspace/space-service/internal/repository"
	"lockinspace/space-service/internal/services"
)

func main() {
	time.Local = time.UTC // Waktu disimpan dan dikirim dalam UTC; zona kota space hanya dipakai saat menghitung jadwal dan tampilan.
	if err := run(); err != nil {
		slog.Error("space-service berhenti", "err", err)
		os.Exit(1)
	}
}

func run() error {
	config.SetupLogger()
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	geo, err := geoip.New(cfg.Geo)
	if err != nil {
		return err
	}
	defer geo.Close()
	if cfg.Production && !cfg.Geo.TrustHeaders {
		slog.Warn("TRUST_PROXY_HEADERS belum aktif: halaman yang dirender server frontend memakai DEV_DEFAULT_COUNTRY untuk semua pengunjung")
	}

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	repo := repository.New(pool)

	seedOnly := len(os.Args) > 1 && os.Args[1] == "seed"
	if seedOnly || cfg.SeedDemo {
		if err := services.Seed(ctx, repo, cfg.SeedFile); err != nil {
			return err
		}
	}
	if err := repo.BackfillHours(ctx); err != nil {
		return err
	}
	if seedOnly {
		return nil
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), middleware.LimitBody("/api/v1/provider/media", handlers.BannerImagePath), geoip.GeoIPMiddleware(geo))
	internal := middleware.InternalToken(cfg.JWTSecret)
	uploads := services.NewUploads(cfg.UploadDir, cfg.PublicAPIURL)
	owners := services.NewOwners(cfg.AuthServiceURL, internal)
	handlers.Routes(r, repo, uploads, cfg.JWTSecret)
	handlers.CatalogRoutes(r, repo, services.NewAvailability(cfg.BookingServiceURL, internal), owners)
	handlers.SpaceRoutes(r, repo, owners, cfg.JWTSecret)
	handlers.BlogRoutes(r, services.NewBlog(repo, services.NewWordPress(cfg.WordPressURL, cfg.WordPressUser, cfg.WordPressAppPassword)), cfg.JWTSecret)
	handlers.PageRoutes(r, services.NewPages(repo, owners), cfg.JWTSecret)
	handlers.BannerRoutes(r, repo, uploads, cfg.JWTSecret)
	return serve(ctx, cfg.Port, r)
}

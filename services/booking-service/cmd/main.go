// Command booking-service menangani ketersediaan slot, penguncian jadwal, dan status pembayaran.
// Jalankan "server seed" untuk memuat voucher, booking, dan payout simulasi dari SEED_FILE lalu keluar.
package main

import (
	"time"
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"

	"lockinspace/booking-service/internal/config"
	"lockinspace/booking-service/internal/db"
	"lockinspace/booking-service/internal/events"
	"lockinspace/booking-service/internal/handlers"
	"lockinspace/booking-service/internal/logger"
	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/payment"
	"lockinspace/booking-service/internal/repository"
	"lockinspace/booking-service/internal/services"
	"lockinspace/booking-service/internal/storage"
)

func main() {
	time.Local = time.UTC // Waktu disimpan dan dikirim dalam UTC; zona kota space hanya dipakai saat menghitung jadwal dan tampilan.
	if err := run(); err != nil {
		slog.Error("booking-service berhenti", "err", err)
		os.Exit(1)
	}
}

func run() error {
	logger.Setup("booking-service")
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if len(os.Args) > 1 && os.Args[1] == "seed" {
		if cfg.Production {
			return errors.New("data simulasi tidak boleh dibuat di production")
		}
		if cfg.Region.Country != "ID" {
			slog.Warn("data simulasi dilewati: isinya hanya ada untuk Indonesia", "negara", cfg.Region.Country)
			return nil
		}
		return services.SeedSimulation(ctx, cfg, repository.NewBookings(pool, cfg.HoldDuration), cfg.SeedFile)
	}

	bus, err := events.New(cfg.RabbitURL)
	if err != nil {
		return err
	}
	defer bus.Close()

	repo := repository.NewBookings(pool, cfg.HoldDuration)
	repo.SetPayWindow(payment.Window(cfg.Payment.Provider, cfg.HoldDuration))
	bookings := services.NewBookings(cfg, repo, bus, payment.New(cfg))
	slog.Info("konfigurasi deployment", "negara", cfg.Region.Country, "mode", cfg.Region.Mode, "pembayaran", cfg.Payment.Provider)
	evidence, err := storage.New(ctx, cfg.Evidence)
	if err != nil {
		slog.Error("penyimpanan bukti komplain tidak bisa dibuka", "err", err)
		os.Exit(1)
	}
	bookings.UseEvidence(evidence)
	go bookings.Maintain(ctx)

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(middleware.Route, middleware.LimitBody(handlers.ComplaintUpload, handlers.EventUpload, handlers.AdminEventUpload))
	handlers.Routes(r, bookings, cfg)
	handlers.ExperienceRoutes(r, services.NewExperiences(bookings, repo), cfg.JWTSecret)
	handlers.History(r, pool, middleware.Auth(cfg.JWTSecret))
	handlers.MetricsRoutes(r, pool, cfg.JWTSecret)
	return serve(ctx, cfg.Port, r)
}

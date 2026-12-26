// Command booking-service menangani ketersediaan slot, penguncian jadwal, dan status pembayaran.
package main

import (
	"time"
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"

	"lockinspace/booking-service/internal/config"
	"lockinspace/booking-service/internal/db"
	"lockinspace/booking-service/internal/events"
	"lockinspace/booking-service/internal/handlers"
	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/payment"
	"lockinspace/booking-service/internal/repository"
	"lockinspace/booking-service/internal/services"
)

func main() {
	time.Local = time.UTC // Waktu disimpan dan dikirim dalam UTC; zona kota space hanya dipakai saat menghitung jadwal dan tampilan.
	if err := run(); err != nil {
		slog.Error("booking-service berhenti", "err", err)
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

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	bus, err := events.New(cfg.RabbitURL)
	if err != nil {
		return err
	}
	defer bus.Close()

	bookings := services.NewBookings(cfg, repository.NewBookings(pool, cfg.HoldDuration), bus, payment.New(cfg))
	slog.Info("konfigurasi deployment", "negara", cfg.Region.Country, "mode", cfg.Region.Mode, "pembayaran", cfg.Payment.Provider)
	go bookings.RetryRefunds(ctx)

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), middleware.LimitBody())
	handlers.Routes(r, bookings, cfg)
	return serve(ctx, cfg.Port, r)
}

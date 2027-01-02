// Command inbox-service menangani notifikasi di aplikasi, chat, dan tiket bantuan.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"lockinspace/inbox-service/internal/config"
	"lockinspace/inbox-service/internal/db"
	"lockinspace/inbox-service/internal/events"
	"lockinspace/inbox-service/internal/handlers"
	"lockinspace/inbox-service/internal/logger"
	"lockinspace/inbox-service/internal/middleware"
	"lockinspace/inbox-service/internal/repository"
	"lockinspace/inbox-service/internal/services"
)

func main() {
	time.Local = time.UTC // Waktu disimpan dan dikirim dalam UTC.
	if err := run(); err != nil {
		slog.Error("inbox-service berhenti", "err", err)
		os.Exit(1)
	}
}

func run() error {
	logger.Setup("inbox-service")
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

	token := middleware.InternalToken(cfg.JWTSecret)
	auth := services.NewAuthClient(cfg.AuthServiceURL, token)
	inbox := services.NewInbox(repository.NewInbox(pool, auth), auth, bus,
		services.NewSpaceClient(cfg.SpaceServiceURL, token), services.NewBookingClient(cfg.BookingServiceURL, token))
	inbox.UseTalentGate(services.TalentGate{Auth: auth})
	communities := services.NewCommunities(repository.NewInbox(pool, auth), auth, services.NewWebhooks(), cfg.PublicAppURL)
	inbox.UseCommunities(communities)
	go bus.Consume(ctx, "inbox-service.events", services.InboxEvents, inbox.HandleEvent)

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(middleware.Route, middleware.LimitBody())
	handlers.InboxRoutes(r, inbox, cfg.JWTSecret, auth.AdminGate)
	handlers.CommunityRoutes(r, communities, cfg.JWTSecret)
	handlers.MetricsRoutes(r, pool, cfg.JWTSecret)
	return serve(ctx, cfg.Port, r)
}

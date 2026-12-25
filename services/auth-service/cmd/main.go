// Command auth-service menangani registrasi, login, JWT, dan verifikasi email.
// Jalankan "server seed" untuk memuat akun demo dari SEED_FILE lalu keluar.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"

	"lockinspace/auth-service/internal/config"
	"lockinspace/auth-service/internal/db"
	"lockinspace/auth-service/internal/events"
	"lockinspace/auth-service/internal/handlers"
	"lockinspace/auth-service/internal/mail"
	"lockinspace/auth-service/internal/repository"
	"lockinspace/auth-service/internal/services"
)

func main() {
	if err := run(); err != nil {
		slog.Error("auth-service berhenti", "err", err)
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

	users := repository.NewUsers(pool)
	auth, err := services.NewAuth(cfg, users, mail.NewSender(cfg.Mail))
	if err != nil {
		return err
	}
	if err := auth.SeedAdmin(ctx); err != nil {
		return err
	}

	if err := auth.SeedDefaultAccounts(ctx); err != nil {
		return err
	}

	seedOnly := len(os.Args) > 1 && os.Args[1] == "seed"
	if seedOnly || cfg.SeedDemo {
		if err := auth.SeedDemoUsers(ctx, cfg.SeedFile); err != nil {
			return err
		}
	}
	if seedOnly {
		return nil
	}

	bus, err := events.New(cfg.RabbitURL)
	if err != nil {
		return err
	}
	go bus.Consume(ctx, "auth-service.notifications", []string{events.NotificationSend, events.CancellationRequiresAdmin}, auth.HandleEvent)

	inbox := services.NewInbox(repository.NewInbox(pool), users, bus, services.NewSpaceClient(cfg.SpaceServiceURL))
	// Queue terpisah dari email: email yang gagal lalu diulang tidak ikut mengulang notifikasi, dan sebaliknya.
	go bus.Consume(ctx, "auth-service.inbox", services.InboxEvents, inbox.HandleEvent)

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	handlers.Routes(r, auth, cfg.JWTSecret, cfg.PublicAppURL)
	handlers.InboxRoutes(r, inbox, cfg.JWTSecret)
	return serve(ctx, cfg.Port, r)
}

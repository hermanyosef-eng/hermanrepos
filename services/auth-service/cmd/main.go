// Command auth-service menangani registrasi, login, JWT, dan verifikasi email.
// Jalankan "server seed" untuk memuat akun demo dari SEED_FILE lalu keluar.
package main

import (
	"strings"
	"fmt"
	"time"
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"lockinspace/auth-service/internal/config"
	"lockinspace/auth-service/internal/db"
	"lockinspace/auth-service/internal/events"
	"lockinspace/auth-service/internal/handlers"
	"lockinspace/auth-service/internal/logger"
	"lockinspace/auth-service/internal/mail"
	"lockinspace/auth-service/internal/middleware"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
	"lockinspace/auth-service/internal/security"
	"lockinspace/auth-service/internal/services"
	"lockinspace/auth-service/internal/storage"
)

func main() {
	time.Local = time.UTC // Waktu disimpan dan dikirim dalam UTC; zona kota space hanya dipakai saat menghitung jadwal dan tampilan.
	if err := run(); err != nil {
		slog.Error("auth-service berhenti", "err", err)
		os.Exit(1)
	}
}

func run() error {
	logger.Setup("auth-service")
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	models.UseRegion(cfg.Region)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	users := repository.NewUsers(pool)
	mailer := mail.NewSender(cfg.Mail)
	media, err := storage.New(ctx, cfg.Media)
	if err != nil {
		return err
	}
	identityFiles, err := storage.New(ctx, cfg.KYC)
	if err != nil {
		return err
	}
	// Semua file identitas dienkripsi sebelum ditulis, dan hanya dibuka di memori.
	kycFiles := security.NewVault(identityFiles, cfg.IdentityKeys)
	auth, err := services.NewAuth(cfg, users, mailer, media)
	if err != nil {
		return err
	}
	auth.UseKYCFiles(kycFiles)
	if cfg.RedisURL != "" {
		opts, err := redis.ParseURL(cfg.RedisURL)
		if err != nil {
			return fmt.Errorf("REDIS_URL tidak valid") // tanpa isinya, karena memuat password
		}
		rdb := redis.NewClient(opts)
		defer rdb.Close()
		auth.UseRedis(rdb)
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
		if err := auth.SeedSimulation(ctx, users); err != nil {
			return err
		}
		if err := protectIdentities(ctx, kycFiles, services.NewIdentity(services.IdentityConfig{Keys: cfg.IdentityKeys}, users, nil, nil, nil)); err != nil {
			return err
		}
		return services.SeedCommunities(ctx, repository.NewCommunity(pool))
	}

	bus, err := events.New(cfg.RabbitURL)
	if err != nil {
		return err
	}
	go bus.Consume(ctx, "auth-service.notifications", []string{events.NotificationSend, events.CancellationRequiresAdmin}, auth.HandleEvent)

	inbox := services.NewInbox(repository.NewInbox(pool), users, bus, services.NewSpaceClient(cfg.SpaceServiceURL, middleware.InternalToken(cfg.JWTSecret)),
		services.NewBookingClient(cfg.BookingServiceURL, middleware.InternalToken(cfg.JWTSecret)))
	// Queue terpisah dari email: email yang gagal lalu diulang tidak ikut mengulang notifikasi, dan sebaliknya.
	go bus.Consume(ctx, "auth-service.inbox", services.InboxEvents, inbox.HandleEvent)

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(middleware.Route, middleware.LimitBody("/api/v1/users/me/avatar", "/api/v1/kyc/files"))
	dev := cfg.Env == "development"
	talents := repository.NewTalent(pool)
	inbox.UseTalentGate(talents)
	// Contoh talent untuk development, mengikuti SEED_DEMO_DATA.
	if cfg.SeedDemo && cfg.Env != "production" {
		if err := talents.SeedDemo(ctx, strings.ToLower(os.Getenv("CUSTOMER_USERNAME"))); err != nil {
			return err
		}
	}

	otp := services.NewOTPProvider(cfg.OTP, mailer, cfg.Region.DefaultLocale, dev)
	identity := services.NewIdentity(services.IdentityConfig{Secret: cfg.JWTSecret, Files: kycFiles, Dev: dev, AutoVerify: kycAutoVerify(dev),
		Keys: cfg.IdentityKeys, PurgeVerified: cfg.PurgeVerifiedKYC,
		OCR: services.NewOCRProvider(os.Getenv("KYC_OCR_PROVIDER"), os.Getenv("KYC_OCR_URL"), os.Getenv("KYC_OCR_API_KEY"))},
		users, bus, otp, services.NewPaymentProvider(cfg.Payment))
	if err := protectIdentities(ctx, kycFiles, identity); err != nil {
		return err
	}
	go func() {
		for ticker := time.NewTicker(time.Hour); ; {
			identity.PurgeVerifiedFiles(ctx)
			select {
			case <-ctx.Done():
				ticker.Stop()
				return
			case <-ticker.C:
			}
		}
	}()
	slog.Info("konfigurasi deployment", "negara", cfg.Region.Country, "mode", cfg.Region.Mode,
		"pembayaran", cfg.Payment.Provider, "otp", cfg.OTP.Provider, "storage", cfg.Media.Kind)
	go bus.Consume(ctx, "auth-service.otp", services.OTPEvents, identity.HandleOTP)

	auth.UseOTP(otp, cfg.DeviceOTP)
	handlers.Routes(r, auth, cfg.JWTSecret, cfg.PublicAppURL)
	handlers.History(r, pool, middleware.Member(cfg.JWTSecret, auth.AdminGate))
	handlers.HistoryActors(r, pool, middleware.Member(cfg.JWTSecret, auth.AdminGate))
	handlers.ConfigRoutes(r, cfg.Region, otp.PhoneChannel())
	handlers.InboxRoutes(r, inbox, cfg.JWTSecret, auth.AdminGate)
	talentService := services.NewTalent(talents, users, repository.NewInbox(pool), media, cfg.PublicAPIURL, cfg.Region)
	talentService.UseCertificateFiles(kycFiles)
	talentService.UseBus(bus)
	go talentService.RunReminders(ctx, time.Hour)
	handlers.TalentRoutes(r, talentService, cfg.JWTSecret, auth.AdminGate)
	handlers.CommunityRoutes(r, services.NewCommunity(repository.NewCommunity(pool), users, repository.NewInbox(pool), media, mailer, cfg.PublicAPIURL, cfg.PublicAppURL), cfg.JWTSecret, auth.AdminGate)
	handlers.LogRoutes(r, services.NewLogs(logger.Dir()), cfg.Region.Timezone, cfg.JWTSecret, auth.AdminGate)
	handlers.IdentityRoutes(r, identity, cfg.JWTSecret, auth.AdminGate)
	handlers.MetricsRoutes(r, pool, cfg.JWTSecret)
	handlers.WalletRoutes(r, services.NewWallet(users, walletGateway(cfg.PublicAppURL)), auth, cfg.JWTSecret, auth.AdminGate)
	return serve(ctx, cfg.Port, r)
}

// walletGateway: deposit hanya lewat pembayaran simulasi; dengan gateway sungguhan dimatikan sampai disambungkan.
func walletGateway(appURL string) services.Gateway {
	g := services.Gateway{URL: strings.TrimRight(os.Getenv("PAYMENT_GATEWAY_URL"), "/"), PublicURL: strings.TrimRight(os.Getenv("PUBLIC_PAYMENT_URL"), "/"),
		Secret: os.Getenv("PAYMENT_WEBHOOK_SECRET"), AppURL: appURL}
	if p := os.Getenv("PAYMENT_PROVIDER"); p != "" && p != "dummy" || g.PublicURL == "" || g.Secret == "" {
		g.URL = ""
	}
	return g
}

// kycAutoVerify: di development bawaannya aktif; di environment lain harus ditulis sendiri, karena pengajuan apa pun langsung lolos.
func kycAutoVerify(dev bool) bool {
	v := os.Getenv("KYC_AUTO_VERIFY")
	return v == "true" || v == "" && dev
}

// protectIdentities mengenkripsi file dan nomor identitas yang tersimpan sebelum enkripsi dipasang.
func protectIdentities(ctx context.Context, files security.Vault, identity *services.Identity) error {
	count, err := files.EncryptExisting(ctx)
	if err != nil {
		return fmt.Errorf("enkripsi file identitas: %w", err)
	}
	if count > 0 {
		slog.Info("file identitas lama dienkripsi", "jumlah", count)
	}
	return identity.ProtectExisting(ctx)
}

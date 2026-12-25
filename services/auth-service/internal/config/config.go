// Package config membaca konfigurasi dari environment variables.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Mail struct {
	Host, Port, Username, Password string
	Encryption                     string // none | tls | ssl
	FromAddress, FromName          string
}

// DefaultAccount adalah akun bawaan untuk development, dibaca dari <PREFIX>_USERNAME dan <PREFIX>_PASSWORD.
type DefaultAccount struct{ Name, Username, Password, Role string }

// OAuthClient kosong berarti provider itu belum disambungkan.
type OAuthClient struct{ ID, Secret string }

type Config struct {
	Port, Env, DatabaseURL     string
	JWTSecret                  string
	CookieDomain               string // kosong berarti cookie hanya untuk host API
	AccessTTL, RefreshTTL      time.Duration
	AdminEmail, AdminPassword  string
	SeedDemo                   bool
	SeedFile                   string
	PublicAPIURL, PublicAppURL string
	RabbitURL                  string
	SpaceServiceURL            string
	UploadDir                  string
	KYCDir                     string // folder privat, tidak pernah disajikan sebagai file publik
	Google, Apple              OAuthClient
	BookingServiceURL          string
	DefaultAccounts            []DefaultAccount
	Mail                       Mail
}

func Load() (Config, error) {
	var l loader
	c := Config{
		Port: l.must("PORT"), Env: l.must("APP_ENV"), DatabaseURL: l.must("DATABASE_URL"),
		JWTSecret: l.must("JWT_SECRET"), CookieDomain: os.Getenv("COOKIE_DOMAIN"),
		AdminEmail: l.must("ADMIN_SEED_EMAIL"), AdminPassword: l.must("ADMIN_SEED_PASSWORD"),
		PublicAPIURL: l.must("PUBLIC_API_URL"), PublicAppURL: l.must("PUBLIC_APP_URL"),
		RabbitURL:         l.must("RABBITMQ_URL"),
		UploadDir:         l.must("UPLOAD_DIR"),
		KYCDir:            l.must("KYC_DIR"),
		Google:            OAuthClient{os.Getenv("GOOGLE_CLIENT_ID"), os.Getenv("GOOGLE_CLIENT_SECRET")},
		Apple:             OAuthClient{os.Getenv("APPLE_CLIENT_ID"), os.Getenv("APPLE_CLIENT_SECRET")},
		SpaceServiceURL:   strings.TrimRight(l.must("SPACE_SERVICE_URL"), "/"),
		BookingServiceURL: strings.TrimRight(l.must("BOOKING_SERVICE_URL"), "/"),
		DefaultAccounts: []DefaultAccount{
			{"Admin", os.Getenv("ADMIN_USERNAME"), os.Getenv("ADMIN_PASSWORD"), "superadmin"},
			{"Space Owner", os.Getenv("SPACEOWNER_USERNAME"), os.Getenv("SPACEOWNER_PASSWORD"), "spaceowner"},
			{"Customer", os.Getenv("CUSTOMER_USERNAME"), os.Getenv("CUSTOMER_PASSWORD"), "customer"},
		},
		SeedDemo: os.Getenv("SEED_DEMO_DATA") == "true", SeedFile: os.Getenv("SEED_FILE"),
		Mail: Mail{
			Host: l.must("MAIL_HOST"), Port: l.must("MAIL_PORT"),
			Username: os.Getenv("MAIL_USERNAME"), Password: os.Getenv("MAIL_PASSWORD"),
			Encryption:  l.must("MAIL_ENCRYPTION"),
			FromAddress: l.must("MAIL_FROM_ADDRESS"), FromName: l.must("MAIL_FROM_NAME"),
		},
	}
	access, refresh := l.must("JWT_EXPIRES_IN"), l.must("JWT_REFRESH_EXPIRES_IN")
	if err := l.err(); err != nil {
		return c, err
	}
	var err error
	if c.AccessTTL, err = time.ParseDuration(access); err != nil {
		return c, fmt.Errorf("JWT_EXPIRES_IN: %w", err)
	}
	if c.RefreshTTL, err = time.ParseDuration(refresh); err != nil {
		return c, fmt.Errorf("JWT_REFRESH_EXPIRES_IN: %w", err)
	}
	if err := checkSecrets(c.Env, c.DatabaseURL, map[string]string{"JWT_SECRET": c.JWTSecret}); err != nil {
		return c, err
	}
	if c.Env == "production" {
		if len(c.AdminPassword) < 12 || strings.Contains(c.AdminPassword, "change_this") {
			return c, fmt.Errorf("ADMIN_SEED_PASSWORD minimal 12 karakter dan bukan contoh dari .env.example saat APP_ENV=production")
		}
		if c.SeedDemo {
			return c, fmt.Errorf("SEED_DEMO_DATA harus false saat APP_ENV=production, karena password akun demo tertulis di repositori")
		}
	}
	if filepath.Clean(c.KYCDir) == filepath.Clean(c.UploadDir) {
		return c, fmt.Errorf("KYC_DIR harus berbeda dari UPLOAD_DIR, karena UPLOAD_DIR bisa dibuka publik")
	}
	switch c.Mail.Encryption {
	case "none", "tls", "ssl":
	default:
		return c, fmt.Errorf("MAIL_ENCRYPTION harus none, tls, atau ssl")
	}
	return c, nil
}

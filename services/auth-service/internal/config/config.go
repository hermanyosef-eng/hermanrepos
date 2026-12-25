// Package config membaca konfigurasi dari environment variables.
package config

import (
	"fmt"
	"os"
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

type Config struct {
	Port, Env, DatabaseURL     string
	JWTSecret                  string
	AccessTTL, RefreshTTL      time.Duration
	AdminEmail, AdminPassword  string
	SeedDemo                   bool
	SeedFile                   string
	PublicAPIURL, PublicAppURL string
	RabbitURL                  string
	SpaceServiceURL            string
	UploadDir                  string
	BookingServiceURL          string
	DefaultAccounts            []DefaultAccount
	Mail                       Mail
}

func Load() (Config, error) {
	var l loader
	c := Config{
		Port: l.must("PORT"), Env: l.must("APP_ENV"), DatabaseURL: l.must("DATABASE_URL"),
		JWTSecret:  l.must("JWT_SECRET"),
		AdminEmail: l.must("ADMIN_SEED_EMAIL"), AdminPassword: l.must("ADMIN_SEED_PASSWORD"),
		PublicAPIURL: l.must("PUBLIC_API_URL"), PublicAppURL: l.must("PUBLIC_APP_URL"),
		RabbitURL:         l.must("RABBITMQ_URL"),
		UploadDir:         l.must("UPLOAD_DIR"),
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
	if len(c.JWTSecret) < 32 {
		return c, fmt.Errorf("JWT_SECRET minimal 32 karakter")
	}
	switch c.Mail.Encryption {
	case "none", "tls", "ssl":
	default:
		return c, fmt.Errorf("MAIL_ENCRYPTION harus none, tls, atau ssl")
	}
	return c, nil
}

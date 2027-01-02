// Package config membaca konfigurasi dari environment variables.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"lockinspace/auth-service/internal/security"
	"lockinspace/auth-service/internal/storage"
)

type Mail struct {
	Host, Port, Username, Password string
	Encryption                     string // none | tls | ssl
	FromAddress, FromName          string
}

// DefaultAccount adalah akun bawaan untuk development, dibaca dari <PREFIX>_USERNAME dan <PREFIX>_PASSWORD.
// DefaultAccount: Name adalah nama asli. OwnerName terisi berarti akunnya juga space owner. OldName adalah Name di seed lama.
type DefaultAccount struct {
	Name, Username, Password, Role   string
	OwnerName, DisplayName, OldName string
}

// OAuthClient kosong berarti provider itu belum disambungkan.
type OAuthClient struct{ ID, Secret string }

type Config struct {
	Port, Env, DatabaseURL     string
	JWTSecret                  string
	CookieDomain               string // kosong berarti cookie hanya untuk host API
	AccessTTL, RefreshTTL      time.Duration
	RememberTTL                time.Duration // lama sesi customer/spaceowner dengan "Ingat saya"
	AdminEmail, AdminPassword  string
	SeedDemo                   bool
	SeedFile                   string
	PublicAPIURL, PublicAppURL string
	RabbitURL                  string
	RedisURL string
	DeviceOTP bool // minta kode saat login password dari browser yang belum dikenali
	SuperadminReset bool          // pulihkan password superadmin saat start
	AdminIdle       time.Duration // 0 berarti 15 menit
	SpaceServiceURL            string
	Region                     Region
	Media                      storage.Options
	KYC                        storage.Options // privat, tidak pernah disajikan sebagai file publik
	IdentityKeys               security.Keys
	PurgeVerifiedKYC           bool // hapus foto identitas sesudah disetujui
	Payment                    Payment
	OTP                        OTP
	Google, Apple              OAuthClient
	BookingServiceURL          string
	InboxServiceURL            string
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
		RedisURL:          os.Getenv("REDIS_URL"), // kosong: hitungan percobaan login hanya di memori
		Google:            OAuthClient{os.Getenv("GOOGLE_CLIENT_ID"), os.Getenv("GOOGLE_CLIENT_SECRET")},
		Apple:             OAuthClient{os.Getenv("APPLE_CLIENT_ID"), os.Getenv("APPLE_CLIENT_SECRET")},
		SpaceServiceURL:   strings.TrimRight(l.must("SPACE_SERVICE_URL"), "/"),
		BookingServiceURL: strings.TrimRight(l.must("BOOKING_SERVICE_URL"), "/"),
		InboxServiceURL:   strings.TrimRight(l.must("INBOX_SERVICE_URL"), "/"),
		DefaultAccounts: []DefaultAccount{
			{Name: "Admin", Username: os.Getenv("ADMIN_USERNAME"), Password: os.Getenv("ADMIN_PASSWORD"), Role: "superadmin"},
			{Name: "Raka Pratama", Username: os.Getenv("SPACEOWNER_USERNAME"), Password: os.Getenv("SPACEOWNER_PASSWORD"), Role: "customer",
				OwnerName: "Studio Ruang Kreatif", DisplayName: "Raka P.", OldName: "Space Owner"},
			{Name: "Customer", Username: os.Getenv("CUSTOMER_USERNAME"), Password: os.Getenv("CUSTOMER_PASSWORD"), Role: "customer"},
		},
		DeviceOTP: os.Getenv("DEVICE_OTP") == "true",
		SuperadminReset: os.Getenv("SUPERADMIN_RESET") == "true",
		SeedDemo: os.Getenv("SEED_DEMO_DATA") == "true", SeedFile: os.Getenv("SEED_FILE"),
		Mail: Mail{
			Host: l.must("MAIL_HOST"), Port: l.must("MAIL_PORT"),
			Username: os.Getenv("MAIL_USERNAME"), Password: os.Getenv("MAIL_PASSWORD"),
			Encryption:  l.must("MAIL_ENCRYPTION"),
			FromAddress: l.must("MAIL_FROM_ADDRESS"), FromName: l.must("MAIL_FROM_NAME"),
		},
	}
	access, refresh := l.must("JWT_EXPIRES_IN"), l.must("JWT_REFRESH_EXPIRES_IN")
	ktpKey, pepper := l.must("KTP_ENCRYPTION_KEY"), l.must("NIK_HASH_PEPPER")
	if err := l.err(); err != nil {
		return c, err
	}
	var err error
	c.RememberTTL = 30 * 24 * time.Hour
	if raw := os.Getenv("SESSION_REMEMBER_TTL"); raw != "" {
		if c.RememberTTL, err = time.ParseDuration(raw); err != nil {
			return c, fmt.Errorf("SESSION_REMEMBER_TTL: %w", err)
		}
	}
	if raw := os.Getenv("ADMIN_IDLE_TIMEOUT"); raw != "" {
		if c.AdminIdle, err = time.ParseDuration(raw); err != nil {
			return c, fmt.Errorf("ADMIN_IDLE_TIMEOUT: %w", err)
		}
	}
	if c.AccessTTL, err = time.ParseDuration(access); err != nil {
		return c, fmt.Errorf("JWT_EXPIRES_IN: %w", err)
	}
	if c.RefreshTTL, err = time.ParseDuration(refresh); err != nil {
		return c, fmt.Errorf("JWT_REFRESH_EXPIRES_IN: %w", err)
	}
	if c.IdentityKeys, err = identityKeys(c.Env, ktpKey, pepper); err != nil {
		return c, err
	}
	c.PurgeVerifiedKYC = os.Getenv("KTP_DELETE_AFTER_APPROVAL") != "false"
	if c.Env == "production" {
		if len(c.AdminPassword) < 12 || strings.Contains(c.AdminPassword, "change_this") || strings.Contains(c.AdminPassword, "LockinTest") {
			return c, fmt.Errorf("ADMIN_SEED_PASSWORD minimal 12 karakter dan bukan contoh dari .env.example saat APP_ENV=production")
		}
		if os.Getenv("KYC_AUTO_VERIFY") == "true" {
			return c, fmt.Errorf("KYC_AUTO_VERIFY tidak boleh true saat APP_ENV=production, karena semua pengajuan identitas langsung lolos")
		}
		if c.SeedDemo {
			return c, fmt.Errorf("SEED_DEMO_DATA harus false saat APP_ENV=production, karena password akun demo tertulis di repositori")
		}
	}
	if c.Region, err = LoadRegion(); err != nil {
		return c, err
	}
	if c.Media, err = storage.FromEnv("UPLOAD_DIR", "S3_BUCKET"); err != nil {
		return c, err
	}
	if c.KYC, err = storage.FromEnv("KYC_DIR", "S3_KYC_BUCKET"); err != nil {
		return c, err
	}
	if c.KYC.Kind == "local" && filepath.Clean(c.KYC.Dir) == filepath.Clean(c.Media.Dir) || c.KYC.Kind != "local" && c.KYC.Bucket == c.Media.Bucket {
		return c, fmt.Errorf("KYC_DIR dan S3_KYC_BUCKET harus berbeda dari UPLOAD_DIR dan S3_BUCKET, karena isi yang kedua bisa dibuka publik")
	}
	if c.Payment, err = loadPayment(c.Region, c.Env); err != nil {
		return c, err
	}
	if c.OTP, err = loadOTP(); err != nil {
		return c, err
	}
	switch c.Mail.Encryption {
	case "none", "tls", "ssl":
	default:
		return c, fmt.Errorf("MAIL_ENCRYPTION harus none, tls, atau ssl")
	}
	return c, nil
}

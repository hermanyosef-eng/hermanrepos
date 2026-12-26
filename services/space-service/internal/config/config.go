// Package config membaca konfigurasi dari environment variables.
package config

import (
	"os"
	"strings"

	"lockinspace/space-service/internal/geoip"
)

type Config struct {
	Port, DatabaseURL, JWTSecret string
	SeedDemo                     bool
	SeedFile                     string
	BookingServiceURL            string
	AuthServiceURL               string
	PublicAPIURL, UploadDir      string
	Production                   bool
	Geo                          geoip.Options
	// Opsional. Kalau ketiganya diisi, artikel blog disalin ke WordPress.
	WordPressURL, WordPressUser, WordPressAppPassword string
}

func Load() (Config, error) {
	var l loader
	env := l.must("APP_ENV")
	c := Config{
		Port: l.must("PORT"), DatabaseURL: l.must("DATABASE_URL"), JWTSecret: l.must("JWT_SECRET"),
		SeedDemo: os.Getenv("SEED_DEMO_DATA") == "true", SeedFile: os.Getenv("SEED_FILE"),
		BookingServiceURL: strings.TrimRight(l.must("BOOKING_SERVICE_URL"), "/"),
		AuthServiceURL:    strings.TrimRight(l.must("AUTH_SERVICE_URL"), "/"),
		PublicAPIURL:      strings.TrimRight(l.must("PUBLIC_API_URL"), "/"), UploadDir: l.must("UPLOAD_DIR"),
		Production: env == "production",
		Geo: geoip.Options{TrustHeaders: os.Getenv("TRUST_PROXY_HEADERS") == "true", DBPath: os.Getenv("GEOIP_DB_PATH"),
			DevCountry: os.Getenv("DEV_DEFAULT_COUNTRY")},
		WordPressURL:  strings.TrimRight(os.Getenv("WORDPRESS_API_URL"), "/"),
		WordPressUser: os.Getenv("WORDPRESS_APP_USER"), WordPressAppPassword: os.Getenv("WORDPRESS_APP_PASSWORD"),
	}
	if err := l.err(); err != nil {
		return c, err
	}
	return c, checkSecrets(env, c.DatabaseURL, map[string]string{"JWT_SECRET": c.JWTSecret})
}

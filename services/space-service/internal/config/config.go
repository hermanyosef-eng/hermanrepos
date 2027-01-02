// Package config membaca konfigurasi dari environment variables.
package config

import (
	"cmp"
	"os"
	"strings"

	"lockinspace/space-service/internal/geoip"
	"lockinspace/space-service/internal/storage"
)

type Config struct {
	Port, DatabaseURL, JWTSecret string
	SeedDemo                     bool
	SeedFile                     string
	BookingServiceURL            string
	AuthServiceURL               string
	InboxServiceURL              string
	PublicAPIURL, PublicAppURL   string
	Region                       Region
	Media                        storage.Options
	Production                   bool
	Geo                          geoip.Options
	RedisURL                     string // kosong: katalog publik tidak di-cache
}

func Load() (Config, error) {
	var l loader
	env := l.must("APP_ENV")
	c := Config{
		Port: l.must("PORT"), DatabaseURL: l.must("DATABASE_URL"), JWTSecret: l.must("JWT_SECRET"),
		SeedDemo: os.Getenv("SEED_DEMO_DATA") == "true", SeedFile: os.Getenv("SEED_FILE"),
		RedisURL:          os.Getenv("REDIS_URL"),
		BookingServiceURL: strings.TrimRight(l.must("BOOKING_SERVICE_URL"), "/"),
		AuthServiceURL:    strings.TrimRight(l.must("AUTH_SERVICE_URL"), "/"),
		InboxServiceURL:   strings.TrimRight(l.must("INBOX_SERVICE_URL"), "/"),
		PublicAPIURL:      strings.TrimRight(l.must("PUBLIC_API_URL"), "/"),
		PublicAppURL:      strings.TrimRight(l.must("PUBLIC_APP_URL"), "/"),
		Production: env == "production",
		Geo: geoip.Options{TrustHeaders: os.Getenv("TRUST_PROXY_HEADERS") == "true", DBPath: os.Getenv("GEOIP_DB_PATH"),
			DevCountry: os.Getenv("DEV_DEFAULT_COUNTRY")},
	}
	if err := l.err(); err != nil {
		return c, err
	}
	var err error
	if c.Region, err = LoadRegion(); err != nil {
		return c, err
	}
	if c.Region.Mode == ModeRegional {
		c.Geo = geoip.Options{Fixed: c.Region.Country}
	}
	c.Geo.DevCountry = cmp.Or(c.Geo.DevCountry, c.Region.Country)
	if c.Media, err = storage.FromEnv("UPLOAD_DIR", "S3_BUCKET"); err != nil {
		return c, err
	}
	return c, checkSecrets(env, c.DatabaseURL, map[string]string{"JWT_SECRET": c.JWTSecret})
}

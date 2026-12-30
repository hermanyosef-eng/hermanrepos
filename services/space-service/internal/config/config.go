// Package config membaca konfigurasi dari environment variables.
package config

import (
	"cmp"
	"fmt"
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
	PublicAPIURL, PublicAppURL   string
	Region                       Region
	Media                        storage.Options
	Production                   bool
	Geo                          geoip.Options
	CMSProvider                  string // local atau wordpress
	RedisURL                     string // kosong: katalog publik tidak di-cache
	// Hanya untuk CMS_PROVIDER=wordpress. Kalau ketiganya diisi, artikel blog disalin ke WordPress.
	WordPressURL, WordPressUser, WordPressAppPassword string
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
		PublicAPIURL:      strings.TrimRight(l.must("PUBLIC_API_URL"), "/"),
		PublicAppURL:      strings.TrimRight(l.must("PUBLIC_APP_URL"), "/"),
		Production: env == "production",
		Geo: geoip.Options{TrustHeaders: os.Getenv("TRUST_PROXY_HEADERS") == "true", DBPath: os.Getenv("GEOIP_DB_PATH"),
			DevCountry: os.Getenv("DEV_DEFAULT_COUNTRY")},
		CMSProvider:   cmp.Or(os.Getenv("CMS_PROVIDER"), "local"),
		WordPressURL:  strings.TrimRight(os.Getenv("WORDPRESS_API_URL"), "/"),
		WordPressUser: os.Getenv("WORDPRESS_APP_USER"), WordPressAppPassword: os.Getenv("WORDPRESS_APP_PASSWORD"),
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
	if c.CMSProvider != "local" && c.CMSProvider != "wordpress" {
		return c, fmt.Errorf("CMS_PROVIDER harus local atau wordpress")
	}
	return c, checkSecrets(env, c.DatabaseURL, map[string]string{"JWT_SECRET": c.JWTSecret})
}

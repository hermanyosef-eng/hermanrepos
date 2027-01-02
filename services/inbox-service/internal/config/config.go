// Package config membaca konfigurasi dari environment variables.
package config

import (
	"os"
	"strings"
)

type Config struct {
	Port, Env, DatabaseURL, JWTSecret string
	RabbitURL                         string
	AuthServiceURL                    string
	SpaceServiceURL                   string
	BookingServiceURL                 string
	PublicAppURL                      string
}

func Load() (Config, error) {
	var l loader
	url := func(key string) string { return strings.TrimRight(l.must(key), "/") }
	c := Config{
		Port: l.must("PORT"), Env: os.Getenv("APP_ENV"), DatabaseURL: l.must("DATABASE_URL"), JWTSecret: l.must("JWT_SECRET"),
		RabbitURL: l.must("RABBITMQ_URL"), AuthServiceURL: url("AUTH_SERVICE_URL"), SpaceServiceURL: url("SPACE_SERVICE_URL"),
		BookingServiceURL: url("BOOKING_SERVICE_URL"), PublicAppURL: url("PUBLIC_APP_URL"),
	}
	if err := l.err(); err != nil {
		return c, err
	}
	return c, checkSecrets(c.Env, c.DatabaseURL, map[string]string{"JWT_SECRET": c.JWTSecret})
}

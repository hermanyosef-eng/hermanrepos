// Package config membaca konfigurasi dari environment variables.
package config

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port, DatabaseURL, JWTSecret string
	SpaceServiceURL              string
	AuthServiceURL               string
	PaymentURL, PublicPaymentURL string
	WebhookSecret, PublicAppURL  string
	RabbitURL                    string
	HoldDuration                 time.Duration
}

func Load() (Config, error) {
	var l loader
	trim := func(k string) string { return strings.TrimRight(l.must(k), "/") }
	c := Config{
		Port: l.must("PORT"), DatabaseURL: l.must("DATABASE_URL"), JWTSecret: l.must("JWT_SECRET"),
		SpaceServiceURL: trim("SPACE_SERVICE_URL"), AuthServiceURL: trim("AUTH_SERVICE_URL"),
		PaymentURL:      trim("PAYMENT_GATEWAY_URL"), PublicPaymentURL: trim("PUBLIC_PAYMENT_URL"),
		WebhookSecret: l.must("PAYMENT_WEBHOOK_SECRET"), PublicAppURL: trim("PUBLIC_APP_URL"),
		RabbitURL: l.must("RABBITMQ_URL"),
	}
	hold, env := l.must("BOOKING_HOLD_MINUTES"), l.must("APP_ENV")
	if err := l.err(); err != nil {
		return c, err
	}
	minutes, err := strconv.Atoi(hold)
	if err != nil || minutes < 1 {
		return c, fmt.Errorf("BOOKING_HOLD_MINUTES harus bilangan bulat positif")
	}
	c.HoldDuration = time.Duration(minutes) * time.Minute
	return c, checkSecrets(env, c.DatabaseURL, map[string]string{"JWT_SECRET": c.JWTSecret, "PAYMENT_WEBHOOK_SECRET": c.WebhookSecret})
}

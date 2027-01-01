// Package config membaca konfigurasi dari environment variables.
package config

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"lockinspace/booking-service/internal/storage"
)

type Config struct {
	Port, DatabaseURL, JWTSecret string
	SpaceServiceURL              string
	AuthServiceURL               string
	ArchiveAfterYears int // 0 berarti 3 tahun
	PaymentURL, PublicPaymentURL string
	WebhookSecret, PublicAppURL  string
	PublicAPIURL                 string // awalan URL media hasil upload
	RabbitURL                    string
	Region                       Region
	Payment                      Payment
	HoldDuration                 time.Duration
	// Komisi platform untuk experience (persen) dan label biaya platformnya; label kosong memakai terjemahan frontend.
	ExperienceCommissionPct int
	ExperienceFeeLabel      string
	Production                   bool
	// PayoutAutoTransfer menganggap penarikan ke bank langsung terkirim. Hanya simulasi: bawaannya mati di production.
	PayoutAutoTransfer bool
	Evidence           storage.Options // bukti komplain, privat
	SeedFile                     string // hanya dibaca "server seed"
}

func Load() (Config, error) {
	var l loader
	trim := func(k string) string { return strings.TrimRight(l.must(k), "/") }
	c := Config{
		Port: l.must("PORT"), DatabaseURL: l.must("DATABASE_URL"), JWTSecret: l.must("JWT_SECRET"),
		SpaceServiceURL: trim("SPACE_SERVICE_URL"), AuthServiceURL: trim("AUTH_SERVICE_URL"),
		// Hanya untuk PAYMENT_PROVIDER=dummy, jadi diperiksa di loadPayment.
		PaymentURL: strings.TrimRight(getenv("PAYMENT_GATEWAY_URL"), "/"), PublicPaymentURL: strings.TrimRight(getenv("PUBLIC_PAYMENT_URL"), "/"),
		WebhookSecret: getenv("PAYMENT_WEBHOOK_SECRET"), PublicAppURL: trim("PUBLIC_APP_URL"), PublicAPIURL: strings.TrimRight(getenv("PUBLIC_API_URL"), "/"),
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
	c.Production, c.SeedFile = env == "production", getenv("SEED_FILE")
	c.HoldDuration = time.Duration(minutes) * time.Minute

	c.ExperienceFeeLabel, c.ExperienceCommissionPct = getenv("EXPERIENCE_FEE_LABEL"), 20
	if v := getenv("EXPERIENCE_COMMISSION_PCT"); v != "" {
		pct, err := strconv.Atoi(v)
		if err != nil || pct < 0 || pct > 50 {
			return c, errors.New("EXPERIENCE_COMMISSION_PCT harus 0 sampai 50")
		}
		c.ExperienceCommissionPct = pct
	}
	c.PayoutAutoTransfer = !c.Production
	if raw := getenv("PAYOUT_AUTO_TRANSFER"); raw != "" {
		if c.PayoutAutoTransfer, err = strconv.ParseBool(raw); err != nil {
			return c, fmt.Errorf("PAYOUT_AUTO_TRANSFER harus true atau false")
		}
	}
	if c.Evidence, err = storage.FromEnv("EVIDENCE_DIR", "S3_EVIDENCE_BUCKET"); err != nil {
		return c, err
	}
	if raw := getenv("ARCHIVE_AFTER_YEARS"); raw != "" {
		if c.ArchiveAfterYears, err = strconv.Atoi(raw); err != nil || c.ArchiveAfterYears < 1 {
			return c, fmt.Errorf("ARCHIVE_AFTER_YEARS harus bilangan bulat positif")
		}
	}
	if c.Region, err = LoadRegion(); err != nil {
		return c, err
	}
	if c.Payment, err = loadPayment(c.Region, env); err != nil {
		return c, err
	}
	return c, checkSecrets(env, c.DatabaseURL, map[string]string{"JWT_SECRET": c.JWTSecret})
}

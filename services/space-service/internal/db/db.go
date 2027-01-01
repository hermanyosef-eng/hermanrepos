// Package db membuka koneksi PostgreSQL dan menerapkan skema.
package db

import (
	"context"
	_ "embed"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed schema.sql
var schema string

//go:embed site_pages.sql
var sitePages string

//go:embed site_legal.sql
var siteLegal string

//go:embed faq_items.sql
var faqItems string

//go:embed site_locales.sql
var siteLocales string

//go:embed talent_pages.sql
var talentPages string

//go:embed ktp_pages.sql
var ktpPages string

//go:embed complaint_pages.sql
var complaintPages string

//go:embed addon_pages.sql
var addonPages string

//go:embed pricing_pages.sql
var pricingPages string

// Connect mencoba ulang selama ±30 detik, lalu menjalankan schema.sql, site_pages.sql, dan faq_items.sql (idempotent).
func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("konfigurasi database: %w", err)
	}
	cfg.ConnConfig.RuntimeParams["timezone"] = "UTC" // Apa pun setelan server databasenya.
	cfg.PrepareConn = setActor
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("konfigurasi database: %w", err)
	}
	for attempt := 1; ; attempt++ {
		if err = pool.Ping(ctx); err == nil {
			break
		}
		if attempt == 15 || ctx.Err() != nil {
			pool.Close()
			return nil, fmt.Errorf("database tidak bisa dihubungi: %w", err)
		}
		time.Sleep(2 * time.Second)
	}
	if _, err = pool.Exec(ctx, schema+sitePages+faqItems+siteLegal+siteLocales+talentPages+complaintPages+addonPages+pricingPages+ktpPages); err != nil {
		pool.Close()
		return nil, fmt.Errorf("menerapkan skema: %w", err)
	}
	return pool, nil
}

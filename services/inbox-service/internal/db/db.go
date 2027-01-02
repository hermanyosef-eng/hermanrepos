// Package db membuka koneksi PostgreSQL dan menerapkan skema.
package db

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed schema.sql
var schema string

const missingDatabase = "3D000"

// Connect mencoba ulang selama ±30 detik, lalu menjalankan schema.sql (idempotent). Database yang belum ada dibuat dulu,
// karena skrip init PostgreSQL hanya berjalan saat volumenya masih kosong.
func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, errors.New("DATABASE_URL tidak valid") // Error aslinya memuat URL beserta password.
	}
	cfg.ConnConfig.RuntimeParams["timezone"] = "UTC" // Apa pun setelan server databasenya.
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("konfigurasi database: %w", err)
	}
	for attempt := 1; ; attempt++ {
		if err = pool.Ping(ctx); err == nil {
			break
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == missingDatabase {
			err = create(ctx, cfg.ConnConfig)
		}
		if attempt == 15 || ctx.Err() != nil {
			pool.Close()
			return nil, fmt.Errorf("database tidak bisa dihubungi: %w", err)
		}
		time.Sleep(2 * time.Second)
	}
	if _, err = pool.Exec(ctx, schema); err != nil {
		pool.Close()
		return nil, fmt.Errorf("menerapkan skema: %w", err)
	}
	return pool, nil
}

// create membuat database tujuan lewat database bawaan "postgres".
func create(ctx context.Context, target *pgx.ConnConfig) error {
	admin := target.Copy()
	admin.Database = "postgres"
	conn, err := pgx.ConnectConfig(ctx, admin)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	_, err = conn.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{target.Database}.Sanitize())
	return err
}

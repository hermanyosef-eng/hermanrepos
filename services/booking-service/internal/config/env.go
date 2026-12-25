package config

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
)

// loader mengumpulkan semua env yang kosong agar dilaporkan sekaligus.
type loader struct{ missing []string }

func (l *loader) must(key string) string {
	v := os.Getenv(key)
	if v == "" {
		l.missing = append(l.missing, key)
	}
	return v
}

func (l *loader) err() error {
	if len(l.missing) > 0 {
		return fmt.Errorf("environment variable wajib diisi: %s", strings.Join(l.missing, ", "))
	}
	return nil
}

// SetupLogger memakai LOG_LEVEL (debug, info, warn, error); default info.
func SetupLogger() {
	var level slog.Level
	_ = level.UnmarshalText([]byte(os.Getenv("LOG_LEVEL")))
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})))
}

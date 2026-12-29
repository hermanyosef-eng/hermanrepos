package services

import (
	"context"
	"log/slog"
	"time"
)

const defaultArchiveYears = 3

func (s *Bookings) archiveOld(ctx context.Context) {
	years := s.cfg.ArchiveAfterYears
	if years == 0 {
		years = defaultArchiveYears
	}
	n, err := s.repo.Archive(ctx, time.Now().AddDate(-years, 0, 0))
	if err != nil {
		slog.Error("pengarsipan gagal", "err", err)
	} else if n > 0 {
		slog.Info("data lama diarsipkan", "jumlah", n)
	}
}

// Archived mengembalikan satu halaman arsip. kind: "bookings" atau "payouts".
func (s *Bookings) Archived(ctx context.Context, kind string) (any, error) {
	if kind == "payouts" {
		return s.repo.ArchivedPayouts(ctx)
	}
	return s.repo.ArchivedBookings(ctx)
}

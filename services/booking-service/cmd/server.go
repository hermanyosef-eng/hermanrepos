package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"lockinspace/booking-service/internal/logger"
)

// serve menjalankan HTTP server sampai ctx dibatalkan, lalu shutdown dengan rapi.
// HOST opsional; kosong berarti semua interface.
func serve(ctx context.Context, port string, h http.Handler) error {
	srv := &http.Server{Addr: os.Getenv("HOST") + ":" + port, Handler: logger.HTTP(h), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		_ = srv.Shutdown(sctx)
	}()
	slog.Info("booking-service listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

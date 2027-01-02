// ocr-service membaca foto KTP untuk auth-service. Tanpa database; kalau mati, formulir KYC diisi manual.
package main

import (
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"time"

	"lockinspace/ocr-service/internal/handlers"
	"lockinspace/ocr-service/internal/services"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", "ocr-service"))
	if err := run(); err != nil {
		slog.Error("ocr-service berhenti", "err", err)
		os.Exit(1)
	}
}

func run() error {
	token := os.Getenv("OCR_SERVICE_TOKEN")
	if len(token) < 32 {
		return errors.New("OCR_SERVICE_TOKEN minimal 32 karakter")
	}
	path, err := exec.LookPath("tesseract")
	if err != nil {
		return err
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8006"
	}
	server := &http.Server{Addr: ":" + port, Handler: handlers.New(services.Tesseract{Path: path}, token, 2),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: time.Minute}
	return server.ListenAndServe()
}

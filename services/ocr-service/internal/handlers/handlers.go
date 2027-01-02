// Package handlers: satu endpoint baca KTP dan /health. Foto tidak disimpan dan hasil bacaan tidak dicatat.
package handlers

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"time"

	"lockinspace/ocr-service/internal/models"
)

const (
	maxPhoto = 6 << 20 // sedikit di atas batas upload KTP di auth-service
	timeout  = 20 * time.Second
)

type Reader interface {
	ReadKTP(ctx context.Context, photo []byte) (models.KTPData, error)
}

// New memasang rute. Paling banyak slots foto dibaca bersamaan, karena tesseract memakai CPU penuh.
func New(reader Reader, token string, slots int) http.Handler {
	busy := make(chan struct{}, slots)
	want := []byte("Bearer " + token)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, http.StatusOK, map[string]string{"status": "ok", "service": "ocr-service"})
	})
	mux.HandleFunc("POST /v1/ktp", func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), want) != 1 {
			fail(w, http.StatusUnauthorized, "token tidak dikenal")
			return
		}
		// Dibaca sebagai aliran, supaya foto KTP tidak pernah ditulis ke berkas sementara.
		r.Body = http.MaxBytesReader(w, r.Body, maxPhoto+1<<20)
		form, err := r.MultipartReader()
		if err != nil {
			fail(w, http.StatusBadRequest, "harus multipart dengan berkas image")
			return
		}
		part, err := form.NextPart()
		if err != nil || part.FormName() != "image" {
			fail(w, http.StatusBadRequest, "harus multipart dengan berkas image")
			return
		}
		photo, err := io.ReadAll(io.LimitReader(part, maxPhoto+1))
		if err != nil || len(photo) == 0 || len(photo) > maxPhoto {
			fail(w, http.StatusBadRequest, "foto kosong atau terlalu besar")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		select {
		case busy <- struct{}{}:
			defer func() { <-busy }()
		case <-ctx.Done():
			fail(w, http.StatusServiceUnavailable, "sedang sibuk")
			return
		}
		data, err := reader.ReadKTP(ctx, photo)
		if err != nil {
			slog.Warn("OCR KTP gagal", "err", err)
			fail(w, http.StatusUnprocessableEntity, "foto tidak terbaca")
			return
		}
		reply(w, http.StatusOK, data)
	})
	return mux
}

func fail(w http.ResponseWriter, status int, msg string) {
	reply(w, status, map[string]string{"message": msg})
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

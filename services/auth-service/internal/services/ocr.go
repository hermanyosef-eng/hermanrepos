package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"time"

	"lockinspace/auth-service/internal/models"
)

// OCRProvider membaca isi foto KTP untuk membantu mengisi formulir. Hasilnya bukan bukti bahwa dokumennya asli.
type OCRProvider interface {
	ReadKTP(ctx context.Context, photo []byte) (models.KTPData, error)
}

const (
	ocrTimeout = 20 * time.Second
	ocrPerHour = 20
)

// NewOCRProvider: "http" mengirim foto ke ocr-service atau layanan pihak ketiga. Selain itu OCR mati (nil).
func NewOCRProvider(kind, url, key string) OCRProvider {
	switch kind {
	case "http":
		if url != "" {
			return httpOCR{url, key, &http.Client{Timeout: ocrTimeout}}
		}
		slog.Warn("KYC_OCR_URL kosong, OCR KTP dimatikan")
	}
	return nil
}

// ReadKTP membaca foto KTP yang sudah diupload user itu sendiri. Kolom yang tidak terbaca dikembalikan kosong.
func (s *Identity) ReadKTP(ctx context.Context, userID, name string) (models.KTPData, error) {
	if _, err := s.kycUser(ctx, userID); err != nil {
		return models.KTPData{}, err
	}
	if m := kycNameRe.FindStringSubmatch(name); m == nil || m[1] != userID {
		return models.KTPData{}, ErrKYCFile
	}
	if s.cfg.OCR == nil || !s.ocrUses.take(userID) {
		return models.KTPData{}, nil // Formulirnya tetap bisa diisi sendiri.
	}
	file, err := s.cfg.Files.Open(ctx, name)
	if err != nil {
		return models.KTPData{}, ErrKYCFile
	}
	defer file.Close()
	photo, err := io.ReadAll(io.LimitReader(file, MaxKYCBytes))
	if err != nil {
		return models.KTPData{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, ocrTimeout)
	defer cancel()
	data, err := s.cfg.OCR.ReadKTP(ctx, photo)
	if err != nil {
		// Teks hasil bacaan tidak pernah dicatat: isinya data pribadi.
		slog.Warn("OCR KTP gagal", "err", err)
		return models.KTPData{}, nil
	}
	return data.Clean(), nil
}

// httpOCR adalah sambungan ke layanan pihak ketiga (atau adapter di depannya): POST multipart "image", balasannya
// {"id_number","name","address"}. Format layanan tertentu diterjemahkan di adapter itu.
type httpOCR struct {
	url, key string
	client   *http.Client
}

func (h httpOCR) ReadKTP(ctx context.Context, photo []byte) (data models.KTPData, err error) {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("image", "ktp")
	if err != nil {
		return data, err
	}
	if _, err = part.Write(photo); err != nil {
		return data, err
	}
	if err = form.Close(); err != nil {
		return data, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, h.url, &body)
	if err != nil {
		return data, err
	}
	req.Header.Set("Content-Type", form.FormDataContentType())
	if h.key != "" {
		req.Header.Set("Authorization", "Bearer "+h.key)
	}
	res, err := h.client.Do(req)
	if err != nil {
		return data, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return data, fmt.Errorf("layanan OCR membalas %d", res.StatusCode)
	}
	return data, json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&data)
}

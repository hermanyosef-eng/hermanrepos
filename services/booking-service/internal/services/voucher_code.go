package services

import (
	"context"
	"crypto/rand"
	"errors"

	"lockinspace/booking-service/internal/models"
	"lockinspace/booking-service/internal/repository"
)

// CodeCheck adalah jawaban pengecekan kode voucher di formulir.
type CodeCheck struct {
	Code      string `json:"code"`
	Available bool   `json:"available"`
}

// CheckCode memeriksa apakah kode masih bisa dipakai. Kode kosong berarti minta dibuatkan yang belum dipakai.
// Keputusan akhirnya tetap di kolom UNIQUE saat voucher disimpan.
func (s *Bookings) CheckCode(ctx context.Context, code string) (CodeCheck, error) {
	code = models.CleanCode(code)
	generate := code == ""
	for range 5 {
		if generate {
			code = rand.Text()[:8] // huruf A-Z dan angka 2-7: tidak ada 0 atau 1 yang tertukar dengan O dan I
		}
		_, err := s.repo.VoucherByCode(ctx, code)
		if errors.Is(err, repository.ErrVoucherNotFound) {
			return CodeCheck{code, true}, nil
		}
		if err != nil || !generate {
			return CodeCheck{code, false}, err
		}
	}
	return CodeCheck{}, errors.New("tidak menemukan kode voucher yang kosong")
}

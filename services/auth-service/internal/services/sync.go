package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"lockinspace/auth-service/internal/middleware"
)

var (
	ErrSync    = errors.New("service lain belum menerima perubahan")
	syncClient = &http.Client{Timeout: 5 * time.Second}
)

// syncStatus meneruskan status akun: space-service menyembunyikan space milik akun nonaktif, dan
// booking-service mengalihkan pembatalan yang menunggu jawabannya ke admin. Keduanya aman diulang.
func (a *Auth) syncStatus(ctx context.Context, userID string, active bool) error {
	body, err := json.Marshal(map[string]bool{"is_active": active})
	if err != nil {
		return err
	}
	for _, base := range []string{a.cfg.SpaceServiceURL, a.cfg.BookingServiceURL} {
		req, err := http.NewRequestWithContext(ctx, http.MethodPut, base+"/internal/users/"+userID+"/status", bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(middleware.InternalHeader, middleware.InternalToken(a.cfg.JWTSecret))
		res, err := syncClient.Do(req)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrSync, err)
		}
		_ = res.Body.Close()
		if res.StatusCode != http.StatusOK {
			return fmt.Errorf("%w: %s membalas %s", ErrSync, req.URL.Host, res.Status)
		}
	}
	return nil
}

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

const sessionTTL = 10 * time.Second

// sessions menanyakan ke auth-service apakah token masih berlaku untuk akunnya (masih aktif, role dan
// password belum berubah). Jawaban "berlaku" diingat selama sessionTTL supaya tidak bertanya di setiap request.
type sessions struct {
	url    string
	client *http.Client
	mu     sync.Mutex
	valid  map[string]time.Time
}

func newSessions(authURL string) *sessions {
	return &sessions{
		url: strings.TrimRight(authURL, "/") + "/internal/session", client: &http.Client{Timeout: 3 * time.Second},
		valid: map[string]time.Time{},
	}
}

// check juga mengembalikan code. Untuk sesi aktif: alasan co_admin belum boleh memakai area admin. Untuk sesi yang ditolak:
// kode error dari auth-service. Jawaban dengan gate tidak diingat, supaya aksesnya langsung terbuka setelah password diganti
// atau KYC dikirim. remember false untuk sesi admin, supaya sesi yang digantikan login lain langsung ditolak.
func (s *sessions) check(ctx context.Context, token string, remember bool) (active bool, code string, err error) {
	now := time.Now()
	s.mu.Lock()
	until := s.valid[token]
	s.mu.Unlock()
	if remember && now.Before(until) {
		return true, "", nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.url, nil)
	if err != nil {
		return false, "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := s.client.Do(req)
	if err != nil {
		return false, "", err
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusNoContent:
	case http.StatusUnauthorized:
		var body struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		_ = json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&body) // Tanpa kode dianggap token tidak berlaku.
		return false, body.Error.Code, nil
	default:
		return false, "", fmt.Errorf("auth-service membalas %s", res.Status)
	}
	if code = res.Header.Get("X-Admin-Gate"); code != "" || !remember {
		return true, code, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.valid) >= 10_000 { // Batas memori; isinya cukup ditanyakan ulang.
		clear(s.valid)
	}
	s.valid[token] = now.Add(sessionTTL)
	return true, "", nil
}

// forget dipanggil setelah logout, supaya token yang dicabut langsung ditolak tanpa menunggu sessionTTL.
func (s *sessions) forget(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.valid, token)
}

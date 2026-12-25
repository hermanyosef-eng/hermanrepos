package main

import (
	"context"
	"fmt"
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

func (s *sessions) active(ctx context.Context, token string) (bool, error) {
	now := time.Now()
	s.mu.Lock()
	until := s.valid[token]
	s.mu.Unlock()
	if now.Before(until) {
		return true, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.url, nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := s.client.Do(req)
	if err != nil {
		return false, err
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusNoContent:
	case http.StatusUnauthorized:
		return false, nil
	default:
		return false, fmt.Errorf("auth-service membalas %s", res.Status)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.valid) >= 10_000 { // Batas memori; isinya cukup ditanyakan ulang.
		clear(s.valid)
	}
	s.valid[token] = now.Add(sessionTTL)
	return true, nil
}

// forget dipanggil setelah logout, supaya token yang dicabut langsung ditolak tanpa menunggu sessionTTL.
func (s *sessions) forget(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.valid, token)
}

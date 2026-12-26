package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"lockinspace/booking-service/internal/middleware"
	"lockinspace/booking-service/internal/models"
)

var (
	ErrSpaceNotFound = errors.New("space tidak ditemukan")
	ErrSpaceInactive = errors.New("space sedang tidak aktif")
	httpClient       = &http.Client{Timeout: 5 * time.Second}
)

// call mengirim request dan membuka envelope {"data": ...} ke out.
func call(req *http.Request, out any) (int, error) {
	res, err := httpClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return res.StatusCode, fmt.Errorf("%s membalas %s", req.URL.Host, res.Status)
	}
	return res.StatusCode, json.NewDecoder(res.Body).Decode(&struct {
		Data any `json:"data"`
	}{out})
}

func (s *Bookings) fetchSpace(ctx context.Context, id string) (models.SpaceRules, error) {
	var rules models.SpaceRules
	status, err := s.get(ctx, s.cfg.SpaceServiceURL+"/internal/spaces/"+id, &rules)
	if status == http.StatusNotFound {
		return rules, ErrSpaceNotFound
	}
	if err == nil && !rules.IsAvailable {
		return rules, ErrSpaceInactive
	}
	return rules, err
}

func (s *Bookings) get(ctx context.Context, url string, out any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set(middleware.InternalHeader, middleware.InternalToken(s.cfg.JWTSecret))
	return call(req, out)
}

func (s *Bookings) spacesByOwner(ctx context.Context, ownerID string) ([]models.SpaceSummary, error) {
	var list []models.SpaceSummary
	_, err := s.get(ctx, s.cfg.SpaceServiceURL+"/internal/space-summaries?owner_id="+ownerID, &list)
	return list, err
}

func (s *Bookings) spacesByID(ctx context.Context, ids []string) (map[string]models.SpaceSummary, error) {
	out := map[string]models.SpaceSummary{}
	if len(ids) == 0 {
		return out, nil
	}
	var list []models.SpaceSummary
	_, err := s.get(ctx, s.cfg.SpaceServiceURL+"/internal/space-summaries?ids="+joinIDs(ids), &list)
	for _, sp := range list {
		out[sp.ID] = sp
	}
	return out, err
}

// users mengambil nama dan status akun dari auth-service. ID kosong dilewati.
func (s *Bookings) users(ctx context.Context, ids ...string) (map[string]models.UserInfo, error) {
	out := map[string]models.UserInfo{}
	joined := joinIDs(ids)
	if joined == "" {
		return out, nil
	}
	var list []models.UserInfo
	_, err := s.get(ctx, s.cfg.AuthServiceURL+"/internal/users?ids="+joined, &list)
	for _, u := range list {
		out[u.ID] = u
	}
	return out, err
}

func joinIDs(ids []string) string {
	ids = slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return id == "" })
	slices.Sort(ids)
	return strings.Join(slices.Compact(ids), ",")
}

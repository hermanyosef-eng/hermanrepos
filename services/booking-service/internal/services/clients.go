package services

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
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

const SignatureHeader = "X-Webhook-Signature"

var (
	ErrSpaceNotFound = errors.New("space tidak ditemukan")
	ErrSpaceInactive = errors.New("space sedang tidak aktif")
	httpClient       = &http.Client{Timeout: 5 * time.Second}
)

// Sign menghasilkan HMAC-SHA256 dari body, dipakai dua arah dengan payment gateway.
func Sign(secret string, body []byte) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write(body)
	return hex.EncodeToString(m.Sum(nil))
}

func VerifySignature(secret string, body []byte, signature string) bool {
	return hmac.Equal([]byte(Sign(secret, body)), []byte(signature))
}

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

func (s *Bookings) createCharge(ctx context.Context, b models.Booking) (ref, path string, err error) {
	body, err := json.Marshal(map[string]any{
		"booking_id": b.ID, "amount": b.TotalPrice, "currency": b.Currency,
		"description": fmt.Sprintf("%s, %d jam", b.SpaceTitle, b.DurationHours),
		"return_url":  s.cfg.PublicAppURL + "/my-bookings",
	})
	if err != nil {
		return "", "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.PaymentURL+"/api/v1/charges", bytes.NewReader(body))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(SignatureHeader, Sign(s.cfg.WebhookSecret, body))
	var out struct {
		PaymentRef   string `json:"payment_ref"`
		CheckoutPath string `json:"checkout_path"`
	}
	if _, err = call(req, &out); err == nil && out.PaymentRef == "" {
		err = errors.New("payment gateway tidak mengembalikan payment_ref")
	}
	return out.PaymentRef, out.CheckoutPath, err
}

package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"lockinspace/inbox-service/internal/middleware"
	"lockinspace/inbox-service/internal/models"
	"lockinspace/inbox-service/internal/repository"
)

var syncClient = &http.Client{Timeout: 5 * time.Second}

// SpaceClient mengambil data space dari space-service.
type SpaceClient struct{ baseURL, token string }

func NewSpaceClient(baseURL, token string) *SpaceClient { return &SpaceClient{baseURL, token} }

func (c *SpaceClient) Space(ctx context.Context, id string) (Space, error) {
	var out struct {
		Data Space `json:"data"`
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/internal/spaces/"+id, nil)
	if err != nil {
		return out.Data, err
	}
	req.Header.Set(middleware.InternalHeader, c.token)
	res, err := syncClient.Do(req)
	if err != nil {
		return out.Data, err
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
		return out.Data, json.NewDecoder(res.Body).Decode(&out)
	case http.StatusNotFound:
		return out.Data, ErrSpaceNotFound
	}
	return out.Data, fmt.Errorf("space-service membalas %s", res.Status)
}

// BookingClient menanyakan status booking ke booking-service.
type BookingClient struct{ baseURL, token string }

func NewBookingClient(baseURL, token string) *BookingClient { return &BookingClient{baseURL, token} }

func (c *BookingClient) ContactOpen(ctx context.Context, customerID, ownerID string) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/internal/users/"+customerID+"/contact-access?owner_id="+ownerID, nil)
	if err != nil {
		return false, err
	}
	req.Header.Set(middleware.InternalHeader, c.token)
	res, err := syncClient.Do(req)
	if err != nil {
		return false, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return false, fmt.Errorf("booking-service membalas %s", res.Status)
	}
	var out struct {
		Data bool `json:"data"`
	}
	err = json.NewDecoder(res.Body).Decode(&out)
	return out.Data, err
}

// AuthClient mengambil data akun dan aturan yang disimpan auth-service.
type AuthClient struct{ baseURL, token string }

func NewAuthClient(baseURL, token string) *AuthClient { return &AuthClient{baseURL, token} }

// call mengisi out dengan field data dari jawaban auth-service.
func (c *AuthClient) call(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		raw, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set(middleware.InternalHeader, c.token)
	req.Header.Set("Content-Type", "application/json")
	res, err := syncClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return repository.ErrNotFound
	}
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("auth-service membalas %s", res.Status)
	}
	return json.NewDecoder(res.Body).Decode(&struct {
		Data any `json:"data"`
	}{out})
}

// Lookup mengambil akun berdasarkan ID. ID yang tidak dikenal tidak ikut di hasilnya.
func (c *AuthClient) Lookup(ctx context.Context, ids []string) (map[string]models.User, error) {
	out := map[string]models.User{}
	if len(ids) == 0 {
		return out, nil
	}
	var list []models.User
	if err := c.call(ctx, http.MethodPost, "/internal/people", map[string][]string{"ids": ids}, &list); err != nil {
		return nil, err
	}
	for _, u := range list {
		out[u.ID] = u
	}
	return out, nil
}

// Community menanyakan keanggotaan satu user di satu komunitas.
func (c *AuthClient) Community(ctx context.Context, id, userID string) (out models.CommunityRef, err error) {
	return out, c.call(ctx, http.MethodGet, "/internal/communities/"+id+"?user_id="+userID, nil, &out)
}

func (c *AuthClient) Webhook(ctx context.Context, communityID string) (out models.Webhook, err error) {
	return out, c.call(ctx, http.MethodGet, "/internal/communities/"+communityID+"/webhook", nil, &out)
}

func (c *AuthClient) ByID(ctx context.Context, id string) (models.User, error) {
	people, err := c.Lookup(ctx, []string{id})
	if err != nil {
		return models.User{}, err
	}
	u, ok := people[id]
	if !ok {
		return u, repository.ErrNotFound
	}
	return u, nil
}

func (c *AuthClient) ActiveAdmins(ctx context.Context) (list []models.User, err error) {
	return list, c.call(ctx, http.MethodGet, "/internal/admins", nil, &list)
}

// AdminGate mengembalikan alasan co_admin belum boleh memakai area admin, atau kosong.
func (c *AuthClient) AdminGate(ctx context.Context, id string) (code string, err error) {
	return code, c.call(ctx, http.MethodGet, "/internal/users/"+id+"/admin-gate", nil, &code)
}

// TalentGate membuka kontak di chat talent setelah job diterima.
type TalentGate struct{ Auth *AuthClient }

func (g TalentGate) ContactOpen(ctx context.Context, customerID, talentID string) (open bool, err error) {
	return open, g.Auth.call(ctx, http.MethodGet, "/internal/talent-contact?customer_id="+customerID+"&owner_id="+talentID, nil, &open)
}

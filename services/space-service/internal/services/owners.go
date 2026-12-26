package services

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"lockinspace/space-service/internal/middleware"
	"lockinspace/space-service/internal/models"
)

// Owners mengambil nama dan foto user dari auth-service.
type Owners struct {
	baseURL, token string
	client         *http.Client
}

func NewOwners(baseURL, token string) *Owners {
	return &Owners{baseURL, token, &http.Client{Timeout: 2 * time.Second}}
}

type userInfo struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	BusinessName string  `json:"business_name"`
	AvatarURL    *string `json:"avatar_url"`
	Country      string  `json:"registered_country"`
}

// Get mengembalikan nil kalau auth-service tidak menjawab: detail space tetap berguna tanpa kartu pemilik.
func (o *Owners) Get(ctx context.Context, id string) *models.Owner {
	users, err := o.fetch(ctx, id)
	if err == nil && len(users) == 0 {
		err = fmt.Errorf("akun tidak ada")
	}
	if err != nil {
		slog.Warn("data pemilik space tidak bisa dimuat", "owner_id", id, "err", err)
		return nil
	}
	return &models.Owner{Name: cmp.Or(users[0].BusinessName, users[0].Name), AvatarURL: users[0].AvatarURL}
}

// Country mengembalikan negara tempat akun terdaftar, atau kosong kalau belum dipilih.
func (o *Owners) Country(ctx context.Context, id string) (string, error) {
	users, err := o.fetch(ctx, id)
	if err == nil && len(users) == 0 {
		err = fmt.Errorf("akun tidak ada")
	}
	if err != nil {
		return "", err
	}
	return users[0].Country, nil
}

// Names memetakan ID user ke nama orangnya. Hasilnya kosong kalau auth-service tidak menjawab.
func (o *Owners) Names(ctx context.Context, ids []string) map[string]string {
	out := map[string]string{}
	if len(ids) == 0 {
		return out
	}
	users, err := o.fetch(ctx, ids...)
	if err != nil {
		slog.Warn("nama user tidak bisa dimuat", "err", err)
	}
	for _, u := range users {
		out[u.ID] = u.Name
	}
	return out
}

func (o *Owners) fetch(ctx context.Context, ids ...string) ([]userInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, o.baseURL+"/internal/users?ids="+url.QueryEscape(strings.Join(ids, ",")), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set(middleware.InternalHeader, o.token)
	res, err := o.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("auth-service membalas %s", res.Status)
	}
	var body struct {
		Data []userInfo `json:"data"`
	}
	err = json.NewDecoder(res.Body).Decode(&body)
	return body.Data, err
}

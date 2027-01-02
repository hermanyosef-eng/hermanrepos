package services

import (
	"bytes"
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
	inboxURL       string // tujuan kabar space diturunkan
	client         *http.Client
}

func NewOwners(baseURL, token string) *Owners {
	return &Owners{baseURL: baseURL, token: token, inboxURL: baseURL, client: &http.Client{Timeout: 2 * time.Second}}
}

// UseInbox memasang alamat inbox-service.
func (o *Owners) UseInbox(url string) { o.inboxURL = url }

type userInfo struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"` // nama asli, hanya untuk halaman admin
	PublicName string  `json:"public_name"`
	HostName   string  `json:"host_name"`
	AvatarURL  *string `json:"public_avatar_url"`
	Country    string  `json:"registered_country"`
	KYC        bool    `json:"kyc_verified"`
}

// Get mengisi nama host dengan urutan: nama khusus space itu, nama host di akun pemiliknya, lalu nama bawaan dari auth-service.
// Hasilnya nil kalau auth-service tidak menjawab: detail space tetap berguna tanpa kartu pemilik.
func (o *Owners) Get(ctx context.Context, id, host string) *models.Owner {
	users, err := o.fetch(ctx, id)
	if err == nil && len(users) == 0 {
		err = fmt.Errorf("akun tidak ada")
	}
	if err != nil {
		slog.Warn("data pemilik space tidak bisa dimuat", "owner_id", id, "err", err)
		return nil
	}
	return &models.Owner{Name: cmp.Or(host, users[0].HostName), AvatarURL: users[0].AvatarURL}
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

// Names memetakan ID user ke nama aslinya. Hanya untuk halaman admin.
// KYCVerified menjawab apakah identitas pemilik sudah disetujui admin.
func (o *Owners) KYCVerified(ctx context.Context, id string) (bool, error) {
	users, err := o.fetch(ctx, id)
	if err != nil {
		return false, err
	}
	return len(users) > 0 && users[0].KYC, nil
}

func (o *Owners) Names(ctx context.Context, ids []string) map[string]string {
	return o.names(ctx, ids, func(u userInfo) string { return u.Name })
}

// PublicNames memetakan ID user ke nama yang boleh dilihat publik.
func (o *Owners) PublicNames(ctx context.Context, ids []string) map[string]string {
	return o.names(ctx, ids, func(u userInfo) string { return u.PublicName })
}

// names kosong kalau auth-service tidak menjawab.
func (o *Owners) names(ctx context.Context, ids []string, pick func(userInfo) string) map[string]string {
	out := map[string]string{}
	if len(ids) == 0 {
		return out
	}
	users, err := o.fetch(ctx, ids...)
	if err != nil {
		slog.Warn("nama user tidak bisa dimuat", "err", err)
	}
	for _, u := range users {
		out[u.ID] = pick(u)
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

// TakenDown mengabari pemilik lewat inbox-service. Kalau gagal, alasannya tetap terbaca di halaman Spaces saya.
func (o *Owners) TakenDown(ctx context.Context, ownerID, title, reason string) {
	body, err := json.Marshal(map[string]string{"owner_id": ownerID, "space_title": title, "reason": reason})
	if err != nil {
		slog.Error("kabar space diturunkan gagal", "err", err)
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.inboxURL+"/internal/space-takedowns", bytes.NewReader(body))
	if err == nil {
		req.Header.Set(middleware.InternalHeader, o.token)
		req.Header.Set("Content-Type", "application/json")
		var res *http.Response
		if res, err = o.client.Do(req); err == nil {
			_ = res.Body.Close()
			if res.StatusCode != http.StatusOK {
				err = fmt.Errorf("inbox-service membalas %s", res.Status)
			}
		}
	}
	if err != nil {
		slog.Error("pemilik space belum dikabari", "owner_id", ownerID, "err", err)
	}
}

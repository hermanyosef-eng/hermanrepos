package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"lockinspace/auth-service/internal/events"
	"lockinspace/auth-service/internal/middleware"
	"lockinspace/auth-service/internal/models"
)

// UserReader adalah bagian Store yang dibutuhkan talent dan komunitas.
type UserReader interface {
	ByID(ctx context.Context, id string) (models.User, error)
	ActiveAdmins(ctx context.Context) ([]models.User, error)
}

// Publisher mengirim event ke RabbitMQ. Implementasinya events.Client.
type Publisher interface {
	Publish(ctx context.Context, eventType string, data any) error
}

// shorten memotong isi pesan untuk cuplikan notifikasi.
func shorten(s string) string {
	const limit = 120
	if r := []rune(s); len(r) > limit {
		return string(r[:limit]) + "…"
	}
	return s
}

// InboxClient menghubungkan talent dan komunitas ke chat dan notifikasi di inbox-service.
type InboxClient struct {
	baseURL, token string
	bus            Publisher
}

func NewInboxClient(baseURL, token string, bus Publisher) *InboxClient {
	return &InboxClient{baseURL, token, bus}
}

// SaveNotifications lewat RabbitMQ, jadi notifikasinya menunggu kalau inbox-service sedang mati.
func (c *InboxClient) SaveNotifications(ctx context.Context, _ string, list []models.Notification) error {
	var in events.InApp
	for _, n := range list {
		in.Items = append(in.Items, events.InAppItem{UserID: n.UserID, Type: n.Type, Title: n.Title, Body: n.Body, LinkURL: n.LinkURL})
	}
	return c.bus.Publish(ctx, events.NotificationInApp, in)
}

func (c *InboxClient) OpenTalentConversation(ctx context.Context, conv models.Conversation) (out models.Conversation, err error) {
	raw, err := json.Marshal(struct {
		models.Conversation
		Host string `json:"host_display_name"`
	}{conv, conv.HostDisplayName})
	if err != nil {
		return out, err
	}
	var res struct {
		Data models.Conversation `json:"data"`
	}
	err = internalCall(ctx, c.token, http.MethodPost, c.baseURL+"/internal/talent-conversations", bytes.NewReader(raw), &res)
	return res.Data, err
}

// internalCall memanggil endpoint /internal service lain. out boleh nil.
func internalCall(ctx context.Context, token, method, url string, body io.Reader, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return err
	}
	req.Header.Set(middleware.InternalHeader, token)
	req.Header.Set("Content-Type", "application/json")
	res, err := syncClient.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrSync, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: %s membalas %s", ErrSync, req.URL.Host, res.Status)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(res.Body).Decode(out)
}

// JoinRequested lewat RabbitMQ, jadi grup inbox dan webhook menyusul kalau inbox-service sedang mati.
func (c *InboxClient) JoinRequested(ctx context.Context, in events.CommunityJoin) error {
	return c.bus.Publish(ctx, events.CommunityJoinRequested, in)
}

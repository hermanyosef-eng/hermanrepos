package services

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"lockinspace/inbox-service/internal/models"
)

// Alert adalah satu kabar yang diteruskan ke Discord atau Slack.
type Alert struct{ Title, Text, Link string }

func JoinAlert(community, user, message, link string) Alert {
	text := user + " ingin bergabung."
	if message != "" {
		text += "\n\n" + message
	}
	return Alert{"Permintaan bergabung: " + community, text, link}
}

// WebhookSender mengirim kabar ke webhook komunitas. Implementasinya Webhooks.
type WebhookSender interface{ Send(models.Webhook, Alert) }

type Webhooks struct{ client *http.Client }

func NewWebhooks() Webhooks {
	// Redirect tidak diikuti: tujuan harus tetap host yang diizinkan.
	return Webhooks{&http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

// Payload menyusun isi request. Mention dimatikan supaya pesan pelamar tidak bisa memanggil seluruh channel.
func Payload(platform string, a Alert) any {
	switch platform {
	case "DISCORD":
		return map[string]any{"content": "**" + a.Title + "**\n" + a.Text + "\n" + a.Link, "allowed_mentions": map[string]any{"parse": []string{}}}
	case "SLACK":
		escape := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace
		return map[string]any{"text": "*" + escape(a.Title) + "*\n" + escape(a.Text) + "\n" + a.Link}
	}
	return nil
}

// allowed memeriksa ulang host, berjaga kalau isi database diubah di luar API.
func allowed(platform, raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil {
		return false
	}
	switch platform {
	case "DISCORD":
		return u.Host == "discord.com" || u.Host == "discordapp.com"
	case "SLACK":
		return u.Host == "hooks.slack.com"
	}
	return false
}

// Send tidak mengulang: kabarnya tetap ada di grup inbox dan notifikasi. Alamat webhook adalah rahasia, jadi tidak pernah dicatat.
func (w Webhooks) Send(hook models.Webhook, a Alert) {
	if !allowed(hook.Platform, hook.URL) {
		return
	}
	raw, err := json.Marshal(Payload(hook.Platform, a))
	if err != nil {
		return
	}
	res, err := w.client.Post(hook.URL, "application/json", bytes.NewReader(raw))
	if err != nil {
		slog.Warn("webhook komunitas tidak bisa dihubungi", "platform", hook.Platform)
		return
	}
	defer res.Body.Close()
	if res.StatusCode >= http.StatusMultipleChoices {
		slog.Warn("webhook komunitas ditolak", "platform", hook.Platform, "status", res.StatusCode)
	}
}

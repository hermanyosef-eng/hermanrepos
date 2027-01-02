package services

import (
	"encoding/json"
	"strings"
	"testing"

	"lockinspace/inbox-service/internal/models"
)

func TestHakThreadKomunitas(t *testing.T) {
	member := models.CommunityRef{Member: true}
	leader := models.CommunityRef{Member: true, Leader: true}
	var outsider models.CommunityRef
	for _, c := range []struct {
		ref         models.CommunityRef
		kind        string
		sees, posts bool
	}{
		{outsider, models.ThreadGroup, false, false},
		{member, models.ThreadGroup, true, true},
		{member, models.ThreadAnnouncement, true, false},
		{member, models.ThreadJoinRequest, false, false},
		{leader, models.ThreadAnnouncement, true, true},
		{leader, models.ThreadJoinRequest, true, false},
	} {
		if c.ref.Sees(c.kind) != c.sees || c.ref.Posts(c.kind) != c.posts {
			t.Errorf("%+v %s: lihat %v tulis %v", c.ref, c.kind, c.ref.Sees(c.kind), c.ref.Posts(c.kind))
		}
	}
}

func TestPesanPelamarTidakBisaMention(t *testing.T) {
	a := JoinAlert("Lensa", "Ayu", "<!channel> @everyone", "https://example.test/community/lensa/manage")
	slack, _ := json.Marshal(Payload("SLACK", a))
	if strings.Contains(string(slack), "!channel>") || strings.Contains(string(slack), `\u003c!channel`) {
		t.Errorf("mention Slack lolos: %s", slack)
	}
	discord, _ := json.Marshal(Payload("DISCORD", a))
	if !strings.Contains(string(discord), `"parse":[]`) {
		t.Errorf("mention Discord tidak dimatikan: %s", discord)
	}
}

func TestWebhookHanyaHostResmi(t *testing.T) {
	for url, ok := range map[string]bool{
		"https://discord.com/api/webhooks/1/abc":       true,
		"http://discord.com/api/webhooks/1/abc":        false,
		"https://discord.com.evil.test/api/webhooks/1": false,
		"https://user@discord.com/api/webhooks/1":      false,
		"https://127.0.0.1/api/webhooks/1":             false,
	} {
		if allowed("DISCORD", url) != ok {
			t.Errorf("%s: harusnya %v", url, ok)
		}
	}
}

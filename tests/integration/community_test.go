//go:build integration

package integration

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type community struct {
	ID, Slug, Status, Role, Name string
	InviteCode                   string `json:"invite_code"`
	MemberCount                  int    `json:"member_count"`
	Reason                       string `json:"rejection_reason"`
}

func TestAlurKomunitasDariDraftSampaiTayang(t *testing.T) {
	admin, leader, friend, stranger := superadmin(t), register(t, "RENTER"), register(t, "RENTER"), register(t, "RENTER")
	input := map[string]any{"name": "Klub Foto " + leader.User.ID[:8], "description": "Kumpul rutin memotret kota setiap akhir pekan.", "city": "Jakarta",
		"category": "photography", "platform": "whatsapp", "invite_url": "https://chat.whatsapp.com/contoh"}

	call(t, http.StatusUnauthorized, http.MethodPost, "/communities", "", input)
	bad := map[string]any{"name": "Klub", "description": "Deskripsi yang cukup panjang.", "city": "Jakarta", "category": "photography", "platform": "whatsapp", "invite_url": "https://jahat.example.com/x"}
	call(t, http.StatusUnprocessableEntity, http.MethodPost, "/communities", leader.Token, bad)
	c := decode[community](t, call(t, http.StatusCreated, http.MethodPost, "/communities", leader.Token, input))
	assert.Equal(t, "DRAFT", c.Status)
	assert.Equal(t, "FOUNDER", c.Role)
	assert.Equal(t, 1, c.MemberCount)
	require.NotEmpty(t, c.InviteCode)
	call(t, http.StatusConflict, http.MethodPost, "/communities", friend.Token, input) // nama sudah dipakai

	// Sendirian belum boleh diajukan, dan belum terlihat publik.
	e := call(t, http.StatusBadRequest, http.MethodPost, "/communities/"+c.ID+"/submit", leader.Token, nil)
	assert.Equal(t, "COMMUNITY_TOO_SMALL", e.Error.Code)
	call(t, http.StatusNotFound, http.MethodGet, "/communities/"+c.Slug, "", nil)

	// Orang lain tidak bisa mengajukan atau mengundang; undangan menjawab sama untuk email apa pun.
	call(t, http.StatusNotFound, http.MethodPost, "/communities/"+c.ID+"/submit", stranger.Token, nil)
	call(t, http.StatusOK, http.MethodPost, "/communities/"+c.ID+"/invite-member", leader.Token, map[string]any{"email": friend.User.Email})
	call(t, http.StatusOK, http.MethodPost, "/communities/"+c.ID+"/invite-member", leader.Token, map[string]any{"email": "tidak-ada@example.com"})

	call(t, http.StatusNotFound, http.MethodPost, "/communities/join", friend.Token, map[string]any{"code": "salah"})
	joined := decode[community](t, call(t, http.StatusOK, http.MethodPost, "/communities/join", friend.Token, map[string]any{"code": c.InviteCode}))
	assert.Equal(t, "MEMBER", joined.Role)
	assert.Equal(t, 2, joined.MemberCount)
	assert.Empty(t, joined.InviteCode, "kode undangan hanya untuk leader")
	call(t, http.StatusForbidden, http.MethodPost, "/communities/"+c.ID+"/submit", friend.Token, nil)

	c = decode[community](t, call(t, http.StatusOK, http.MethodPost, "/communities/"+c.ID+"/submit", leader.Token, nil))
	assert.Equal(t, "PENDING_APPROVAL", c.Status)
	call(t, http.StatusConflict, http.MethodPut, "/communities/"+c.ID, leader.Token, input)
	call(t, http.StatusForbidden, http.MethodGet, "/admin/communities", leader.Token, nil)

	pending := get[[]struct {
		ID          string
		LeaderEmail string `json:"leader_email"`
		MemberCount int    `json:"member_count"`
	}](t, "/admin/communities?status=PENDING_APPROVAL", admin.Token)
	found := false
	for _, p := range pending {
		if p.ID == c.ID {
			found = true
			assert.Equal(t, leader.User.Email, p.LeaderEmail)
			assert.Equal(t, 2, p.MemberCount)
		}
	}
	require.True(t, found)

	call(t, http.StatusUnprocessableEntity, http.MethodPost, "/admin/communities/"+c.ID+"/reject", admin.Token, map[string]any{"rejection_reason": ""})
	call(t, http.StatusOK, http.MethodPost, "/admin/communities/"+c.ID+"/reject", admin.Token, map[string]any{"rejection_reason": "Deskripsi perlu dilengkapi"})
	mine := get[[]community](t, "/my-communities", leader.Token)
	require.Len(t, mine, 1)
	assert.Equal(t, "REJECTED", mine[0].Status)
	assert.Equal(t, "Deskripsi perlu dilengkapi", mine[0].Reason)

	// Diperbaiki, diajukan lagi, lalu disetujui.
	call(t, http.StatusOK, http.MethodPut, "/communities/"+c.ID, leader.Token, input)
	call(t, http.StatusOK, http.MethodPost, "/communities/"+c.ID+"/submit", leader.Token, nil)
	call(t, http.StatusOK, http.MethodPost, "/admin/communities/"+c.ID+"/approve", admin.Token, nil)
	call(t, http.StatusNotFound, http.MethodPost, "/admin/communities/"+c.ID+"/approve", admin.Token, nil)

	page := get[struct {
		Communities []community
		Cities      []string
	}](t, "/communities?city=jakarta&category=photography&q=klub+foto", "")
	require.NotEmpty(t, page.Communities)
	assert.Contains(t, page.Cities, "Jakarta")
	public := get[community](t, "/communities/"+c.Slug, "")
	assert.Equal(t, 2, public.MemberCount)
	assert.Empty(t, public.InviteCode)
}

// publicCommunity membuat komunitas yang sudah tayang dengan satu anggota lewat undangan.
func publicCommunity(t *testing.T) (founder, friend account, c community) {
	t.Helper()
	admin := superadmin(t)
	founder, friend = register(t, "RENTER"), register(t, "RENTER")
	c = decode[community](t, call(t, http.StatusCreated, http.MethodPost, "/communities", founder.Token, map[string]any{
		"name": "Klub Rajut " + founder.User.ID[:8], "description": "Kumpul rutin merajut dan berbagi pola.", "city": "Bandung", "category": "craft"}))
	call(t, http.StatusOK, http.MethodPost, "/communities/join", friend.Token, map[string]any{"code": c.InviteCode})
	call(t, http.StatusOK, http.MethodPost, "/communities/"+c.ID+"/submit", founder.Token, nil)
	call(t, http.StatusOK, http.MethodPost, "/admin/communities/"+c.ID+"/approve", admin.Token, nil)
	return founder, friend, c
}

type groupThread struct {
	ID, Type string
	CanPost  bool `json:"can_post"`
}

func TestPermintaanBergabungDanGrupInbox(t *testing.T) {
	founder, friend, c := publicCommunity(t)
	applicant := register(t, "RENTER")

	call(t, http.StatusUnauthorized, http.MethodPost, "/communities/"+c.Slug+"/join", "", map[string]any{"message": "halo"})
	call(t, http.StatusCreated, http.MethodPost, "/communities/"+c.Slug+"/join", applicant.Token, map[string]any{"message": "Saya baru belajar merajut."})
	e := call(t, http.StatusConflict, http.MethodPost, "/communities/"+c.Slug+"/join", applicant.Token, map[string]any{})
	assert.Equal(t, "REQUEST_PENDING", e.Error.Code)
	membership := get[struct{ Status string }](t, "/communities/"+c.Slug+"/membership", applicant.Token)
	assert.Equal(t, "PENDING", membership.Status)
	call(t, http.StatusNotFound, http.MethodGet, "/inbox/communities/"+c.ID+"/threads", applicant.Token, nil)

	// Hanya pendiri dan leader yang melihat dan memutuskan.
	call(t, http.StatusForbidden, http.MethodGet, "/communities/"+c.ID+"/requests", friend.Token, nil)
	call(t, http.StatusNotFound, http.MethodGet, "/communities/"+c.ID+"/requests", applicant.Token, nil)
	requests := get[[]struct {
		UserID  string `json:"user_id"`
		Message string `json:"join_message"`
	}](t, "/communities/"+c.ID+"/requests", founder.Token)
	require.Len(t, requests, 1)
	assert.Equal(t, applicant.User.ID, requests[0].UserID)
	assert.Equal(t, "Saya baru belajar merajut.", requests[0].Message)
	call(t, http.StatusOK, http.MethodPost, "/communities/"+c.ID+"/requests/"+applicant.User.ID+"/approve", founder.Token, nil)
	call(t, http.StatusNotFound, http.MethodPost, "/communities/"+c.ID+"/requests/"+applicant.User.ID+"/reject", founder.Token, nil)
	assert.Equal(t, 3, get[community](t, "/communities/"+c.Slug, "").MemberCount)

	// Permintaan sampai ke thread khusus leader lewat antrean.
	var threads []groupThread
	require.Eventually(t, func() bool {
		threads = get[[]groupThread](t, "/inbox/communities/"+c.ID+"/threads", founder.Token)
		return len(threads) == 3
	}, 15*time.Second, 300*time.Millisecond)
	member := get[[]groupThread](t, "/inbox/communities/"+c.ID+"/threads", applicant.Token)
	require.Len(t, member, 2)
	for _, th := range member {
		status := http.StatusCreated
		if th.Type == "ANNOUNCEMENT" {
			status = http.StatusForbidden
		}
		assert.Equal(t, status == http.StatusCreated, th.CanPost)
		call(t, status, http.MethodPost, "/inbox/threads/"+th.ID+"/messages", applicant.Token, map[string]any{"body": "Halo semua"})
	}
	for _, th := range threads {
		if th.Type == "JOIN_REQUEST" {
			call(t, http.StatusNotFound, http.MethodGet, "/inbox/threads/"+th.ID+"/messages", applicant.Token, nil)
		}
	}
	call(t, http.StatusNotFound, http.MethodGet, "/inbox/threads/"+member[0].ID+"/messages", register(t, "RENTER").Token, nil)

	// Leader baru boleh memutuskan; webhook hanya menerima alamat resmi dan tidak pernah dikirim balik utuh.
	call(t, http.StatusForbidden, http.MethodPost, "/communities/"+c.ID+"/leaders", friend.Token, map[string]any{"user_id": applicant.User.ID})
	call(t, http.StatusOK, http.MethodPost, "/communities/"+c.ID+"/leaders", founder.Token, map[string]any{"user_id": friend.User.ID})
	call(t, http.StatusOK, http.MethodGet, "/communities/"+c.ID+"/requests", friend.Token, nil)
	call(t, http.StatusUnprocessableEntity, http.MethodPut, "/communities/"+c.ID+"/integrations", friend.Token,
		map[string]any{"webhook_platform": "DISCORD", "external_webhook_url": "https://127.0.0.1/api/webhooks/1/x"})
	saved := get[struct {
		URL string `json:"external_webhook_url"`
	}](t, "/communities/"+c.ID+"/integrations", friend.Token)
	assert.Empty(t, saved.URL)
	body := call(t, http.StatusOK, http.MethodPut, "/communities/"+c.ID+"/integrations", friend.Token,
		map[string]any{"webhook_platform": "SLACK", "external_webhook_url": "https://hooks.slack.com/services/T000/B000/rahasiaSekali", "channel_url": "https://join.slack.com/t/contoh"})
	assert.NotContains(t, string(body.Data), "rahasiaSekali")
	public := call(t, http.StatusOK, http.MethodGet, "/communities/"+c.Slug, "", nil)
	assert.NotContains(t, string(public.Data), "hooks.slack.com")
}

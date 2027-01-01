//go:build integration

package integration

import (
	"net/http"
	"testing"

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
	assert.Equal(t, "LEADER", c.Role)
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

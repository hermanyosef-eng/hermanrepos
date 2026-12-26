//go:build integration

package integration

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type hosted struct {
	Host  string `json:"host_display_name"`
	Owner struct {
		Name      string  `json:"name"`
		AvatarURL *string `json:"avatar_url"`
	} `json:"owner"`
}

// private memastikan jawaban publik tidak memuat nama asli maupun kontak akun itu.
func private(t *testing.T, path, token string, who account) {
	t.Helper()
	raw := string(call(t, http.StatusOK, http.MethodGet, path, token, nil).Data)
	for _, secret := range []string{who.User.FullName, who.User.Email, "full_name", `"email"`, `"phone"`} {
		assert.NotContains(t, raw, secret, path)
	}
}

func TestNamaAliasPublik(t *testing.T) {
	owner, customer, admin := verifiedOwner(t), register(t, "RENTER"), superadmin(t)
	s := newSpace(t, owner, 0)
	host := func(slug string) string { return get[hosted](t, "/spaces/"+slug, "").Owner.Name }
	assert.Equal(t, "Toko PROVIDER", host(s.Slug), "nama toko dari pendaftaran")
	call(t, http.StatusOK, http.MethodPatch, "/profile", owner.Token, map[string]string{"owner_display_name": ""})
	assert.Equal(t, "Host LockinSpace", host(s.Slug), "belum ada nama toko, dan nama aslinya tidak dipakai")

	// Identitas owner sudah terverifikasi: alias bebas diganti, nama asli tidak.
	assert.Equal(t, "NAME_LOCKED", call(t, http.StatusForbidden, http.MethodPatch, "/profile", owner.Token, map[string]string{"name": "Orang Lain"}).code())
	call(t, http.StatusOK, http.MethodPatch, "/profile", owner.Token, map[string]string{"owner_display_name": "Studio Senja"})
	assert.Equal(t, "Studio Senja", host(s.Slug))
	call(t, http.StatusOK, http.MethodPatch, "/profile", customer.Token, map[string]string{"display_name": "Andi Drum"})

	chat := func(slugID string) {
		t.Helper()
		c := decode[conversation](t, call(t, http.StatusOK, http.MethodPost, "/conversations", customer.Token, map[string]string{"space_id": slugID}))
		call(t, http.StatusCreated, http.MethodPost, "/conversations/"+c.ID+"/messages", customer.Token, map[string]string{"body": "Halo"})
	}
	chat(s.ID)
	assert.Equal(t, "Studio Senja", get[[]conversation](t, "/conversations", customer.Token)[0].OtherName)
	assert.Equal(t, "Andi Drum", get[[]conversation](t, "/conversations", owner.Token)[0].OtherName)

	// Nama khusus space mengalahkan nama di akun, dan bisa dikosongkan lagi.
	call(t, http.StatusOK, http.MethodPatch, "/spaces/"+s.ID, owner.Token, map[string]string{"host_display_name": "Rooftop Kemang"})
	assert.Equal(t, "Rooftop Kemang", host(s.Slug))
	chat(s.ID)
	assert.Equal(t, "Rooftop Kemang", get[[]conversation](t, "/conversations", customer.Token)[0].OtherName)
	call(t, http.StatusOK, http.MethodPatch, "/spaces/"+s.ID, owner.Token, map[string]string{"host_display_name": ""})
	assert.Equal(t, "Studio Senja", host(s.Slug))
	call(t, http.StatusUnprocessableEntity, http.MethodPatch, "/spaces/"+s.ID, owner.Token, map[string]string{"host_display_name": "LockinSpace Official"})

	// Space milik admin: nama, email, dan fotonya tidak pernah terlihat.
	official := newSpace(t, admin, 0)
	got := get[hosted](t, "/spaces/"+official.Slug, "")
	assert.Equal(t, "LockinSpace Official", got.Owner.Name)
	assert.Nil(t, got.Owner.AvatarURL)
	call(t, http.StatusOK, http.MethodPatch, "/profile", admin.Token, map[string]string{"owner_display_name": "LockinSpace Studio"})
	assert.Equal(t, "LockinSpace Studio", host(official.Slug), "admin boleh memakai nama brand sendiri")
	call(t, http.StatusOK, http.MethodPatch, "/profile", admin.Token, map[string]string{"owner_display_name": ""})
	chat(official.ID)
	assert.Equal(t, "LockinSpace Official", get[[]conversation](t, "/conversations", customer.Token)[0].OtherName)

	for _, who := range []account{owner, admin} {
		for _, path := range []string{"/spaces", "/spaces/" + s.Slug, "/spaces/" + official.Slug, "/spaces/" + s.ID + "/reviews"} {
			private(t, path, "", who)
		}
		private(t, "/conversations", customer.Token, who)
	}
	private(t, "/conversations", owner.Token, customer)

	// Pemilik booking dan admin tetap melihat nama asli.
	confirmedBooking(t, customer, s, 9, 10)
	users := get[[]struct{ ID, Name string }](t, "/admin/users", admin.Token)
	require.Contains(t, users, struct{ ID, Name string }{customer.User.ID, "RENTER Uji"})
}

// Mendaftar sebagai space owner membuat satu akun yang juga bisa booking, dengan nama asli dan nama toko terpisah.
func TestDaftarSpaceOwner(t *testing.T) {
	owner, other := register(t, "PROVIDER"), register(t, "PROVIDER")
	me := get[struct {
		Name         string `json:"name"`
		Role         string `json:"role"`
		IsSpaceowner bool   `json:"is_spaceowner"`
		OwnerName    string `json:"owner_display_name"`
	}](t, "/users/me", owner.Token)
	assert.Equal(t, "PROVIDER Uji", me.Name)
	assert.Equal(t, "Toko PROVIDER", me.OwnerName)
	assert.Equal(t, "customer", me.Role)
	assert.True(t, me.IsSpaceowner)
	confirmedBooking(t, owner, newSpace(t, other, 0), 9, 10)
}

// Alias pribadi dan nama toko tidak saling mengubah, dan alias admin dipakai saat menjawab tiket.
func TestAliasDanNamaTokoTerpisah(t *testing.T) {
	type names struct {
		Name    string  `json:"name"`
		Display *string `json:"display_name"`
		Owner   *string `json:"owner_display_name"`
	}
	owner, admin := register(t, "PROVIDER"), superadmin(t)
	s := newSpace(t, owner, 0)
	call(t, http.StatusOK, http.MethodPatch, "/profile", owner.Token, map[string]string{"display_name": "Raka P."})
	call(t, http.StatusOK, http.MethodPatch, "/profile", owner.Token, map[string]string{"owner_display_name": "Kemang Creative Hub"})
	assert.Equal(t, "Kemang Creative Hub", get[hosted](t, "/spaces/"+s.Slug, "").Owner.Name)
	me := get[names](t, "/users/me", owner.Token)
	assert.Equal(t, "PROVIDER Uji", me.Name)
	assert.Equal(t, "Raka P.", *me.Display)
	assert.Equal(t, "Kemang Creative Hub", *me.Owner)

	ticket := decode[struct{ ID string }](t, call(t, http.StatusCreated, http.MethodPost, "/tickets", owner.Token,
		map[string]string{"subject": "Tanya voucher", "category": "other", "body": "Bagaimana cara membuat voucher?"}))
	call(t, http.StatusCreated, http.MethodPost, "/tickets/"+ticket.ID+"/messages", admin.Token, map[string]string{"body": "Lewat menu Voucher."})
	sender := func() string {
		msgs := get[struct {
			Messages []struct {
				Sender string `json:"sender_name"`
			} `json:"messages"`
		}](t, "/tickets/"+ticket.ID, owner.Token).Messages
		require.Len(t, msgs, 2)
		return msgs[1].Sender
	}
	assert.Equal(t, "LockinSpace Official", sender())
	call(t, http.StatusOK, http.MethodPatch, "/profile", admin.Token, map[string]string{"display_name": "Kak Bud"})
	t.Cleanup(func() { call(t, http.StatusOK, http.MethodPatch, "/profile", admin.Token, map[string]string{"display_name": ""}) })
	assert.Equal(t, "Kak Bud", sender())
}

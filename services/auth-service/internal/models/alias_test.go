package models

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func ptr(s string) *string { return &s }

func TestNamaPublik(t *testing.T) {
	photo := ptr("http://api/media/avatarx.jpg")
	for name, tc := range map[string]struct {
		user         User
		spaceHost    string
		public, host string
		avatar       *string
	}{
		"alias terisi":             {User{FullName: "Andi Saputra", Role: RoleCustomer, DisplayName: ptr("Andi Drum"), OwnerDisplayName: ptr("Studio Senja"), AvatarURL: photo}, "", "Andi Drum", "Studio Senja", photo},
		"alias kosong":             {User{FullName: "Andi Budi Saputra", Role: RoleSpaceowner, AvatarURL: photo}, "", "Andi S.", DefaultHost, photo},
		"nama satu kata":           {User{FullName: "Suharti", Role: RoleCustomer}, "", "S***", DefaultHost, nil},
		"nama tanpa spasi":         {User{FullName: "田中太郎", Role: RoleCustomer}, "", "田***", DefaultHost, nil},
		"nama host khusus":         {User{FullName: "Andi Saputra", Role: RoleSpaceowner, OwnerDisplayName: ptr("Studio Senja")}, "Rooftop Kemang", "Andi S.", "Rooftop Kemang", nil},
		"superadmin":               {User{FullName: "Budi Rahasia", Role: RoleSuperadmin, AvatarURL: photo}, "", OfficialName, OfficialName, nil},
		"admin dengan alias":       {User{FullName: "Budi Rahasia", Role: RoleCoAdmin, DisplayName: ptr("Kak Bud"), AvatarURL: photo}, "", "Kak Bud", OfficialName, nil},
		"superadmin dengan brand":  {User{FullName: "Budi Rahasia", Role: RoleSuperadmin, OwnerDisplayName: ptr("LockinSpace Studio"), AvatarURL: photo}, "", OfficialName, "LockinSpace Studio", nil},
		"co_admin dengan nama host": {User{FullName: "Budi Rahasia", Role: RoleCoAdmin, AvatarURL: photo}, "Aula Kota", OfficialName, "Aula Kota", nil},
		"akun dihapus":             {User{FullName: DeletedName, Role: RoleCustomer}, "", DeletedName, DefaultHost, nil},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.public, tc.user.PublicName())
			assert.Equal(t, tc.host, tc.user.HostName(tc.spaceHost))
			assert.Equal(t, tc.avatar, tc.user.PublicAvatar())
		})
	}
}

// Nama asli hanya ada di kolom name; service lain memakainya untuk admin, invoice, dan payout.
func TestSummaryAdmin(t *testing.T) {
	raw, err := json.Marshal(User{ID: "u1", FullName: "Budi Rahasia", Email: "budi@test.local", Phone: ptr("+6281"), Role: RoleSuperadmin}.Summary())
	require.NoError(t, err)
	assert.JSONEq(t, `{"id":"u1","name":"Budi Rahasia","public_name":"LockinSpace Official","host_name":"LockinSpace Official",
		"public_avatar_url":null,"is_active":false,"kyc_verified":true,"contact_phone": "", "contact_email": "", "registered_country":null}`, string(raw))
}

func TestValidasiAlias(t *testing.T) {
	for name, tc := range map[string]struct {
		in, want string
		errs     []string
	}{
		"dirapikan":           {"  Studio\t Senja ", "Studio Senja", nil},
		"kosong menghapus":    {"   ", "", nil},
		"pembalik arah":       {"Studio\u202eajneS", "StudioajneS", nil},
		"tag HTML":            {"<script>alert(1)</script>", "<script>alert(1)</script>", []string{aliasMarkupRule}},
		"terlalu pendek":      {"A", "A", []string{hostAliasRule}},
		"terlalu panjang":     {strings.Repeat("é", 101), strings.Repeat("é", 101), []string{hostAliasRule}},
		"batas panjang":       {strings.Repeat("é", 100), strings.Repeat("é", 100), nil},
		"menyamar jadi resmi": {"Lockin-Space Official", "Lockin-Space Official", []string{aliasReservedRule}},
	} {
		t.Run(name, func(t *testing.T) {
			in := ProfileInput{OwnerDisplayName: &tc.in}
			assert.Equal(t, tc.errs, in.Normalize())
			assert.Equal(t, tc.want, *in.OwnerDisplayName)
		})
	}
	official := ProfileInput{OwnerDisplayName: ptr(OfficialName), Official: true}
	assert.Empty(t, official.Normalize(), "admin boleh memakai nama resmi")
	assert.Equal(t, []string{aliasRule}, (&ProfileInput{DisplayName: ptr(strings.Repeat("a", 81))}).Normalize())
}

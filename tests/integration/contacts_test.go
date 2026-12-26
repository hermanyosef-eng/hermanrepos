//go:build integration

package integration

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Kontak brand dan nomor lokasi tampil ke publik; telepon dan email pribadi pemiliknya tidak pernah.
func TestKontakPublikBrand(t *testing.T) {
	type contact struct {
		Phone    string `json:"owner_contact_phone"`
		Email    string `json:"owner_contact_email"`
		Location string `json:"contact_phone"`
		Shown    string `json:"public_phone"`
	}
	type me struct {
		Email string  `json:"email"`
		Phone *string `json:"phone"`
	}
	owner := verifiedOwner(t)
	s := newSpace(t, owner, 0)
	path := "/spaces/" + s.Slug
	before := get[me](t, "/users/me", owner.Token)
	assert.Equal(t, contact{}, get[contact](t, path, ""))

	call(t, http.StatusBadRequest, http.MethodPatch, "/owner/profile", owner.Token, map[string]string{"owner_contact_email": "bukan-email"})
	call(t, http.StatusForbidden, http.MethodPatch, "/owner/profile", register(t, "RENTER").Token, map[string]string{"owner_contact_email": "halo@brand.test"})
	call(t, http.StatusUnauthorized, http.MethodPatch, "/owner/profile", "", map[string]string{"owner_contact_email": "halo@brand.test"})
	call(t, http.StatusOK, http.MethodPatch, "/owner/profile", owner.Token, map[string]string{
		"owner_contact_phone": "021 555 0101", "owner_contact_email": "halo@brand.test", "phone": "081200000000", "email": "lain@brand.test"})
	assert.Equal(t, before, get[me](t, "/users/me", owner.Token), "kontak pribadi tidak berubah")
	assert.Equal(t, contact{"+62215550101", "halo@brand.test", "", "+62215550101"}, get[contact](t, path, ""))

	call(t, http.StatusOK, http.MethodPatch, "/spaces/"+s.ID, owner.Token, map[string]string{"contact_phone": "022 555 0202"})
	assert.Equal(t, contact{"+62215550101", "halo@brand.test", "+62225550202", "+62225550202"}, get[contact](t, path, ""))
	for _, p := range []string{path, "/spaces"} {
		private(t, p, "", owner)
		if before.Phone != nil {
			assert.NotContains(t, string(call(t, http.StatusOK, http.MethodGet, p, "", nil).Data), *before.Phone, p)
		}
	}

	call(t, http.StatusOK, http.MethodPatch, "/owner/profile", owner.Token, map[string]string{"owner_contact_phone": "", "owner_contact_email": ""})
	assert.Equal(t, contact{"", "", "+62225550202", "+62225550202"}, get[contact](t, path, ""))
}

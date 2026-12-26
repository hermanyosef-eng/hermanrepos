//go:build integration

package integration

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Kontak host tidak pernah ada di endpoint publik, dan baru terbuka untuk penyewa setelah booking-nya dibayar.
func TestKontakHostSetelahBayar(t *testing.T) {
	type me struct {
		Email string  `json:"email"`
		Phone *string `json:"phone"`
	}
	type contact struct {
		Phone string `json:"phone"`
		Email string `json:"email"`
	}
	type mine struct {
		ID      string   `json:"id"`
		Contact *contact `json:"host_contact"`
	}
	owner, customer := verifiedOwner(t), register(t, "RENTER")
	s := newSpace(t, owner, 0)
	before := get[me](t, "/users/me", owner.Token)

	call(t, http.StatusBadRequest, http.MethodPatch, "/owner/profile", owner.Token, map[string]string{"owner_contact_email": "bukan-email"})
	call(t, http.StatusForbidden, http.MethodPatch, "/owner/profile", customer.Token, map[string]string{"owner_contact_email": "halo@brand.test"})
	call(t, http.StatusUnauthorized, http.MethodPatch, "/owner/profile", "", map[string]string{"owner_contact_email": "halo@brand.test"})
	call(t, http.StatusOK, http.MethodPatch, "/owner/profile", owner.Token, map[string]string{
		"owner_contact_phone": "021 555 0101", "owner_contact_email": "halo@brand.test", "phone": "081200000000", "email": "lain@brand.test"})
	assert.Equal(t, before, get[me](t, "/users/me", owner.Token), "kontak pribadi tidak berubah")
	call(t, http.StatusOK, http.MethodPatch, "/spaces/"+s.ID, owner.Token, map[string]string{"contact_phone": "022 555 0202"})

	hidden := func(token string) {
		t.Helper()
		for _, p := range []string{"/spaces/" + s.Slug, "/spaces", "/spaces/" + s.ID + "/rooms", "/spaces/" + s.ID + "/reviews"} {
			private(t, p, token, owner)
			raw := string(call(t, http.StatusOK, http.MethodGet, p, token, nil).Data)
			for _, secret := range []string{"contact", "5550101", "5550202", "halo@brand.test"} {
				assert.NotContains(t, raw, secret, p)
			}
		}
	}
	hidden("")

	// Sebelum membayar, kontak juga tidak bisa dititipkan lewat chat atau deskripsi.
	c := decode[conversation](t, call(t, http.StatusOK, http.MethodPost, "/conversations", customer.Token, map[string]string{"space_id": s.ID}))
	chat, note := "/conversations/"+c.ID+"/messages", map[string]string{"body": "WA aja 0812 3456 7890"}
	for _, who := range []account{customer, owner} {
		assert.Equal(t, "CONTACT_BLOCKED", call(t, http.StatusUnprocessableEntity, http.MethodPost, chat, who.Token, note).code())
	}
	call(t, http.StatusCreated, http.MethodPost, chat, customer.Token, map[string]string{"body": "Boleh datang jam 09.00?"})
	call(t, http.StatusUnprocessableEntity, http.MethodPatch, "/spaces/"+s.ID, owner.Token, map[string]string{"description": "Booking langsung ke 0812-3456-7890"})

	b := decode[created](t, call(t, http.StatusCreated, http.MethodPost, "/bookings", customer.Token, bookingBody(s, 9, 10)))
	path := "/bookings/" + b.Booking.ID
	assert.Nil(t, get[mine](t, path, customer.Token).Contact, "belum dibayar")
	res, err := http.PostForm(b.PaymentURL, url.Values{"result": {"success"}, "method": {"QRIS"}})
	require.NoError(t, err)
	res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	want := &contact{"+62225550202", "halo@brand.test"}
	assert.Equal(t, want, get[mine](t, path, customer.Token).Contact)
	for _, p := range []string{"/bookings", "/bookings/me"} {
		assert.Equal(t, []mine{{b.Booking.ID, want}}, get[[]mine](t, p, customer.Token))
	}
	call(t, http.StatusCreated, http.MethodPost, chat, owner.Token, note)
	hidden(customer.Token) // Halaman publik tetap tanpa kontak, juga untuk yang sudah membayar.
	call(t, http.StatusNotFound, http.MethodGet, path, register(t, "RENTER").Token, nil)
	call(t, http.StatusUnauthorized, http.MethodGet, path, "", nil)

	call(t, http.StatusOK, http.MethodPost, path+"/cancel", customer.Token, map[string]string{"reason": "Jadwal bentrok"})
	assert.Equal(t, "CONTACT_BLOCKED", call(t, http.StatusUnprocessableEntity, http.MethodPost, chat, owner.Token, note).code())
	assert.Nil(t, get[mine](t, path, customer.Token).Contact, "tertutup lagi setelah dibatalkan")
}

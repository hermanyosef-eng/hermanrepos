//go:build integration

package integration

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type memberView struct {
	ID           string  `json:"id"`
	Role         string  `json:"role"`
	IsSpaceowner bool    `json:"is_spaceowner"`
	OwnerName    *string `json:"owner_display_name"`
	AvatarURL    *string `json:"avatar_url"`
}

func TestCustomerMenjadiSpaceowner(t *testing.T) {
	customer, other := register(t, "customer"), register(t, "spaceowner")
	elsewhere := newSpace(t, other, 0)
	call(t, http.StatusForbidden, http.MethodGet, "/owner/analytics", customer.Token, nil)
	call(t, http.StatusForbidden, http.MethodPost, "/spaces", customer.Token, map[string]string{})
	call(t, http.StatusUnauthorized, http.MethodPost, "/users/me/become-spaceowner", "", map[string]string{})
	e := call(t, http.StatusUnprocessableEntity, http.MethodPost, "/users/me/become-spaceowner", customer.Token, map[string]string{"owner_display_name": "Studio Raka"})
	assert.Equal(t, "VALIDATION", e.code(), "lokasi dan telepon belum ada di profil")

	call(t, http.StatusOK, http.MethodPatch, "/users/me", customer.Token, map[string]string{"location": "Bandung", "phone": "0812 3456 7890"})
	become := func(want int) envelope {
		return call(t, want, http.MethodPost, "/users/me/become-spaceowner", customer.Token, map[string]string{"owner_display_name": "Studio Raka"})
	}
	assert.Equal(t, "EMAIL_UNVERIFIED", become(http.StatusForbidden).code())
	verifyOTP(t, customer, "email", customer.User.Email)
	assert.Equal(t, "PHONE_UNVERIFIED", become(http.StatusForbidden).code())
	verifyOTP(t, customer, "whatsapp", "0812 3456 7890")
	assert.Equal(t, "KYC_NOT_SUBMITTED", become(http.StatusForbidden).code())
	submitKYC(t, customer)
	owner := decode[account](t, become(http.StatusOK))
	me := get[memberView](t, "/users/me", owner.Token)
	assert.True(t, me.IsSpaceowner)
	assert.Equal(t, "customer", me.Role)

	// Menyewakan space, dan namanya tampil sebagai brand.
	own := newSpace(t, owner, 0)
	get[json.RawMessage](t, "/owner/analytics", owner.Token)
	detail := get[struct {
		Owner struct{ Name string } `json:"owner"`
	}](t, "/spaces/"+own.Slug, "")
	assert.Equal(t, "Studio Raka", detail.Owner.Name)

	// Tetap customer di space orang lain, tetapi tidak di space sendiri.
	confirmedBooking(t, owner, elsewhere, 9, 10)
	e = call(t, http.StatusForbidden, http.MethodPost, "/bookings", owner.Token, bookingBody(own, 9, 10))
	assert.Equal(t, "OWN_SPACE", e.code())

	found := false
	for _, u := range get[[]memberView](t, "/admin/users?role=spaceowner", superadmin(t).Token) {
		found = found || u.ID == me.ID
	}
	assert.True(t, found, "filter spaceowner memuat customer yang naik")

	// Role spaceowner dari admin tersimpan sebagai customer dengan mode space owner; role customer mencabutnya.
	kept := decode[memberView](t, call(t, http.StatusOK, http.MethodPatch, "/admin/users/"+me.ID, superadmin(t).Token, map[string]string{"role": "spaceowner"}))
	assert.True(t, kept.IsSpaceowner)
	assert.Equal(t, "customer", kept.Role)
	assert.True(t, get[memberView](t, "/users/me", owner.Token).IsSpaceowner)
	v := decode[memberView](t, call(t, http.StatusOK, http.MethodPatch, "/admin/users/"+me.ID, superadmin(t).Token, map[string]string{"role": "customer"}))
	assert.False(t, v.IsSpaceowner)
}

func uploadAvatar(t *testing.T, token, name string, content []byte) (int, envelope) {
	t.Helper()
	return uploadFile(t, gatewayURL, "/users/me/avatar", token, name, content)
}

// uploadFile mengirim satu file ke gateway atau langsung ke service-nya.
func uploadFile(t *testing.T, base, path, token, name string, content []byte) (int, envelope) {
	t.Helper()
	var buf bytes.Buffer
	form := multipart.NewWriter(&buf)
	part, err := form.CreateFormFile("file", name)
	require.NoError(t, err)
	_, _ = part.Write(content)
	require.NoError(t, form.Close())
	req, err := http.NewRequest(http.MethodPost, base+"/api/v1"+path, &buf)
	require.NoError(t, err)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-PIN-Token", pinFor(token))
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	var e envelope
	require.NoError(t, json.NewDecoder(res.Body).Decode(&e))
	return res.StatusCode, e
}

func TestFotoProfil(t *testing.T) {
	owner, customer := register(t, "spaceowner"), register(t, "customer")
	png := append([]byte("\x89PNG\x0D\x0A\x1A\x0A"), make([]byte, 2<<20)...) // Di atas batas umum gateway 1 MB.
	mediaStatus := func(url string) int {
		res, err := http.Get(url)
		require.NoError(t, err)
		defer res.Body.Close()
		return res.StatusCode
	}

	status, e := uploadAvatar(t, owner.Token, "a.jpg", []byte("bukan gambar"))
	assert.Equal(t, http.StatusUnsupportedMediaType, status)
	assert.Equal(t, "AVATAR_TYPE", e.code())
	status, e = uploadAvatar(t, owner.Token, "a.png", append(png, make([]byte, 3<<20)...))
	assert.Equal(t, http.StatusRequestEntityTooLarge, status)
	assert.Equal(t, "AVATAR_TOO_LARGE", e.code())

	status, e = uploadAvatar(t, owner.Token, "a.png", png)
	require.Equal(t, http.StatusOK, status, e.Message)
	first := *decode[memberView](t, e).AvatarURL
	assert.Equal(t, http.StatusOK, mediaStatus(first))
	status, e = uploadAvatar(t, owner.Token, "b.png", png)
	require.Equal(t, http.StatusOK, status, "%s %s", e.code(), e.Message)
	photo := *decode[memberView](t, e).AvatarURL
	assert.NotEqual(t, first, photo)
	assert.Equal(t, http.StatusNotFound, mediaStatus(first), "foto lama terhapus")

	s := newSpace(t, owner, 0)
	detail := get[struct {
		Owner memberView `json:"owner"`
	}](t, "/spaces/"+s.Slug, "")
	require.NotNil(t, detail.Owner.AvatarURL)
	assert.Equal(t, photo, *detail.Owner.AvatarURL)
	call(t, http.StatusOK, http.MethodPost, "/conversations", customer.Token, map[string]string{"space_id": s.ID})
	chats := get[[]struct {
		Avatar *string `json:"other_avatar_url"`
	}](t, "/conversations", customer.Token)
	require.Len(t, chats, 1)
	require.NotNil(t, chats[0].Avatar)
	assert.Equal(t, photo, *chats[0].Avatar)

	call(t, http.StatusOK, http.MethodDelete, "/users/me/avatar", owner.Token, nil)
	assert.Nil(t, get[memberView](t, "/users/me", owner.Token).AvatarURL)
	assert.Equal(t, http.StatusNotFound, mediaStatus(photo))
}

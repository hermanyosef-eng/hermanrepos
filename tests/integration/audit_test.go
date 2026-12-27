//go:build integration

package integration

import (
	"net/http"
	"net/url"
	"regexp"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var resetLink = regexp.MustCompile(`/reset-password#(\S+)`)

func TestLupaPassword(t *testing.T) {
	u := register(t, "RENTER")
	email := u.User.Email
	const next = "password-baru-uji-1"
	call(t, http.StatusOK, http.MethodPost, "/auth/password/forgot", "", map[string]string{"email": "tidak-ada@test.local"})
	call(t, http.StatusUnprocessableEntity, http.MethodPost, "/auth/password/forgot", "", map[string]string{"email": "bukan email"})
	call(t, http.StatusOK, http.MethodPost, "/auth/password/forgot", "", map[string]string{"email": email})
	link := resetLink.FindStringSubmatch(mailbox.wait(t, email, "/reset-password#"))
	require.Len(t, link, 2)

	call(t, http.StatusUnprocessableEntity, http.MethodPost, "/auth/password/reset", "", map[string]string{"token": link[1], "password": "pendek"})
	time.Sleep(1100 * time.Millisecond) // Waktu terbit token hanya sampai detik.
	call(t, http.StatusOK, http.MethodPost, "/auth/password/reset", "", map[string]string{"token": link[1], "password": next})
	assert.Equal(t, "RESET_EXPIRED", call(t, http.StatusGone, http.MethodPost, "/auth/password/reset", "",
		map[string]string{"token": link[1], "password": "password-lain-lagi"}).code(), "link hanya sekali pakai")

	call(t, http.StatusUnauthorized, http.MethodGet, "/users/me", u.Token, nil) // sesi lama gugur
	call(t, http.StatusUnauthorized, http.MethodPost, "/auth/refresh", "", map[string]string{"refresh_token": u.Refresh})
	call(t, http.StatusUnauthorized, http.MethodPost, "/auth/login", "", map[string]string{"identifier": email, "password": password})
	call(t, http.StatusOK, http.MethodPost, "/auth/login", "", map[string]string{"identifier": email, "password": next})
	mailbox.wait(t, email, "baru saja diganti")
}

func TestJedaSpace(t *testing.T) {
	owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
	s := newSpace(t, owner, 0)
	paid := confirmedBooking(t, customer, s, 10, 12)
	path := "/provider/spaces/" + s.ID + "/pause"
	call(t, http.StatusNotFound, http.MethodPut, path, register(t, "PROVIDER").Token, map[string]bool{"is_paused": true})
	call(t, http.StatusOK, http.MethodPut, path, owner.Token, map[string]bool{"is_paused": true})

	assert.False(t, listed(t, s))
	call(t, http.StatusForbidden, http.MethodPost, "/bookings", customer.Token, bookingBody(s, 14, 15))
	assert.Equal(t, "CONFIRMED", get[struct{ Status string }](t, "/bookings/"+paid, customer.Token).Status)
	call(t, http.StatusOK, http.MethodPost, "/conversations", customer.Token, map[string]string{"space_id": s.ID})

	call(t, http.StatusOK, http.MethodPut, path, owner.Token, map[string]bool{"is_paused": false})
	assert.True(t, listed(t, s))
}

func TestAlasanSpaceDiturunkan(t *testing.T) {
	owner := register(t, "PROVIDER")
	s := newSpace(t, owner, 0)
	path, admin := "/admin/spaces/"+s.ID, superadmin(t).Token
	call(t, http.StatusUnprocessableEntity, http.MethodPatch, path, admin, map[string]any{"is_active": false})
	assert.True(t, listed(t, s))
	const reason = "Fotonya bukan ruang ini"
	call(t, http.StatusOK, http.MethodPatch, path, admin, map[string]any{"is_active": false, "reason": reason})
	assert.Contains(t, mailbox.wait(t, owner.User.Email, reason), "diturunkan")

	type mine struct {
		Reason string `json:"takedown_reason"`
	}
	assert.Equal(t, []mine{{reason}}, get[[]mine](t, "/provider/spaces", owner.Token))
	assert.Eventually(t, func() bool {
		for _, n := range get[struct {
			Notifications []struct{ Type, Body string }
		}](t, "/notifications", owner.Token).Notifications {
			if n.Type == "space.taken_down" && n.Body == reason {
				return true
			}
		}
		return false
	}, 10*time.Second, 200*time.Millisecond)

	call(t, http.StatusOK, http.MethodPatch, path, admin, map[string]any{"is_active": true})
	assert.Equal(t, []mine{{}}, get[[]mine](t, "/provider/spaces", owner.Token))
	conn, err := pgx.Connect(t.Context(), schemaDSN("space"))
	require.NoError(t, err)
	defer conn.Close(t.Context())
	var kept string
	require.NoError(t, conn.QueryRow(t.Context(), `SELECT reason FROM space_moderations WHERE space_id = $1 AND NOT is_active AND admin_id = $2`,
		s.ID, superadmin(t).User.ID).Scan(&kept), "riwayatnya tetap ada setelah disetujui lagi")
	assert.Equal(t, reason, kept)
}

func TestDaftarSpaceAdmin(t *testing.T) {
	owner, admin := register(t, "PROVIDER"), superadmin(t).Token
	s := newSpace(t, owner, 0)
	type row struct{ ID, Title string }
	title := "Ruang " + s.ID
	conn, err := pgx.Connect(t.Context(), schemaDSN("space"))
	require.NoError(t, err)
	defer conn.Close(t.Context())
	_, err = conn.Exec(t.Context(), `UPDATE spaces SET title = $2 WHERE id = $1`, s.ID, title)
	require.NoError(t, err)
	call(t, http.StatusOK, http.MethodPut, "/provider/spaces/"+s.ID+"/pause", owner.Token, map[string]bool{"is_paused": true})
	found := func(status string) bool {
		for _, x := range get[[]row](t, "/admin/spaces?status="+status+"&q="+url.QueryEscape(title), admin) {
			if x.ID == s.ID {
				return true
			}
		}
		return false
	}
	for status, want := range map[string]bool{"": true, "paused": true, "live": false, "pending": false, "hidden": false, "down": false} {
		assert.Equal(t, want, found(status), status)
	}
	call(t, http.StatusBadRequest, http.MethodGet, "/admin/spaces?status=acak", admin, nil)
	assert.Empty(t, get[[]row](t, "/admin/spaces?q="+url.QueryEscape("%_tidak ada"), admin))
}

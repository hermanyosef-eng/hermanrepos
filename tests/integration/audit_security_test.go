//go:build integration

package integration

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Link grup hanya untuk anggota, dan token yang sudah logout tidak berlaku di rute komunitas.
func TestLinkGrupDanSesiKomunitas(t *testing.T) {
	admin, founder, friend := superadmin(t), register(t, "RENTER"), register(t, "RENTER")
	const link = "https://chat.whatsapp.com/rahasia"
	c := decode[community](t, call(t, http.StatusCreated, http.MethodPost, "/communities", founder.Token, map[string]any{
		"name": "Klub Tertutup " + founder.User.ID[:8], "description": "Kumpul rutin merajut dan berbagi pola.", "city": "Bandung", "category": "craft",
		"platform": "whatsapp", "invite_url": link}))
	call(t, http.StatusOK, http.MethodPost, "/communities/join", friend.Token, map[string]any{"code": c.InviteCode})
	call(t, http.StatusOK, http.MethodPost, "/communities/"+c.ID+"/submit", founder.Token, nil)
	call(t, http.StatusOK, http.MethodPost, "/admin/communities/"+c.ID+"/approve", admin.Token, nil)

	type shown struct {
		InviteURL string `json:"invite_url"`
	}
	assert.Empty(t, get[shown](t, "/communities/"+c.Slug, "").InviteURL)
	for _, x := range get[struct{ Communities []shown }](t, "/communities?q=klub+tertutup", "").Communities {
		assert.Empty(t, x.InviteURL)
	}
	assert.Equal(t, link, get[shown](t, "/communities/"+c.Slug+"/membership", friend.Token).InviteURL)
	assert.Empty(t, get[shown](t, "/communities/"+c.Slug+"/membership", register(t, "RENTER").Token).InviteURL)

	call(t, http.StatusOK, http.MethodPost, "/auth/logout", friend.Token, map[string]string{"refresh_token": friend.Refresh})
	call(t, http.StatusUnauthorized, http.MethodGet, "/my-communities", friend.Token, nil)
	call(t, http.StatusUnauthorized, http.MethodGet, "/inbox/communities/"+c.ID+"/threads", friend.Token, nil)
	call(t, http.StatusUnauthorized, http.MethodGet, "/communities/"+c.Slug+"/membership", friend.Token, nil)
}

// Penyelenggara yang tiketnya sudah dibeli tidak bisa menghapus akun, dan akun nonaktif berhenti berjualan.
func TestAkunPenyelenggaraDenganTiket(t *testing.T) {
	admin, owner, buyer, other := superadmin(t), verifiedOwner(t), register(t, "RENTER"), register(t, "RENTER")
	day := time.Now().AddDate(0, 1, 5).Format("2006-01-02")
	status, sent := sendEvent(t, owner.Token, map[string]any{
		"title": "Acara Berbayar " + owner.User.ID[:8], "description": strings.Repeat("Acara musik akustik. ", 3), "city": "Bandung", "venue": "Gedung Serbaguna",
		"start": day + "T19:00", "end": day + "T21:00", "latitude": -6.9, "longitude": 107.6,
		"tickets": []map[string]any{{"name": "Reguler", "price": 50_000, "quota": 5}},
	}, "%PDF-1.4 proposal")
	require.Equal(t, http.StatusCreated, status, sent.Message)
	made := decode[withTickets](t, sent)
	call(t, http.StatusOK, http.MethodPost, "/admin/events/"+decode[eventView](t, sent).ID+"/approve", admin.Token, nil)
	buy := "/admissions/" + made.Tickets[0].ID + "/buy"
	order := map[string]any{"quantity": 1, "payment_method": "qris"}
	pay(t, decode[ticketOrder](t, call(t, http.StatusCreated, http.MethodPost, buy, buyer.Token, order)).URL, "success")

	assert.Equal(t, "ACTIVE_BOOKINGS", call(t, http.StatusConflict, http.MethodPost, "/profile/delete-account", owner.Token,
		map[string]string{"current_password": password, "confirm": "DELETE"}).code())
	setActive(t, owner.User.ID, false)
	assert.Equal(t, "SOLD_OUT", call(t, http.StatusConflict, http.MethodPost, buy, other.Token, order).code())
	setActive(t, owner.User.ID, true)
	call(t, http.StatusCreated, http.MethodPost, buy, other.Token, order)
}

// Refund komplain dan refund pembatalan untuk booking yang sama sama-sama masuk, dan masing-masing hanya sekali.
func TestRefundKeduaUntukBookingYangSama(t *testing.T) {
	customer := register(t, "RENTER")
	const booking, complaint = "11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222"
	bookingID := booking[:24] + customer.User.ID[24:]
	credit := func(refundID string, amount int64) bool {
		body, err := json.Marshal(map[string]any{"user_id": customer.User.ID, "booking_id": bookingID, "refund_id": refundID, "amount": amount, "currency": "IDR", "description": "Ruang Uji"})
		require.NoError(t, err)
		mac := hmac.New(sha256.New, []byte(jwtSecret))
		mac.Write(body)
		req, err := http.NewRequest(http.MethodPost, authURL+"/internal/refunds", bytes.NewReader(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Internal-Signature", hex.EncodeToString(mac.Sum(nil)))
		res, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer res.Body.Close()
		require.Equal(t, http.StatusOK, res.StatusCode)
		var out struct{ Data struct{ Credited bool } }
		require.NoError(t, json.NewDecoder(res.Body).Decode(&out))
		return out.Data.Credited
	}
	assert.True(t, credit(complaint, 10_000))
	assert.True(t, credit("", 20_000), "pembatalan sesudah komplain tetap di-refund")
	assert.False(t, credit(complaint, 10_000))
	assert.False(t, credit("", 20_000))
	assert.Equal(t, []money{{"IDR", 30_000}}, get[balance](t, "/users/me/balance", customer.Token).Balances)
}

// Kode lama tidak berlaku bagi yang dikeluarkan, link yang sudah dimoderasi terkunci, dan pendiri yang pergi punya penerus.
func TestPengelolaanKomunitas(t *testing.T) {
	founder, friend, c := publicCommunity(t)
	link := func(status int, url string) {
		call(t, status, http.MethodPut, "/communities/"+c.ID+"/integrations", founder.Token, map[string]any{"webhook_platform": "NONE", "channel_url": url})
	}
	link(http.StatusOK, "https://discord.gg/pertama")
	link(http.StatusOK, "https://discord.gg/pertama")
	link(http.StatusConflict, "https://discord.gg/lain")

	leaver := register(t, "RENTER")
	code := get[community](t, "/my-communities/"+c.ID, founder.Token).InviteCode
	call(t, http.StatusOK, http.MethodPost, "/communities/join", leaver.Token, map[string]any{"code": code})
	var member string
	for _, m := range get[struct {
		Members []struct {
			ID     string
			UserID string `json:"user_id"`
		}
	}](t, "/my-communities/"+c.ID, founder.Token).Members {
		if m.UserID == leaver.User.ID {
			member = m.ID
		}
	}
	call(t, http.StatusOK, http.MethodDelete, "/communities/"+c.ID+"/members/"+member, founder.Token, nil)
	call(t, http.StatusNotFound, http.MethodPost, "/communities/join", leaver.Token, map[string]any{"code": code})

	call(t, http.StatusOK, http.MethodPost, "/profile/delete-account", founder.Token, map[string]string{"current_password": password, "confirm": "HAPUS"})
	assert.Equal(t, "FOUNDER", get[community](t, "/my-communities/"+c.ID, friend.Token).Role)
	assert.Equal(t, "APPROVED", get[community](t, "/my-communities/"+c.ID, friend.Token).Status)
}

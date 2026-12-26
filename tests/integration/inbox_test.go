//go:build integration

package integration

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type notification struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Title   string `json:"title"`
	Body    string `json:"body"`
	LinkURL string `json:"link_url"`
	IsRead  bool   `json:"is_read"`
}

type notificationList struct {
	UnreadCount   int            `json:"unread_count"`
	Notifications []notification `json:"notifications"`
}

// waitNotification menunggu consumer RabbitMQ menyimpan notifikasi untuk satu halaman.
func waitNotification(t *testing.T, who account, event, link string) notification {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		for _, n := range get[notificationList](t, "/notifications", who.Token).Notifications {
			if n.Type == event && n.LinkURL == link {
				return n
			}
		}
	}
	require.Fail(t, "notifikasi tidak terbentuk", "%s %s", event, link)
	return notification{}
}

type conversation struct {
	ID          string `json:"id"`
	OwnerID     string `json:"owner_id"`
	OtherName   string `json:"other_name"`
	LastMessage string `json:"last_message"`
	UnreadCount int    `json:"unread_count"`
}

type chatPage struct {
	Messages []struct {
		ID       string `json:"id"`
		SenderID string `json:"sender_id"`
		Body     string `json:"body"`
		IsRead   bool   `json:"is_read"`
	} `json:"messages"`
	HasMore bool `json:"has_more"`
}

func TestPesanSampaiNotifikasi(t *testing.T) {
	msgs := bindQueue(t, "message.received")
	owner, customer, stranger := register(t, "PROVIDER"), register(t, "RENTER"), register(t, "RENTER")
	s := newSpace(t, owner, 0)
	start := map[string]string{"space_id": s.ID}

	c := decode[conversation](t, call(t, http.StatusOK, http.MethodPost, "/conversations", customer.Token, start))
	assert.Equal(t, owner.User.ID, c.OwnerID)
	assert.Equal(t, c.ID, decode[conversation](t, call(t, http.StatusOK, http.MethodPost, "/conversations", customer.Token, start)).ID, "thread yang sama dipakai lagi")
	assert.Empty(t, get[[]conversation](t, "/conversations", owner.Token), "thread kosong belum terlihat pemilik")
	call(t, http.StatusForbidden, http.MethodPost, "/conversations", owner.Token, start)

	path, link := "/conversations/"+c.ID+"/messages", "/messages?c="+c.ID
	call(t, http.StatusCreated, http.MethodPost, path, customer.Token, map[string]string{"body": " Boleh bawa drum? "})

	// Event benar-benar lewat RabbitMQ.
	select {
	case m := <-msgs:
		var e struct {
			Data struct {
				ConversationID string `json:"conversation_id"`
				RecipientID    string `json:"recipient_id"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(m.Body, &e))
		assert.Equal(t, c.ID, e.Data.ConversationID)
		assert.Equal(t, owner.User.ID, e.Data.RecipientID)
	case <-time.After(10 * time.Second):
		require.Fail(t, "event tidak masuk queue RabbitMQ")
	}
	n := waitNotification(t, owner, "message.received", link)
	assert.False(t, n.IsRead)
	assert.Equal(t, "Pesan dari RENTER U.", n.Title, "nama asli tidak ikut terkirim")
	assert.Contains(t, n.Body, "Boleh bawa drum?")
	assert.Zero(t, get[notificationList](t, "/notifications", customer.Token).UnreadCount, "pengirim tidak dikabari")

	inbox := get[[]conversation](t, "/conversations", owner.Token)
	require.Len(t, inbox, 1)
	assert.Equal(t, 1, inbox[0].UnreadCount)
	assert.Equal(t, "Boleh bawa drum?", inbox[0].LastMessage)

	// Hanya peserta yang bisa membaca dan mengirim, termasuk terhadap admin.
	for _, other := range []account{stranger, superadmin(t)} {
		call(t, http.StatusNotFound, http.MethodGet, path, other.Token, nil)
		call(t, http.StatusNotFound, http.MethodPost, path, other.Token, map[string]string{"body": "Halo"})
	}
	call(t, http.StatusUnauthorized, http.MethodGet, path, "", nil)

	page := get[chatPage](t, path, owner.Token)
	require.Len(t, page.Messages, 1)
	assert.True(t, page.Messages[0].IsRead)
	assert.Zero(t, get[[]conversation](t, "/conversations", owner.Token)[0].UnreadCount)
	assert.True(t, waitNotification(t, owner, "message.received", link).IsRead, "membuka chat ikut menandai notifikasinya")

	call(t, http.StatusCreated, http.MethodPost, path, owner.Token, map[string]string{"body": "Boleh"})
	reply := waitNotification(t, customer, "message.received", link)
	call(t, http.StatusNotFound, http.MethodPatch, "/notifications/"+reply.ID+"/read", owner.Token, nil) // milik orang lain
	call(t, http.StatusOK, http.MethodPatch, "/notifications/"+reply.ID+"/read", customer.Token, nil)
	assert.Zero(t, get[notificationList](t, "/notifications", customer.Token).UnreadCount)

	setActive(t, owner.User.ID, false)
	assert.Equal(t, "RECIPIENT_INACTIVE", call(t, http.StatusConflict, http.MethodPost, path, customer.Token, map[string]string{"body": "Halo?"}).code())
	assert.Equal(t, "SPACE_INACTIVE", call(t, http.StatusForbidden, http.MethodPost, "/conversations", stranger.Token, start).code())
}

func TestRiwayatPesanPerHalaman(t *testing.T) {
	owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
	c := decode[conversation](t, call(t, http.StatusOK, http.MethodPost, "/conversations", customer.Token, map[string]string{"space_id": newSpace(t, owner, 0).ID}))
	path := "/conversations/" + c.ID + "/messages"
	for i := range 53 {
		call(t, http.StatusCreated, http.MethodPost, path, customer.Token, map[string]string{"body": string(rune('A' + i))})
	}
	latest := get[chatPage](t, path, customer.Token)
	require.Len(t, latest.Messages, 50)
	assert.True(t, latest.HasMore)
	older := get[chatPage](t, path+"?before="+latest.Messages[0].ID, customer.Token)
	require.Len(t, older.Messages, 3)
	assert.False(t, older.HasMore)
	for i, m := range append(older.Messages, latest.Messages...) {
		assert.Equal(t, string(rune('A'+i)), m.Body)
	}
}

func TestNotifikasiBookingDanRefund(t *testing.T) {
	owner, customer := register(t, "PROVIDER"), register(t, "RENTER")
	id := confirmedBooking(t, customer, newSpace(t, owner, 0), 10, 11)
	waitNotification(t, customer, "booking.created", "/my-bookings")
	waitNotification(t, owner, "booking.created", "/owner/dashboard?tab=bookings")
	call(t, http.StatusOK, http.MethodPatch, "/notifications/read-all", owner.Token, nil)
	assert.Zero(t, get[notificationList](t, "/notifications", owner.Token).UnreadCount)
	assert.Equal(t, 1, get[notificationList](t, "/notifications", customer.Token).UnreadCount, "read-all hanya untuk akun sendiri")

	setActive(t, owner.User.ID, false)
	call(t, http.StatusCreated, http.MethodPost, "/bookings/"+id+"/cancel-request", customer.Token, map[string]string{"reason": "Alasan unik refund"})
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		if n := waitNotification(t, superadmin(t), "cancellation.requires_admin", "/admin/cancellations"); n.Body == "Ruang Uji: Alasan unik refund" {
			break
		}
		require.True(t, time.Now().Before(deadline), "admin tidak dikabari")
	}
}

type ticket struct {
	ID       string `json:"id"`
	Status   string `json:"status"`
	Category string `json:"category"`
	Messages []struct {
		SenderRole string `json:"sender_role"`
		Body       string `json:"body"`
	} `json:"messages"`
}

func TestTiketBantuan(t *testing.T) {
	customer, other, admin := register(t, "RENTER"), register(t, "PROVIDER"), superadmin(t)
	call(t, http.StatusUnprocessableEntity, http.MethodPost, "/tickets", customer.Token, map[string]string{"subject": "Refund belum masuk", "category": "lain", "body": "Halo"})
	tk := decode[ticket](t, call(t, http.StatusCreated, http.MethodPost, "/tickets", customer.Token,
		map[string]string{"subject": "Refund belum masuk", "category": "refund", "body": "Sudah tiga hari"}))
	assert.Equal(t, "OPEN", tk.Status)

	path, reply := "/tickets/"+tk.ID, map[string]string{"body": "Kami cek dulu"}
	status := func() string { return get[ticket](t, path, customer.Token).Status }
	set := func(s string) {
		call(t, http.StatusOK, http.MethodPatch, "/admin/tickets/"+tk.ID+"/status", admin.Token, map[string]string{"status": s})
	}
	listed := func(query string) bool {
		for _, x := range get[[]ticket](t, "/admin/tickets"+query, admin.Token) {
			if x.ID == tk.ID {
				return true
			}
		}
		return false
	}
	assert.True(t, listed("?status=OPEN&category=refund"))
	assert.False(t, listed("?status=CLOSED"))
	assert.False(t, listed("?category=payment"))

	call(t, http.StatusNotFound, http.MethodGet, path, other.Token, nil)
	call(t, http.StatusNotFound, http.MethodPost, path+"/messages", other.Token, reply)
	call(t, http.StatusForbidden, http.MethodGet, "/admin/tickets", customer.Token, nil)
	call(t, http.StatusForbidden, http.MethodPatch, "/admin/tickets/"+tk.ID+"/status", customer.Token, map[string]string{"status": "CLOSED"})

	// Admin membalas: status berubah dan pembuat tiket dikabari lewat RabbitMQ.
	msgs := bindQueue(t, "ticket.replied")
	call(t, http.StatusCreated, http.MethodPost, path+"/messages", admin.Token, reply)
	select {
	case <-msgs:
	case <-time.After(10 * time.Second):
		require.Fail(t, "event tidak masuk queue RabbitMQ")
	}
	n := waitNotification(t, customer, "ticket.replied", "/help/tickets?t="+tk.ID)
	assert.Contains(t, n.Body, "Kami cek dulu")
	assert.Equal(t, "IN_PROGRESS", status())

	set("RESOLVED")
	assert.Equal(t, "RESOLVED", status())
	call(t, http.StatusCreated, http.MethodPost, path+"/messages", customer.Token, map[string]string{"body": "Belum masuk juga"})
	assert.Equal(t, "OPEN", status(), "balasan user membuka tiket lagi")
	set("CLOSED")
	assert.Equal(t, "TICKET_CLOSED", call(t, http.StatusConflict, http.MethodPost, path+"/messages", customer.Token, reply).code())

	full := get[ticket](t, path, customer.Token)
	require.Len(t, full.Messages, 3)
	assert.Equal(t, []string{"customer", "superadmin", "customer"}, []string{full.Messages[0].SenderRole, full.Messages[1].SenderRole, full.Messages[2].SenderRole})
	assert.Len(t, get[[]ticket](t, "/tickets/me", customer.Token), 1)
	assert.Empty(t, get[[]ticket](t, "/tickets/me", other.Token))
}

func TestTiketTamu(t *testing.T) {
	admin, customer := superadmin(t), register(t, "RENTER")
	in := map[string]string{"subject": "Tidak bisa daftar", "category": "account", "body": "Tombolnya mati", "guest_name": "Sari"}
	call(t, http.StatusBadRequest, http.MethodPost, "/tickets", "", in)
	in["guest_email"], in["guest_phone"] = "sari.tamu@mail.test", "0812 3456 7890"
	type guestTicket struct {
		ID      string  `json:"id"`
		UserID  *string `json:"user_id"`
		IsGuest bool    `json:"is_guest"`
		Name    string  `json:"guest_name"`
		Email   string  `json:"guest_email"`
		Phone   string  `json:"guest_phone"`
	}
	tk := decode[guestTicket](t, call(t, http.StatusCreated, http.MethodPost, "/tickets", "", in))
	assert.True(t, tk.IsGuest)
	assert.Nil(t, tk.UserID)
	path := "/tickets/" + tk.ID
	call(t, http.StatusUnauthorized, http.MethodGet, path, "", nil)
	call(t, http.StatusNotFound, http.MethodGet, path, customer.Token, nil)

	n := waitNotification(t, admin, "ticket.created", "/admin/tickets?t="+tk.ID)
	assert.Equal(t, "Sari: Tidak bisa daftar", n.Body)
	var found guestTicket
	for _, x := range get[[]guestTicket](t, "/admin/tickets?status=OPEN", admin.Token) {
		if x.ID == tk.ID {
			found = x
		}
	}
	assert.Equal(t, tk, found)
	assert.Equal(t, []string{"Sari", "sari.tamu@mail.test", "0812 3456 7890"}, []string{found.Name, found.Email, found.Phone})

	full := get[ticket](t, path, admin.Token)
	require.Len(t, full.Messages, 1)
	assert.Equal(t, "guest", full.Messages[0].SenderRole)
	call(t, http.StatusCreated, http.MethodPost, path+"/messages", admin.Token, map[string]string{"body": "Coba muat ulang halamannya"})
	mailbox.wait(t, "sari.tamu@mail.test", "Coba muat ulang halamannya")

	// User yang login tidak perlu mengisi kontak, dan kontak yang ikut dikirim diabaikan.
	mine := decode[guestTicket](t, call(t, http.StatusCreated, http.MethodPost, "/tickets", customer.Token, in))
	assert.False(t, mine.IsGuest)
	require.NotNil(t, mine.UserID)
	assert.Equal(t, customer.User.ID, *mine.UserID)
	assert.Empty(t, mine.Email)
}

type post struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	HTML string `json:"html"`
}

func TestBlogEditor(t *testing.T) {
	admin, customer := superadmin(t), register(t, "RENTER")
	in := map[string]string{"title": "Cara booking cepat", "category": "artikel", "content": `<p style="text-align: center"><strong>Tebal</strong> <u>garis</u></p><script>x</script>`, "status": "DRAFT"}
	call(t, http.StatusForbidden, http.MethodPost, "/admin/blog/posts", customer.Token, in)
	p := decode[struct {
		Post post `json:"post"`
	}](t, call(t, http.StatusCreated, http.MethodPost, "/admin/blog/posts", admin.Token, in)).Post
	assert.Equal(t, "cara-booking-cepat", p.Slug)
	assert.Equal(t, "SLUG_TAKEN", call(t, http.StatusConflict, http.MethodPost, "/admin/blog/posts", admin.Token, in).code())

	public := "/blog/posts/" + p.Slug
	call(t, http.StatusNotFound, http.MethodGet, public, "", nil) // draf tidak terlihat publik
	assert.Empty(t, get[[]post](t, "/blog/posts?category=artikel", ""))

	in["status"] = "PUBLISHED"
	call(t, http.StatusOK, http.MethodPut, "/admin/blog/posts/"+p.ID, admin.Token, in)
	html := get[post](t, public, "").HTML
	assert.Contains(t, html, `<p style="text-align: center"><strong>Tebal</strong> <u>garis</u></p>`)
	assert.NotContains(t, html, "<script>")
	assert.Len(t, get[[]post](t, "/blog/posts?category=artikel", ""), 1)
	assert.Empty(t, get[[]post](t, "/blog/posts?category=faq", ""))

	one := "/admin/blog/posts/" + p.ID
	assert.Contains(t, get[struct{ Content string }](t, one, admin.Token).Content, "<u>garis</u>")
	call(t, http.StatusForbidden, http.MethodGet, one, customer.Token, nil)

	call(t, http.StatusOK, http.MethodDelete, "/admin/blog/posts/"+p.ID, admin.Token, nil)
	call(t, http.StatusNotFound, http.MethodGet, public, "", nil)
}

func TestLokasiSpace(t *testing.T) {
	owner, other := register(t, "PROVIDER"), register(t, "PROVIDER")
	s := newSpace(t, owner, 0)
	type location struct {
		Latitude  *float64 `json:"latitude"`
		Longitude *float64 `json:"longitude"`
		URL       string   `json:"google_maps_url"`
	}
	assert.Nil(t, get[location](t, "/spaces/"+s.Slug, "").Latitude)

	loc := map[string]any{"latitude": -6.2, "longitude": 106.8, "google_maps_url": "https://maps.app.goo.gl/abc"}
	path := "/provider/spaces/" + s.ID + "/location"
	call(t, http.StatusNotFound, http.MethodPut, path, other.Token, loc) // bukan pemiliknya
	call(t, http.StatusUnprocessableEntity, http.MethodPut, path, owner.Token, map[string]any{"latitude": -6.2})
	call(t, http.StatusOK, http.MethodPut, path, owner.Token, loc)
	got := get[location](t, "/spaces/"+s.Slug, "")
	require.NotNil(t, got.Latitude)
	assert.Equal(t, -6.2, *got.Latitude)
	assert.Equal(t, 106.8, *got.Longitude)
	assert.Equal(t, "https://maps.app.goo.gl/abc", got.URL)

	call(t, http.StatusOK, http.MethodPut, "/admin/spaces/"+s.ID+"/location", superadmin(t).Token, map[string]any{})
	assert.Nil(t, get[location](t, "/spaces/"+s.Slug, "").Latitude)
}

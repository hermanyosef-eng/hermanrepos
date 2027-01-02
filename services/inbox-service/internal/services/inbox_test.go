package services

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"lockinspace/inbox-service/internal/events"
	"lockinspace/inbox-service/internal/models"
	"lockinspace/inbox-service/internal/repository"
)

// inboxMock hanya mengisi method yang dipakai test. Method lain memanggil InboxStore yang nil, jadi langsung panic.
type inboxMock struct {
	mock.Mock
	InboxStore
}

func (m *inboxMock) SaveNotifications(_ context.Context, eventID string, list []models.Notification) error {
	return m.Called(eventID, list).Error(0)
}
func (m *inboxMock) ReadNotificationsFor(_ context.Context, userID, link string) error {
	return m.Called(userID, link).Error(0)
}
func (m *inboxMock) OpenConversation(_ context.Context, c models.Conversation) (models.Conversation, error) {
	return c, m.Called(c).Error(0)
}
func (m *inboxMock) Conversation(_ context.Context, id string) (models.Conversation, error) {
	a := m.Called(id)
	return a.Get(0).(models.Conversation), a.Error(1)
}
func (m *inboxMock) Messages(_ context.Context, id, before string) (models.MessagePage, error) {
	return models.MessagePage{}, m.Called(id, before).Error(0)
}
func (m *inboxMock) ReadMessages(_ context.Context, id, reader string) error {
	return m.Called(id, reader).Error(0)
}
func (m *inboxMock) AddMessage(_ context.Context, id, sender, body string) (models.ChatMessage, error) {
	return models.ChatMessage{ID: "m1", SenderID: sender, Body: body}, m.Called(id, sender, body).Error(0)
}
func (m *inboxMock) Ticket(_ context.Context, id string) (models.Ticket, error) {
	a := m.Called(id)
	return a.Get(0).(models.Ticket), a.Error(1)
}
func (m *inboxMock) CreateTicket(_ context.Context, userID, role string, in models.TicketInput) (models.Ticket, error) {
	a := m.Called(userID, role, in)
	return a.Get(0).(models.Ticket), a.Error(1)
}
func (m *inboxMock) TicketMessages(_ context.Context, id string) ([]models.TicketMessage, error) {
	args := m.Called(id)
	if len(args) == 2 {
		return args.Get(0).([]models.TicketMessage), args.Error(1)
	}
	return nil, args.Error(0)
}
func (m *inboxMock) ReplyTicket(_ context.Context, id, sender, role, body string) (models.TicketMessage, error) {
	return models.TicketMessage{Body: body}, m.Called(id, sender, role, body).Error(0)
}

type people map[string]models.User

func (p people) ByID(_ context.Context, id string) (models.User, error) {
	u, ok := p[id]
	if !ok {
		return u, repository.ErrNotFound
	}
	return u, nil
}

func (p people) ActiveAdmins(context.Context) ([]models.User, error) {
	return []models.User{p["super"], p["co"]}, nil
}

type spaceStub struct {
	space Space
	err   error
}

func (s spaceStub) Space(context.Context, string) (Space, error) { return s.space, s.err }

type sent struct {
	event string
	data  any
}

// bus menampung event di channel karena service mengirimnya di goroutine terpisah.
type bus chan sent

func (b bus) Publish(_ context.Context, event string, data any) error {
	b <- sent{event, data}
	return nil
}

func (b bus) next(t *testing.T) sent {
	t.Helper()
	select {
	case e := <-b:
		return e
	case <-time.After(3 * time.Second):
		t.Fatal("event tidak dikirim")
		return sent{}
	}
}

func (b bus) none(t *testing.T) {
	t.Helper()
	select {
	case e := <-b:
		t.Fatalf("event %s seharusnya tidak dikirim", e.event)
	case <-time.After(50 * time.Millisecond):
	}
}

func newInbox(t *testing.T, spaces SpaceFinder) (*Inbox, *inboxMock, people, bus) {
	t.Helper()
	store, b := &inboxMock{}, make(bus, 5)
	p := people{
		"cust": user("cust", models.RoleCustomer, true), "owner": user("owner", models.RoleSpaceowner, true),
		"super": user("super", models.RoleSuperadmin, true), "co": user("co", models.RoleCoAdmin, true),
	}
	t.Cleanup(func() { store.AssertExpectations(t) })
	return NewInbox(store, p, b, spaces, gateStub{}), store, p, b
}

type gateStub struct {
	open bool
	err  error
}

func (g gateStub) ContactOpen(_ context.Context, customerID, ownerID string) (bool, error) {
	return g.open && customerID == "cust" && ownerID == "owner", g.err
}

// Kontak di chat ditahan untuk kedua pihak sampai ada booking lunas, juga saat booking-service tidak menjawab.
func TestKontakDiChatDitahan(t *testing.T) {
	const body = "WA aja 0812 3456 7890"
	for _, who := range []string{"cust", "owner"} {
		for name, gate := range map[string]gateStub{"belum bayar": {}, "booking-service mati": {err: assert.AnError}, "sudah bayar": {open: true}} {
			t.Run(who+" "+name, func(t *testing.T) {
				s, store, _, b := newInbox(t, nil)
				s.gate = gate
				store.On("Conversation", "c1").Return(chat, nil)
				if gate.open {
					store.On("AddMessage", "c1", who, body).Return(nil)
				}
				_, err := s.SendMessage(t.Context(), who, "c1", body)
				if gate.open {
					require.NoError(t, err)
					b.next(t)
					return
				}
				assert.ErrorIs(t, err, ErrContactBlocked)
				b.none(t)
			})
		}
	}
}

var chat = models.Conversation{ID: "c1", SpaceTitle: "Ruang", CustomerID: "cust", OwnerID: "owner"}

func TestPesanHanyaUntukPeserta(t *testing.T) {
	// Nama asli pengirim tidak ikut terkirim: customer disingkat, pemilik space memakai nama host.
	for _, tc := range []struct{ user, other, name string }{{"cust", "owner", "C***"}, {"owner", "cust", models.DefaultHost}} {
		t.Run(tc.user+" boleh membaca dan mengirim", func(t *testing.T) {
			s, store, _, b := newInbox(t, nil)
			store.On("Conversation", "c1").Return(chat, nil)
			store.On("ReadMessages", "c1", tc.user).Return(nil)
			store.On("ReadNotificationsFor", tc.user, "/messages?c=c1").Return(nil)
			store.On("Messages", "c1", "").Return(nil)
			store.On("AddMessage", "c1", tc.user, "Halo").Return(nil)

			_, err := s.Messages(t.Context(), tc.user, "c1", "")
			require.NoError(t, err)
			_, err = s.SendMessage(t.Context(), tc.user, "c1", "Halo")
			require.NoError(t, err)
			e := b.next(t)
			assert.Equal(t, events.MessageReceived, e.event)
			assert.Equal(t, events.Message{ID: "m1", ConversationID: "c1", RecipientID: tc.other, SenderName: tc.name, SpaceTitle: "Ruang", Body: "Halo"}, e.data)
		})
	}
	// Admin pun tidak bisa mengintip chat orang lain.
	for _, stranger := range []string{"lain", "super", "co", ""} {
		t.Run("ditolak untuk "+stranger, func(t *testing.T) {
			s, store, _, b := newInbox(t, nil)
			store.On("Conversation", "c1").Return(chat, nil)
			_, err := s.Messages(t.Context(), stranger, "c1", "")
			assert.ErrorIs(t, err, repository.ErrNotFound)
			_, err = s.SendMessage(t.Context(), stranger, "c1", "Halo")
			assert.ErrorIs(t, err, repository.ErrNotFound)
			b.none(t)
		})
	}
	t.Run("lawan bicara nonaktif", func(t *testing.T) {
		s, store, p, b := newInbox(t, nil)
		p["owner"] = user("owner", models.RoleSpaceowner, false)
		store.On("Conversation", "c1").Return(chat, nil)
		_, err := s.SendMessage(t.Context(), "cust", "c1", "Halo")
		assert.ErrorIs(t, err, ErrRecipientInactive)
		b.none(t)
	})
	t.Run("memuat pesan lama tidak menandai dibaca", func(t *testing.T) {
		s, store, _, _ := newInbox(t, nil)
		store.On("Conversation", "c1").Return(chat, nil)
		store.On("Messages", "c1", "m9").Return(nil)
		_, err := s.Messages(t.Context(), "cust", "c1", "m9")
		assert.NoError(t, err)
	})
}

func TestStartConversation(t *testing.T) {
	space := Space{ID: "s1", OwnerID: "owner", Title: "Ruang", Slug: "ruang", IsAvailable: true}
	t.Run("pemilik diambil dari space-service", func(t *testing.T) {
		s, store, _, _ := newInbox(t, spaceStub{space: space})
		store.On("OpenConversation", models.Conversation{SpaceID: "s1", SpaceTitle: "Ruang", SpaceSlug: "ruang", CustomerID: "cust", OwnerID: "owner"}).Return(nil)
		_, err := s.StartConversation(t.Context(), "cust", "s1")
		assert.NoError(t, err)
	})
	inactive := space
	inactive.IsAvailable = false
	t.Run("space yang dijeda tetap bisa dihubungi", func(t *testing.T) {
		paused := inactive
		paused.IsPaused = true
		s, store, _, _ := newInbox(t, spaceStub{space: paused})
		store.On("OpenConversation", mock.Anything).Return(nil)
		_, err := s.StartConversation(t.Context(), "cust", "s1")
		assert.NoError(t, err)
	})
	for name, tc := range map[string]struct {
		stub spaceStub
		user string
		want error
	}{
		"space nonaktif":  {spaceStub{space: inactive}, "cust", ErrSpaceInactive},
		"space sendiri":   {spaceStub{space: space}, "owner", ErrOwnSpace},
		"space tidak ada": {spaceStub{err: ErrSpaceNotFound}, "cust", ErrSpaceNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			s, _, _, _ := newInbox(t, tc.stub)
			_, err := s.StartConversation(t.Context(), tc.user, "s1")
			assert.ErrorIs(t, err, tc.want)
		})
	}
}

func TestTiketTamu(t *testing.T) {
	name, email := "Sari", "sari@mail.com"
	guest := models.Ticket{ID: "t1", UserName: name, Subject: "Tidak bisa daftar", Status: models.TicketOpen, IsGuest: true, GuestName: &name, GuestEmail: &email}

	t.Run("tiket baru mengabari admin", func(t *testing.T) {
		s, store, _, b := newInbox(t, nil)
		in := models.TicketInput{Subject: guest.Subject}
		store.On("CreateTicket", "", models.RoleGuest, in).Return(guest, nil)
		_, err := s.CreateTicket(t.Context(), "", "", in)
		require.NoError(t, err)
		assert.Equal(t, sent{events.TicketCreated, events.Ticket{TicketID: "t1", SenderName: "Sari", Subject: "Tidak bisa daftar", IsGuest: true}}, b.next(t))
	})
	t.Run("hanya admin yang bisa membuka", func(t *testing.T) {
		for _, who := range []struct{ user, role string }{{"", ""}, {"", models.RoleGuest}, {"cust", models.RoleCustomer}} {
			s, store, _, _ := newInbox(t, nil)
			store.On("Ticket", "t1").Return(guest, nil)
			_, err := s.Ticket(t.Context(), who.user, who.role, "t1")
			assert.ErrorIs(t, err, repository.ErrNotFound)
		}
	})
	t.Run("balasan admin dikirim utuh ke email tamu", func(t *testing.T) {
		s, store, _, b := newInbox(t, nil)
		body := strings.Repeat("a", 200)
		store.On("Ticket", "t1").Return(guest, nil)
		store.On("ReplyTicket", "t1", "co", models.RoleCoAdmin, body).Return(nil)
		_, err := s.ReplyTicket(t.Context(), "co", models.RoleCoAdmin, "t1", body)
		require.NoError(t, err)
		e := b.next(t)
		assert.Equal(t, events.NotificationSend, e.event)
		n := e.data.(events.Notification)
		assert.Equal(t, email, n.Email)
		assert.Equal(t, "Sari", n.Name)
		assert.Contains(t, n.Subject, guest.Subject)
		assert.Contains(t, n.Body, body)
		b.none(t)
	})
}

func TestTiketHanyaUntukPembuatDanAdmin(t *testing.T) {
	creator := "cust"
	ticket := models.Ticket{ID: "t1", UserID: &creator, Subject: "Refund", Status: models.TicketOpen}
	for _, tc := range []struct {
		user, role string
		allowed    bool
		notifies   bool
	}{
		{"cust", models.RoleCustomer, true, false},
		{"super", models.RoleSuperadmin, true, true},
		{"co", models.RoleCoAdmin, true, true},
		{"owner", models.RoleSpaceowner, false, false},
		{"lain", models.RoleCustomer, false, false},
	} {
		t.Run(tc.user, func(t *testing.T) {
			s, store, _, b := newInbox(t, nil)
			store.On("Ticket", "t1").Return(ticket, nil)
			var want error = repository.ErrNotFound
			if tc.allowed {
				want = nil
				link := "/help/tickets?t=t1"
				if tc.notifies {
					link = "/admin/tickets?t=t1"
				}
				store.On("ReadNotificationsFor", tc.user, link).Return(nil)
				store.On("TicketMessages", "t1").Return(nil)
				store.On("ReplyTicket", "t1", tc.user, tc.role, "Halo").Return(nil)
			}
			_, err := s.Ticket(t.Context(), tc.user, tc.role, "t1")
			assert.ErrorIs(t, err, want)
			_, err = s.ReplyTicket(t.Context(), tc.user, tc.role, "t1", "Halo")
			assert.ErrorIs(t, err, want)
			if tc.notifies {
				assert.Equal(t, sent{events.TicketReplied, events.TicketReply{TicketID: "t1", UserID: "cust", Subject: "Refund", Body: "Halo"}}, b.next(t))
			}
			b.none(t)
		})
	}
	t.Run("tiket tertutup", func(t *testing.T) {
		s, store, _, b := newInbox(t, nil)
		store.On("Ticket", "t1").Return(ticket, nil)
		store.On("ReplyTicket", "t1", "co", models.RoleCoAdmin, "Halo").Return(repository.ErrTicketClosed)
		_, err := s.ReplyTicket(t.Context(), "co", models.RoleCoAdmin, "t1", "Halo")
		assert.ErrorIs(t, err, repository.ErrTicketClosed)
		b.none(t)
	})
}

func TestNotifikasiDariEvent(t *testing.T) {
	long := strings.Repeat("a", 200)
	for _, tc := range []struct {
		event string
		data  any
		want  []models.Notification // Title dan Body diperiksa terpisah
		body  string
	}{
		{events.BookingCreated, events.Booking{ID: "b1", SpaceTitle: "Ruang", RenterID: "cust", OwnerID: "owner"},
			[]models.Notification{{UserID: "cust", LinkURL: "/my-bookings"}, {UserID: "owner", LinkURL: "/owner/dashboard?tab=bookings"}}, "Ruang"},
		{events.CancellationRequiresAdmin, events.Cancellation{ID: "x", SpaceTitle: "Ruang", Reason: "Sakit"},
			[]models.Notification{{UserID: "super", LinkURL: "/admin/cancellations"}, {UserID: "co", LinkURL: "/admin/cancellations"}}, "Sakit"},
		{events.MessageReceived, events.Message{ConversationID: "c1", RecipientID: "owner", SenderName: "Raka", SpaceTitle: "Ruang", Body: long},
			[]models.Notification{{UserID: "owner", LinkURL: "/messages?c=c1"}}, "Ruang: " + long[:120] + "…"},
		{events.TicketCreated, events.Ticket{TicketID: "t1", SenderName: "Sari", Subject: "Tidak bisa daftar", IsGuest: true},
			[]models.Notification{{UserID: "super", LinkURL: "/admin/tickets?t=t1"}, {UserID: "co", LinkURL: "/admin/tickets?t=t1"}}, "Sari: Tidak bisa daftar"},
		{events.TicketReplied, events.TicketReply{TicketID: "t1", UserID: "cust", Subject: "Refund", Body: "Sudah kami cek"},
			[]models.Notification{{UserID: "cust", LinkURL: "/help/tickets?t=t1"}}, "Refund: Sudah kami cek"},
	} {
		t.Run(tc.event, func(t *testing.T) {
			s, store, _, _ := newInbox(t, nil)
			store.On("SaveNotifications", "e1", mock.Anything).Return(nil)
			raw, err := json.Marshal(tc.data)
			require.NoError(t, err)
			require.NoError(t, s.HandleEvent(t.Context(), events.Event{ID: "e1", Type: tc.event, Data: raw}))

			got := store.Calls[0].Arguments.Get(1).([]models.Notification)
			require.Len(t, got, len(tc.want))
			for i, n := range got {
				assert.Equal(t, tc.want[i].UserID, n.UserID)
				assert.Equal(t, tc.want[i].LinkURL, n.LinkURL)
				assert.Equal(t, tc.event, n.Type)
				assert.NotEmpty(t, n.Title)
				assert.Contains(t, n.Body, tc.body)
			}
		})
		assert.Contains(t, InboxEvents, tc.event)
	}
	t.Run("event rusak", func(t *testing.T) {
		s, _, _, _ := newInbox(t, nil)
		assert.Error(t, s.HandleEvent(t.Context(), events.Event{ID: "e1", Type: events.MessageReceived, Data: []byte(`"x"`)}))
		assert.Error(t, s.HandleEvent(t.Context(), events.Event{ID: "e1", Type: "lain", Data: []byte(`{}`)}))
	})
}

func TestNotifikasiRefundMasuk(t *testing.T) {
	s, store, _, _ := newInbox(t, nil)
	data, err := json.Marshal(events.Refund{UserID: "cust", BookingID: "b1", SpaceTitle: "Ruang", Amount: 1_160_000})
	require.NoError(t, err)
	store.On("SaveNotifications", "e1", []models.Notification{{UserID: "cust", Type: events.RefundCredited,
		Title: "Refund masuk ke saldo", Body: "Rp1.160.000 dari Ruang", LinkURL: "/my-balance"}}).Return(nil)
	require.NoError(t, s.HandleEvent(t.Context(), events.Event{ID: "e1", Type: events.RefundCredited, Data: data}))
	assert.Equal(t, "A$1.500", money(1500, "AUD"))
}

func TestNamaAdminTidakTerlihatPembuatTiket(t *testing.T) {
	creator, admin, alias := "cust", "super", "Kak Bud"
	for role, want := range map[string]string{models.RoleCustomer: models.OfficialName, models.RoleCoAdmin: "Budi Rahasia"} {
		t.Run(role, func(t *testing.T) {
			s, store, _, _ := newInbox(t, nil)
			viewer, link := "cust", "/help/tickets?t=t1"
			if models.IsAdmin(role) {
				viewer, link = "co", "/admin/tickets?t=t1"
			}
			store.On("Ticket", "t1").Return(models.Ticket{ID: "t1", UserID: &creator}, nil)
			store.On("ReadNotificationsFor", viewer, link).Return(nil)
			store.On("TicketMessages", "t1").Return([]models.TicketMessage{
				{SenderID: &creator, SenderName: "Andi Saputra", SenderRole: models.RoleCustomer},
				{SenderID: &admin, SenderName: "Budi Rahasia", SenderRole: models.RoleSuperadmin},
				{SenderID: &admin, SenderName: "Budi Rahasia", SenderRole: models.RoleSuperadmin, SenderAlias: &alias}}, nil)
			got, err := s.Ticket(t.Context(), viewer, role, "t1")
			require.NoError(t, err)
			assert.Equal(t, "Andi Saputra", got.Messages[0].SenderName)
			assert.Equal(t, want, got.Messages[1].SenderName)
			if !models.IsAdmin(role) {
				want = alias
			}
			assert.Equal(t, want, got.Messages[2].SenderName)
		})
	}
}

func user(id, role string, active bool) models.User {
	return models.User{ID: id, Role: role, IsActive: active, FullName: "Contoh"}
}

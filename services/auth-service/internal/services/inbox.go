package services

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"lockinspace/auth-service/internal/events"
	"lockinspace/auth-service/internal/middleware"
	"lockinspace/auth-service/internal/models"
	"lockinspace/auth-service/internal/repository"
)

// InboxStore menyimpan notifikasi, percakapan, dan tiket. Implementasinya repository.Inbox.
type InboxStore interface {
	SaveNotifications(ctx context.Context, eventID string, list []models.Notification) error
	Notifications(ctx context.Context, userID string) (models.NotificationList, error)
	ReadNotification(ctx context.Context, id, userID string) error
	ReadAllNotifications(ctx context.Context, userID string) error
	ReadNotificationsFor(ctx context.Context, userID, link string) error

	OpenConversation(ctx context.Context, c models.Conversation) (models.Conversation, error)
	Conversation(ctx context.Context, id string) (models.Conversation, error)
	Conversations(ctx context.Context, userID string) ([]models.ConversationView, error)
	Messages(ctx context.Context, conversationID, before string) (models.MessagePage, error)
	ReadMessages(ctx context.Context, conversationID, readerID string) error
	AddMessage(ctx context.Context, conversationID, senderID, body string) (models.ChatMessage, error)

	CreateTicket(ctx context.Context, userID, role string, in models.TicketInput) (models.Ticket, error)
	Ticket(ctx context.Context, id string) (models.Ticket, error)
	TicketMessages(ctx context.Context, id string) ([]models.TicketMessage, error)
	TicketsByUser(ctx context.Context, userID string) ([]models.Ticket, error)
	Tickets(ctx context.Context, status, category string) ([]models.Ticket, error)
	ReplyTicket(ctx context.Context, id, senderID, role, body string) (models.TicketMessage, error)
	SetTicketStatus(ctx context.Context, id, status string) error
}

// UserReader adalah bagian Store yang dibutuhkan Inbox.
type UserReader interface {
	ByID(ctx context.Context, id string) (models.User, error)
	ActiveAdmins(ctx context.Context) ([]models.User, error)
}

// Publisher mengirim event ke RabbitMQ. Implementasinya events.Client.
type Publisher interface {
	Publish(ctx context.Context, eventType string, data any) error
}

// Space adalah data space dari space-service yang dibutuhkan untuk memulai percakapan.
type Space struct {
	ID          string `json:"id"`
	OwnerID     string `json:"provider_id"`
	Title       string `json:"title"`
	Slug        string `json:"slug"`
	HostName    string `json:"host_display_name"`
	IsAvailable bool   `json:"is_available"`
	IsPaused    bool   `json:"is_paused"`
}

// ContactGate menjawab apakah customer dan pemilik space boleh bertukar kontak.
type ContactGate interface {
	ContactOpen(ctx context.Context, customerID, ownerID string) (bool, error)
}

type SpaceFinder interface {
	Space(ctx context.Context, id string) (Space, error)
}

var (
	ErrSpaceNotFound     = errors.New("space tidak ditemukan")
	ErrSpaceInactive     = errors.New("space sedang tidak aktif")
	ErrRecipientInactive = errors.New("lawan bicara nonaktif")
	ErrOwnSpace          = errors.New("space milik sendiri")
	ErrContactBlocked    = errors.New("kontak belum boleh dikirim")
)

// Inbox berisi notifikasi di aplikasi, chat customer dengan pemilik space, dan tiket bantuan.
type Inbox struct {
	store  InboxStore
	users  UserReader
	bus    Publisher
	spaces SpaceFinder
	gate   ContactGate
	talent ContactGate // membuka kontak di chat talent setelah job diterima
}

func NewInbox(store InboxStore, users UserReader, bus Publisher, spaces SpaceFinder, gate ContactGate) *Inbox {
	return &Inbox{store: store, users: users, bus: bus, spaces: spaces, gate: gate}
}

// UseTalentGate memasang pemeriksa kontak untuk chat talent. Tanpanya, kontak di chat talent selalu ditahan.
func (s *Inbox) UseTalentGate(g ContactGate) { s.talent = g }

// publish berjalan di belakang: RabbitMQ yang mati tidak boleh menggagalkan pesan yang sudah tersimpan.
func (s *Inbox) publish(eventType string, data any) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := s.bus.Publish(ctx, eventType, data); err != nil {
			slog.Error("event gagal dikirim", "event", eventType, "err", err)
		}
	}()
}

// InboxEvents adalah event yang menghasilkan notifikasi di aplikasi.
var InboxEvents = []string{events.BookingCreated, events.CancellationRequiresAdmin, events.MessageReceived, events.TicketCreated, events.TicketReplied, events.RefundCredited,
	events.KYCSubmitted, events.KYCReviewed, events.SpaceTakenDown, events.BookingReminder}

func conversationLink(id string) string { return "/messages?c=" + id }
func ticketLink(id string) string       { return "/help/tickets?t=" + id }
func adminTicketLink(id string) string  { return "/admin/tickets?t=" + id }

// HandleEvent menyimpan notifikasi untuk satu event. Aman diulang karena baris ganda ditolak lewat event ID.
func (s *Inbox) HandleEvent(ctx context.Context, e events.Event) error {
	list, err := s.notificationsFor(ctx, e)
	if err != nil {
		return err
	}
	for i := range list {
		list[i].Type = e.Type
	}
	return s.store.SaveNotifications(ctx, e.ID, list)
}

func (s *Inbox) notificationsFor(ctx context.Context, e events.Event) ([]models.Notification, error) {
	switch e.Type {
	case events.BookingCreated:
		var b events.Booking
		if err := json.Unmarshal(e.Data, &b); err != nil {
			return nil, err
		}
		list := []models.Notification{{UserID: b.RenterID, Title: "Booking dibuat",
			Body: b.SpaceTitle + " menunggu pembayaranmu. Slot lepas sendiri kalau batas waktunya lewat.", LinkURL: "/my-bookings"}}
		if b.OwnerID != "" {
			list = append(list, models.Notification{UserID: b.OwnerID, Title: "Ada booking baru",
				Body: b.SpaceTitle + " baru saja dibooking dan menunggu pembayaran.", LinkURL: "/owner/dashboard?tab=bookings"})
		}
		return list, nil

	case events.CancellationRequiresAdmin:
		var c events.Cancellation
		if err := json.Unmarshal(e.Data, &c); err != nil {
			return nil, err
		}
		admins, err := s.users.ActiveAdmins(ctx)
		if err != nil {
			return nil, err
		}
		var list []models.Notification
		for _, u := range admins {
			list = append(list, models.Notification{UserID: u.ID, Title: "Refund menunggu keputusanmu",
				Body: c.SpaceTitle + ": " + shorten(c.Reason), LinkURL: "/admin/cancellations"})
		}
		return list, nil

	case events.MessageReceived:
		var m events.Message
		if err := json.Unmarshal(e.Data, &m); err != nil {
			return nil, err
		}
		return []models.Notification{{UserID: m.RecipientID, Title: "Pesan dari " + m.SenderName,
			Body: m.SpaceTitle + ": " + shorten(m.Body), LinkURL: conversationLink(m.ConversationID)}}, nil

	case events.TicketCreated:
		var t events.Ticket
		if err := json.Unmarshal(e.Data, &t); err != nil {
			return nil, err
		}
		admins, err := s.users.ActiveAdmins(ctx)
		if err != nil {
			return nil, err
		}
		var list []models.Notification
		for _, u := range admins {
			list = append(list, models.Notification{UserID: u.ID, Title: "Tiket bantuan baru",
				Body: t.SenderName + ": " + t.Subject, LinkURL: adminTicketLink(t.TicketID)})
		}
		return list, nil

	case events.TicketReplied:
		var t events.TicketReply
		if err := json.Unmarshal(e.Data, &t); err != nil {
			return nil, err
		}
		return []models.Notification{{UserID: t.UserID, Title: "Tiket bantuanmu dibalas",
			Body: t.Subject + ": " + shorten(t.Body), LinkURL: ticketLink(t.TicketID)}}, nil

	case events.RefundCredited:
		var r events.Refund
		if err := json.Unmarshal(e.Data, &r); err != nil {
			return nil, err
		}
		n := models.Notification{UserID: r.UserID, Title: "Refund masuk ke saldo",
			Body: money(r.Amount, r.Currency) + " dari " + r.SpaceTitle, LinkURL: "/my-balance"}
		if r.Method == "card" {
			n.Title, n.LinkURL = "Refund dikembalikan ke kartu", "/my-bookings"
		}
		return []models.Notification{n}, nil

	case events.BookingReminder:
		var r events.Reminder
		if err := json.Unmarshal(e.Data, &r); err != nil {
			return nil, err
		}
		zone, err := time.LoadLocation(r.Timezone)
		if err != nil {
			zone = time.UTC
		}
		titles := map[string]string{"day": "Jadwalmu besok", "hour": "Jadwalmu mulai dalam 1 jam", "payment": "Selesaikan pembayaranmu"}
		// Isinya bebas bahasa, supaya frontend cukup menerjemahkan judulnya.
		return []models.Notification{{UserID: r.UserID, Title: titles[r.Kind],
			Body: r.SpaceTitle + " · " + r.StartTime.In(zone).Format("02-01-2006 15:04"), LinkURL: "/my-bookings"}}, nil

	case events.SpaceTakenDown:
		var d events.Takedown
		if err := json.Unmarshal(e.Data, &d); err != nil {
			return nil, err
		}
		return []models.Notification{{UserID: d.OwnerID, Title: d.SpaceTitle + " diturunkan admin", Body: shorten(d.Reason), LinkURL: "/owner/spaces"}}, nil

	case events.KYCSubmitted:
		var k events.KYC
		if err := json.Unmarshal(e.Data, &k); err != nil {
			return nil, err
		}
		admins, err := s.users.ActiveAdmins(ctx)
		if err != nil {
			return nil, err
		}
		applicant := models.User{ID: k.UserID, Role: k.UserRole}
		var list []models.Notification
		for _, u := range admins {
			if u.ID != k.UserID && u.CanManage(applicant) {
				list = append(list, models.Notification{UserID: u.ID, Title: "Verifikasi identitas baru",
					Body: k.UserName + " mengirim identitas dan foto.", LinkURL: "/admin/verifications"})
			}
		}
		return list, nil

	case events.KYCReviewed:
		var k events.KYC
		if err := json.Unmarshal(e.Data, &k); err != nil {
			return nil, err
		}
		n := models.Notification{UserID: k.UserID, Title: "Identitasmu terverifikasi", Body: "Payout sekarang bisa diterima.", LinkURL: "/owner/onboarding"}
		if k.Status == models.KYCRejected {
			n.Title, n.Body = "Verifikasi identitas ditolak", shorten(k.Reason)
		}
		if models.IsAdmin(k.UserRole) {
			n.LinkURL = "/admin/verify-identity"
			if k.Status == models.KYCVerified {
				n.Body = "Akses admin kamu tidak berubah."
			}
		}
		return []models.Notification{n}, nil
	}
	return nil, fmt.Errorf("event %q tidak dikenal", e.Type)
}

// shorten memotong isi pesan untuk cuplikan notifikasi.
func shorten(s string) string {
	const limit = 120
	if r := []rune(s); len(r) > limit {
		return string(r[:limit]) + "…"
	}
	return s
}

// SpaceTakenDown mengabari pemilik space lewat email dan notifikasi di aplikasi.
func (s *Inbox) SpaceTakenDown(ctx context.Context, d events.Takedown) error {
	if err := s.bus.Publish(ctx, events.SpaceTakenDown, d); err != nil {
		return err
	}
	return s.bus.Publish(ctx, events.NotificationSend, events.Notification{UserID: d.OwnerID, Subject: "Space kamu diturunkan admin",
		Body: fmt.Sprintf("%s tidak lagi tampil di LockinSpace dan tidak bisa dibooking.\n\nAlasan: %s\n\n"+
			"Booking yang sudah dibayar tetap berlaku. Kalau sudah diperbaiki, hubungi admin lewat tiket bantuan.", d.SpaceTitle, d.Reason)})
}

func (s *Inbox) Notifications(ctx context.Context, userID string) (models.NotificationList, error) {
	return s.store.Notifications(ctx, userID)
}

func (s *Inbox) ReadNotification(ctx context.Context, id, userID string) error {
	return s.store.ReadNotification(ctx, id, userID)
}

func (s *Inbox) ReadAllNotifications(ctx context.Context, userID string) error {
	return s.store.ReadAllNotifications(ctx, userID)
}

// StartConversation membuat thread customer dengan pemilik space, atau mengembalikan yang sudah ada.
func (s *Inbox) StartConversation(ctx context.Context, customerID, spaceID string) (models.Conversation, error) {
	space, err := s.spaces.Space(ctx, spaceID)
	if err != nil {
		return models.Conversation{}, err
	}
	if space.OwnerID == customerID {
		return models.Conversation{}, ErrOwnSpace
	}
	// Space yang dijeda pemiliknya tetap bisa dihubungi, karena booking yang sudah ada masih berjalan.
	if !space.IsAvailable && !space.IsPaused {
		return models.Conversation{}, ErrSpaceInactive
	}
	return s.store.OpenConversation(ctx, models.Conversation{
		SpaceID: space.ID, SpaceTitle: space.Title, SpaceSlug: space.Slug, CustomerID: customerID, OwnerID: space.OwnerID,
		HostDisplayName: space.HostName,
	})
}

func (s *Inbox) Conversations(ctx context.Context, userID string) ([]models.ConversationView, error) {
	return s.store.Conversations(ctx, userID)
}

// participant memuat percakapan dan lawan bicaranya. Untuk orang lain percakapan itu dianggap tidak ada.
func (s *Inbox) participant(ctx context.Context, userID, id string) (models.Conversation, string, error) {
	c, err := s.store.Conversation(ctx, id)
	if err != nil {
		return c, "", err
	}
	other, ok := c.Other(userID)
	if !ok {
		return models.Conversation{}, "", repository.ErrNotFound
	}
	return c, other, nil
}

// Messages mengembalikan satu halaman pesan. Membuka halaman terbaru sekaligus menandai pesan lawan bicara
// dan notifikasinya sudah dibaca.
func (s *Inbox) Messages(ctx context.Context, userID, id, before string) (models.MessagePage, error) {
	if _, _, err := s.participant(ctx, userID, id); err != nil {
		return models.MessagePage{}, err
	}
	if before == "" {
		if err := s.store.ReadMessages(ctx, id, userID); err != nil {
			return models.MessagePage{}, err
		}
		if err := s.store.ReadNotificationsFor(ctx, userID, conversationLink(id)); err != nil {
			return models.MessagePage{}, err
		}
	}
	return s.store.Messages(ctx, id, before)
}

func (s *Inbox) SendMessage(ctx context.Context, userID, id, body string) (models.ChatMessage, error) {
	c, other, err := s.participant(ctx, userID, id)
	if err != nil {
		return models.ChatMessage{}, err
	}
	recipient, err := s.users.ByID(ctx, other)
	if err != nil {
		return models.ChatMessage{}, err
	}
	if !recipient.IsActive {
		return models.ChatMessage{}, ErrRecipientInactive
	}
	if models.HasContact(body) {
		gate := s.gate
		if c.Kind == "talent" {
			gate = s.talent
		}
		open, err := false, error(nil)
		if gate != nil {
			open, err = gate.ContactOpen(ctx, c.CustomerID, c.OwnerID)
		}
		if err != nil { // Tanpa jawaban booking-service, kontak tetap ditahan. Pesan tanpa kontak tidak terpengaruh.
			slog.Warn("status booking tidak bisa diperiksa", "err", err)
		}
		if !open {
			return models.ChatMessage{}, ErrContactBlocked
		}
	}
	sender, err := s.users.ByID(ctx, userID)
	if err != nil {
		return models.ChatMessage{}, err
	}
	m, err := s.store.AddMessage(ctx, id, userID, body)
	if err != nil {
		return m, err
	}
	name := sender.PublicName()
	if userID == c.OwnerID {
		name = sender.HostName(c.HostDisplayName)
	}
	s.publish(events.MessageReceived, events.Message{ID: m.ID, ConversationID: id, RecipientID: other,
		SenderName: name, SpaceTitle: c.SpaceTitle, Body: shorten(body)})
	return m, nil
}

// SpaceClient mengambil data space dari space-service.
type SpaceClient struct{ baseURL, token string }

func NewSpaceClient(baseURL, token string) *SpaceClient { return &SpaceClient{baseURL, token} }

func (c *SpaceClient) Space(ctx context.Context, id string) (Space, error) {
	var out struct {
		Data Space `json:"data"`
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/internal/spaces/"+id, nil)
	if err != nil {
		return out.Data, err
	}
	req.Header.Set(middleware.InternalHeader, c.token)
	res, err := syncClient.Do(req)
	if err != nil {
		return out.Data, err
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
		return out.Data, json.NewDecoder(res.Body).Decode(&out)
	case http.StatusNotFound:
		return out.Data, ErrSpaceNotFound
	}
	return out.Data, fmt.Errorf("space-service membalas %s", res.Status)
}

// BookingClient menanyakan status booking ke booking-service.
type BookingClient struct{ baseURL, token string }

func NewBookingClient(baseURL, token string) *BookingClient { return &BookingClient{baseURL, token} }

func (c *BookingClient) ContactOpen(ctx context.Context, customerID, ownerID string) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/internal/users/"+customerID+"/contact-access?owner_id="+ownerID, nil)
	if err != nil {
		return false, err
	}
	req.Header.Set(middleware.InternalHeader, c.token)
	res, err := syncClient.Do(req)
	if err != nil {
		return false, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return false, fmt.Errorf("booking-service membalas %s", res.Status)
	}
	var out struct {
		Data bool `json:"data"`
	}
	err = json.NewDecoder(res.Body).Decode(&out)
	return out.Data, err
}

// money menulis harga dengan pemisah ribuan titik: 160000 IDR menjadi Rp160.000. Event lama tanpa mata uang berarti Rupiah.
func money(n int64, currency string) string {
	s := strconv.FormatInt(n, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	return models.Symbols[cmp.Or(currency, "IDR")] + s
}

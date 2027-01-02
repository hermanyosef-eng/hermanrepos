package services

import (
	"context"

	"lockinspace/inbox-service/internal/events"
	"lockinspace/inbox-service/internal/models"
	"lockinspace/inbox-service/internal/repository"
)

// CreateTicket menyimpan tiket dan mengabari admin. userID kosong berarti tamu.
func (s *Inbox) CreateTicket(ctx context.Context, userID, role string, in models.TicketInput) (models.Ticket, error) {
	if userID == "" {
		role = models.RoleGuest
	}
	t, err := s.store.CreateTicket(ctx, userID, role, in)
	if err != nil {
		return t, err
	}
	s.publish(events.TicketCreated, events.Ticket{TicketID: t.ID, SenderName: t.UserName, Subject: t.Subject, IsGuest: t.IsGuest})
	return t, nil
}

func (s *Inbox) MyTickets(ctx context.Context, userID string) ([]models.Ticket, error) {
	return s.store.TicketsByUser(ctx, userID)
}

// Tickets: status atau category kosong berarti tidak difilter. Hak admin dijaga di route.
func (s *Inbox) Tickets(ctx context.Context, status, category string) ([]models.Ticket, error) {
	return s.store.Tickets(ctx, status, category)
}

// ticketFor memuat tiket jika user boleh melihatnya. Untuk orang lain tiket itu dianggap tidak ada.
func (s *Inbox) ticketFor(ctx context.Context, userID, role, id string) (models.Ticket, error) {
	t, err := s.store.Ticket(ctx, id)
	if err == nil && !t.VisibleTo(userID, role) {
		return models.Ticket{}, repository.ErrNotFound
	}
	return t, err
}

func (s *Inbox) Ticket(ctx context.Context, userID, role, id string) (models.TicketDetail, error) {
	t, err := s.ticketFor(ctx, userID, role, id)
	if err != nil {
		return models.TicketDetail{}, err
	}
	link := ticketLink(id)
	if models.IsAdmin(role) {
		link = adminTicketLink(id)
	}
	if err := s.store.ReadNotificationsFor(ctx, userID, link); err != nil {
		return models.TicketDetail{}, err
	}
	msgs, err := s.store.TicketMessages(ctx, id)
	if !models.IsAdmin(role) {
		for i, m := range msgs {
			if models.IsAdmin(m.SenderRole) {
				msgs[i].SenderName = models.User{Role: m.SenderRole, DisplayName: m.SenderAlias}.PublicName() // Nama asli admin hanya untuk sesama admin.
			}
		}
	}
	return models.TicketDetail{Ticket: t, Messages: msgs}, err
}

// ReplyTicket menambah balasan. Balasan admin mengabari pembuat tiket: lewat notifikasi, atau email untuk tamu.
func (s *Inbox) ReplyTicket(ctx context.Context, userID, role, id, body string) (models.TicketMessage, error) {
	t, err := s.ticketFor(ctx, userID, role, id)
	if err != nil {
		return models.TicketMessage{}, err
	}
	m, err := s.store.ReplyTicket(ctx, id, userID, role, body)
	if err != nil {
		return m, err
	}
	switch {
	case !models.IsAdmin(role):
	case t.UserID != nil:
		s.publish(events.TicketReplied, events.TicketReply{TicketID: id, UserID: *t.UserID, Subject: t.Subject, Body: shorten(body)})
	case t.GuestEmail != nil:
		s.publish(events.NotificationSend, events.Notification{Email: *t.GuestEmail, Name: t.UserName, Subject: "Balasan tiket: " + t.Subject,
			Body: body + "\n\nEmail ini tidak bisa dibalas. Kalau masih butuh bantuan, kirim tiket baru di halaman Help LockinSpace."})
	}
	return m, nil
}

func (s *Inbox) SetTicketStatus(ctx context.Context, id, status string) error {
	return s.store.SetTicketStatus(ctx, id, status)
}

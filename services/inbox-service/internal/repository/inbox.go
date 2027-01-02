package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"lockinspace/inbox-service/internal/models"
)

var (
	ErrNotFound     = errors.New("data tidak ditemukan")
	ErrTicketClosed = errors.New("tiket sudah ditutup")
)

// People mengambil data akun dari auth-service. Akun yang tidak ada tidak ikut di hasilnya.
type People interface {
	Lookup(ctx context.Context, ids []string) (map[string]models.User, error)
}

// Inbox menyimpan notifikasi, percakapan, dan tiket bantuan.
type Inbox struct {
	pool   *pgxpool.Pool
	people People
}

func NewInbox(pool *pgxpool.Pool, people People) *Inbox { return &Inbox{pool, people} }

// SaveNotifications melewati event yang sudah pernah disimpan.
func (r *Inbox) SaveNotifications(ctx context.Context, eventID string, list []models.Notification) error {
	if len(list) == 0 {
		return nil
	}
	batch := &pgx.Batch{}
	for _, n := range list {
		batch.Queue(`INSERT INTO notifications (user_id, event_id, type, title, body, link_url)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (event_id, user_id) DO NOTHING`, n.UserID, eventID, n.Type, n.Title, n.Body, n.LinkURL)
	}
	return r.pool.SendBatch(ctx, batch).Close()
}

// Notifications mengembalikan 30 notifikasi terbaru dan jumlah semua yang belum dibaca.
func (r *Inbox) Notifications(ctx context.Context, userID string) (out models.NotificationList, err error) {
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE user_id = $1 AND NOT is_read`, userID).Scan(&out.UnreadCount); err != nil {
		return out, err
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, user_id::text, type, title, body, link_url, is_read, created_at
		FROM notifications WHERE user_id = $1 ORDER BY created_at DESC, id LIMIT 30`, userID)
	if err != nil {
		return out, err
	}
	out.Notifications, err = pgx.CollectRows(rows, pgx.RowToStructByPos[models.Notification])
	return out, err
}

func (r *Inbox) ReadNotification(ctx context.Context, id, userID string) error {
	return r.one(ctx, `UPDATE notifications SET is_read = true WHERE id = $1 AND user_id = $2`, id, userID)
}

func (r *Inbox) ReadAllNotifications(ctx context.Context, userID string) error {
	_, err := r.pool.Exec(ctx, `UPDATE notifications SET is_read = true WHERE user_id = $1 AND NOT is_read`, userID)
	return err
}

func (r *Inbox) ReadNotificationsFor(ctx context.Context, userID, link string) error {
	_, err := r.pool.Exec(ctx, `UPDATE notifications SET is_read = true WHERE user_id = $1 AND link_url = $2 AND NOT is_read`, userID, link)
	return err
}

// DeleteNotifications dipakai saat pemilik akun menghapus akunnya.
func (r *Inbox) DeleteNotifications(ctx context.Context, userID string) error {
	// Tulisannya di grup komunitas juga dihapus.
	if _, err := r.pool.Exec(ctx, `DELETE FROM inbox_messages WHERE sender_id = $1`, userID); err != nil {
		return err
	}
	if _, err := r.pool.Exec(ctx, `UPDATE conversations SET host_display_name = '' WHERE owner_id = $1`, userID); err != nil {
		return err
	}
	_, err := r.pool.Exec(ctx, `DELETE FROM notifications WHERE user_id = $1`, userID)
	return err
}

func (r *Inbox) one(ctx context.Context, sql string, args ...any) error {
	tag, err := r.pool.Exec(ctx, sql, args...)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

const conversationColumns = `c.id::text, c.kind, COALESCE(c.space_id::text, ''), c.space_title, c.space_slug, c.customer_id::text, c.owner_id::text, c.host_display_name`

func scanConversation(row pgx.Row) (c models.Conversation, err error) {
	err = row.Scan(&c.ID, &c.Kind, &c.SpaceID, &c.SpaceTitle, &c.SpaceSlug, &c.CustomerID, &c.OwnerID, &c.HostDisplayName)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return c, err
}

// OpenConversation mengambil percakapan yang sudah ada atau membuatnya. Judul space dan nama host-nya ikut diperbarui.
func (r *Inbox) OpenConversation(ctx context.Context, c models.Conversation) (models.Conversation, error) {
	return scanConversation(r.pool.QueryRow(ctx, `
		INSERT INTO conversations AS c (space_id, space_title, space_slug, customer_id, owner_id, host_display_name) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (space_id, customer_id, owner_id) DO UPDATE SET space_title = EXCLUDED.space_title, space_slug = EXCLUDED.space_slug,
		  host_display_name = EXCLUDED.host_display_name
		RETURNING `+conversationColumns, c.SpaceID, c.SpaceTitle, c.SpaceSlug, c.CustomerID, c.OwnerID, c.HostDisplayName))
}

func (r *Inbox) Conversation(ctx context.Context, id string) (models.Conversation, error) {
	return scanConversation(r.pool.QueryRow(ctx, `SELECT `+conversationColumns+` FROM conversations c WHERE c.id = $1`, id))
}

// OpenTalentConversation: satu percakapan per customer dan talent. Judul dan slug-nya mengikuti profil.
func (r *Inbox) OpenTalentConversation(ctx context.Context, c models.Conversation) (models.Conversation, error) {
	return scanConversation(r.pool.QueryRow(ctx, `
		INSERT INTO conversations AS c (kind, space_title, space_slug, customer_id, owner_id, host_display_name) VALUES ('talent', $1, $2, $3, $4, $5)
		ON CONFLICT (customer_id, owner_id) WHERE kind = 'talent' DO UPDATE SET space_title = EXCLUDED.space_title, space_slug = EXCLUDED.space_slug,
		  host_display_name = EXCLUDED.host_display_name
		RETURNING `+conversationColumns, c.SpaceTitle, c.SpaceSlug, c.CustomerID, c.OwnerID, c.HostDisplayName))
}

// Conversations: thread yang belum ada pesannya hanya terlihat oleh customer yang membukanya.
func (r *Inbox) Conversations(ctx context.Context, userID string) ([]models.ConversationView, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT `+conversationColumns+`, COALESCE(m.body, ''), c.last_message_at,
		       (SELECT count(*) FROM messages x WHERE x.conversation_id = c.id AND x.sender_id <> $1 AND NOT x.is_read)
		FROM conversations c
		LEFT JOIN LATERAL (SELECT left(body, 120) AS body FROM messages WHERE conversation_id = c.id
		                   ORDER BY created_at DESC, id DESC LIMIT 1) m ON true
		WHERE c.customer_id = $1 OR (c.owner_id = $1 AND c.last_message_at IS NOT NULL)
		ORDER BY COALESCE(c.last_message_at, c.created_at) DESC, c.id LIMIT 200`, userID)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (v models.ConversationView, err error) {
		err = row.Scan(&v.ID, &v.Kind, &v.SpaceID, &v.SpaceTitle, &v.SpaceSlug, &v.CustomerID, &v.OwnerID, &v.HostDisplayName,
			&v.LastMessage, &v.LastMessageAt, &v.UnreadCount)
		return v, err
	})
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(list))
	for i, v := range list {
		ids[i], _ = v.Other(userID)
	}
	people, err := r.people.Lookup(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]models.ConversationView, 0, len(list))
	for i, v := range list {
		other, ok := people[ids[i]]
		if !ok {
			continue
		}
		v.OtherActive, v.OtherAvatarURL = other.IsActive, other.PublicAvatar()
		if v.OwnerID == userID {
			v.OtherName = other.PublicName()
		} else {
			v.OtherName = other.HostName(v.HostDisplayName)
		}
		out = append(out, v)
	}
	return out, nil
}

const messagePageSize = 50

// Messages mengembalikan 50 pesan terakhir, atau 50 pesan sebelum ID di before.
func (r *Inbox) Messages(ctx context.Context, conversationID, before string) (out models.MessagePage, err error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, sender_id::text, body, is_read, created_at FROM messages
		WHERE conversation_id = $1
		  AND ($2 = '' OR (created_at, id) < (SELECT created_at, id FROM messages WHERE id = NULLIF($2, '')::uuid AND conversation_id = $1))
		ORDER BY created_at DESC, id DESC LIMIT $3`, conversationID, before, messagePageSize+1)
	if err != nil {
		return out, err
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[models.ChatMessage])
	if err != nil {
		return out, err
	}
	if out.HasMore = len(list) > messagePageSize; out.HasMore {
		list = list[:messagePageSize]
	}
	out.Messages = make([]models.ChatMessage, len(list))
	for i, m := range list {
		out.Messages[len(list)-1-i] = m
	}
	return out, nil
}

func (r *Inbox) ReadMessages(ctx context.Context, conversationID, readerID string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE messages SET is_read = true WHERE conversation_id = $1 AND sender_id <> $2 AND NOT is_read`, conversationID, readerID)
	return err
}

func (r *Inbox) AddMessage(ctx context.Context, conversationID, senderID, body string) (m models.ChatMessage, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `INSERT INTO messages (conversation_id, sender_id, body) VALUES ($1, $2, $3)
			RETURNING id::text, sender_id::text, body, is_read, created_at`, conversationID, senderID, body).
			Scan(&m.ID, &m.SenderID, &m.Body, &m.IsRead, &m.CreatedAt); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE conversations SET last_message_at = $2 WHERE id = $1`, conversationID, m.CreatedAt)
		return err
	})
	return m, err
}

const selectTicket = `
	SELECT t.id::text, t.user_id::text, COALESCE(t.guest_name, ''), '` + models.RoleGuest + `',
	       t.subject, t.category, t.status, t.created_at, t.updated_at, t.is_guest, t.guest_name, t.guest_email, t.guest_phone
	FROM support_tickets t `

// tickets melengkapi nama dan role pembuat tiket dari auth-service. Tiket tamu memakai nama tamunya.
func (r *Inbox) tickets(ctx context.Context, tail string, args ...any) ([]models.Ticket, error) {
	rows, err := r.pool.Query(ctx, selectTicket+tail, args...)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[models.Ticket])
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, t := range list {
		if t.UserID != nil {
			ids = append(ids, *t.UserID)
		}
	}
	people, err := r.people.Lookup(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i, t := range list {
		if t.UserID == nil {
			continue
		}
		if u, ok := people[*t.UserID]; ok {
			list[i].UserName, list[i].UserRole = u.FullName, u.Role
		}
	}
	return list, nil
}

func (r *Inbox) Ticket(ctx context.Context, id string) (models.Ticket, error) {
	list, err := r.tickets(ctx, `WHERE t.id = $1`, id)
	if err != nil {
		return models.Ticket{}, err
	}
	if len(list) == 0 {
		return models.Ticket{}, ErrNotFound
	}
	return list[0], nil
}

func (r *Inbox) TicketsByUser(ctx context.Context, userID string) ([]models.Ticket, error) {
	return r.tickets(ctx, `WHERE t.user_id = $1 ORDER BY t.updated_at DESC LIMIT 200`, userID)
}

func (r *Inbox) Tickets(ctx context.Context, status, category string) ([]models.Ticket, error) {
	return r.tickets(ctx, `WHERE ($1 = '' OR t.status = $1) AND ($2 = '' OR t.category = $2)
		ORDER BY t.updated_at DESC LIMIT 200`, status, category)
}

// CreateTicket: userID kosong berarti tamu, dan kontaknya diambil dari field Guest.
func (r *Inbox) CreateTicket(ctx context.Context, userID, role string, in models.TicketInput) (models.Ticket, error) {
	var id string
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `INSERT INTO support_tickets (user_id, subject, category, is_guest, guest_name, guest_email, guest_phone)
			VALUES (NULLIF($1, '')::uuid, $2, $3, $1 = '', NULLIF($4, ''), NULLIF($5, ''), NULLIF($6, '')) RETURNING id::text`,
			userID, in.Subject, in.Category, in.GuestName, in.GuestEmail, in.GuestPhone).Scan(&id); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO ticket_messages (ticket_id, sender_id, sender_role, body) VALUES ($1, NULLIF($2, '')::uuid, $3, $4)`,
			id, userID, role, in.Body)
		return err
	})
	if err != nil {
		return models.Ticket{}, err
	}
	return r.Ticket(ctx, id)
}

func (r *Inbox) TicketMessages(ctx context.Context, id string) ([]models.TicketMessage, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT m.id::text, m.sender_id::text, COALESCE(t.guest_name, ''), m.sender_role, m.body, m.created_at, NULL::text
		FROM ticket_messages m JOIN support_tickets t ON t.id = m.ticket_id WHERE m.ticket_id = $1 ORDER BY m.created_at, m.id`, id)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[models.TicketMessage])
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, m := range list {
		if m.SenderID != nil {
			ids = append(ids, *m.SenderID)
		}
	}
	people, err := r.people.Lookup(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i, m := range list {
		if m.SenderID == nil {
			continue
		}
		if u, ok := people[*m.SenderID]; ok {
			list[i].SenderName, list[i].SenderAlias = u.FullName, u.DisplayName
		}
	}
	return list, nil
}

// ReplyTicket mengunci tiketnya dulu, supaya balasan tidak bisa masuk bersamaan dengan penutupan tiket.
func (r *Inbox) ReplyTicket(ctx context.Context, id, senderID, role, body string) (m models.TicketMessage, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var status string
		err := tx.QueryRow(ctx, `SELECT status FROM support_tickets WHERE id = $1 FOR UPDATE`, id).Scan(&status)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if status == models.TicketClosed {
			return ErrTicketClosed
		}
		if err := tx.QueryRow(ctx, `INSERT INTO ticket_messages (ticket_id, sender_id, sender_role, body) VALUES ($1, $2, $3, $4)
			RETURNING id::text, sender_id::text, sender_role, body, created_at`, id, senderID, role, body).
			Scan(&m.ID, &m.SenderID, &m.SenderRole, &m.Body, &m.CreatedAt); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE support_tickets SET status = $2, updated_at = now() WHERE id = $1`,
			id, models.StatusAfterReply(status, models.IsAdmin(role)))
		return err
	})
	if err != nil {
		return m, err
	}
	// Balasannya sudah tersimpan, jadi nama yang gagal diambil tidak menggagalkan permintaan.
	if people, err := r.people.Lookup(ctx, []string{senderID}); err == nil {
		m.SenderName = people[senderID].FullName
	}
	return m, nil
}

func (r *Inbox) SetTicketStatus(ctx context.Context, id, status string) error {
	return r.one(ctx, `UPDATE support_tickets SET status = $2, updated_at = now() WHERE id = $1`, id, status)
}

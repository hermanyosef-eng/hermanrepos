// Package events mengirim dan menerima event antar service lewat RabbitMQ.
// File ini sama persis di setiap service yang memakainya; ubah semuanya sekaligus.
package events

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Exchange bertipe topic: setiap service membuat queue sendiri dan memilih event yang dibutuhkan.
const Exchange = "lockinspace.events"

const (
	BookingCreated   = "booking.created"
	PaymentSucceeded = "payment.succeeded"
	NotificationSend = "notification.send"
	// Pembatalan yang tidak bisa disetujui dua pihak karena salah satunya nonaktif.
	CancellationRequiresAdmin = "cancellation.requires_admin"
	MessageReceived           = "message.received"
	TicketCreated             = "ticket.created"
	TicketReplied             = "ticket.replied" // hanya balasan admin untuk user yang punya akun
	// Refund sudah masuk ke saldo customer.
	RefundCredited = "refund.credited"
	// Kode verifikasi yang harus diantar ke email atau WhatsApp.
	OTPEmail    = "otp.email.send"
	OTPWhatsApp = "otp.whatsapp.send"
	// Pengajuan verifikasi identitas masuk, dan keputusannya.
	KYCSubmitted = "kyc.submitted"
	KYCReviewed  = "kyc.reviewed"
	// Jadwal sudah dekat atau batas bayar hampir habis.
	BookingReminder = "booking.reminder"
	// Admin menurunkan space.
	SpaceTakenDown = "space.taken_down"
	// Notifikasi di aplikasi yang teksnya sudah disusun pengirimnya.
	NotificationInApp = "notification.inapp"
	// Seseorang meminta bergabung ke komunitas.
	CommunityJoinRequested = "community.join_requested"
)

// CommunityJoin adalah isi event community.join_requested.
type CommunityJoin struct {
	CommunityID   string   `json:"community_id"`
	CommunityName string   `json:"community_name"`
	UserID        string   `json:"user_id"`
	UserName      string   `json:"user_name"`
	Message       string   `json:"message"`
	Leaders       []string `json:"leaders"`
	LinkURL       string   `json:"link_url"`
}

// InApp adalah isi event notification.inapp.
type InApp struct {
	Items []InAppItem `json:"items"`
}

type InAppItem struct {
	UserID  string `json:"user_id"`
	Type    string `json:"type"`
	Title   string `json:"title"`
	Body    string `json:"body"`
	LinkURL string `json:"link_url"`
}

// Notification adalah isi event notification.send. auth-service mencari email dari UserID, kecuali Email diisi:
// penerimanya tidak punya akun, misalnya pengirim tiket tamu.
type Notification struct {
	UserID  string `json:"user_id,omitempty"`
	Email   string `json:"email,omitempty"`
	Name    string `json:"name,omitempty"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
	Attachment *Attachment `json:"attachment,omitempty"`
}

// Attachment adalah satu berkas lampiran email.
type Attachment struct {
	Name string `json:"name"`
	Data []byte `json:"data"`
}

// Cancellation adalah isi event cancellation.requires_admin.
type Cancellation struct {
	ID         string `json:"id"`
	BookingID  string `json:"booking_id"`
	SpaceTitle string `json:"space_title"`
	Reason     string `json:"reason"`
}

// Booking adalah bagian isi event booking.created yang dipakai consumer.
type Booking struct {
	ID         string `json:"id"`
	SpaceTitle string `json:"space_title"`
	RenterID   string `json:"renter_id"`
	OwnerID    string `json:"owner_id"`
}

// Reminder adalah bagian isi event booking.reminder yang dipakai consumer.
type Reminder struct {
	Kind       string    `json:"kind"` // day, hour, atau payment
	UserID     string    `json:"user_id"`
	SpaceTitle string    `json:"space_title"`
	StartTime  time.Time `json:"start_time"`
	Timezone   string    `json:"timezone"`
}

// Message adalah isi event message.received.
type Message struct {
	ID             string `json:"id"`
	ConversationID string `json:"conversation_id"`
	RecipientID    string `json:"recipient_id"`
	SenderName     string `json:"sender_name"`
	SpaceTitle     string `json:"space_title"`
	Body           string `json:"body"`
}

// Ticket adalah isi event ticket.created.
type Ticket struct {
	TicketID   string `json:"ticket_id"`
	SenderName string `json:"sender_name"`
	Subject    string `json:"subject"`
	IsGuest    bool   `json:"is_guest"`
}

// TicketReply adalah isi event ticket.replied.
type TicketReply struct {
	TicketID string `json:"ticket_id"`
	UserID   string `json:"user_id"` // pemilik tiket
	Subject  string `json:"subject"`
	Body     string `json:"body"`
}

// Refund adalah isi event refund.credited.
type Refund struct {
	UserID     string `json:"user_id"`
	BookingID  string `json:"booking_id"`
	SpaceTitle string `json:"space_title"`
	Amount     int64  `json:"amount"`
	Currency   string `json:"currency"`
	Method     string `json:"method,omitempty"` // "card": dikembalikan ke kartu, bukan ke saldo
}

// OTP adalah isi event otp.email.send dan otp.whatsapp.send.
type OTP struct {
	Target    string    `json:"target"` // email atau nomor telepon
	Name      string    `json:"name"`
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expires_at"`
}

// KYC adalah isi event kyc.submitted dan kyc.reviewed. Nomor dokumen dan foto sengaja tidak ikut.
type KYC struct {
	ID       string `json:"id"`
	UserID   string `json:"user_id"`
	UserName string `json:"user_name"`
	UserRole string `json:"user_role"`
	Status   string `json:"status"`
	Reason   string `json:"reason,omitempty"`
}

// Takedown adalah isi event space.taken_down.
type Takedown struct {
	OwnerID    string `json:"owner_id" binding:"required"`
	SpaceTitle string `json:"space_title" binding:"required"`
	Reason     string `json:"reason" binding:"required"`
}

// Event adalah amplop semua pesan. ID bisa dipakai consumer untuk mengenali pesan yang terkirim ulang.
type Event struct {
	ID         string          `json:"id"`
	Type       string          `json:"type"`
	OccurredAt time.Time       `json:"occurred_at"`
	Data       json.RawMessage `json:"data"`
}

type Client struct {
	url  string
	mu   sync.Mutex
	conn *amqp.Connection
	ch   *amqp.Channel
}

// New hanya memeriksa format URL. Koneksi dibuka saat dibutuhkan dan disambung ulang bila putus.
func New(url string) (*Client, error) {
	if _, err := amqp.ParseURI(url); err != nil {
		return nil, errors.New("format RABBITMQ_URL tidak valid") // err asli bisa memuat password
	}
	return &Client{url: url}, nil
}

func (c *Client) open() (*amqp.Connection, *amqp.Channel, error) {
	conn, err := amqp.DialConfig(c.url, amqp.Config{Heartbeat: 10 * time.Second, Dial: amqp.DefaultDial(5 * time.Second)})
	if err != nil {
		return nil, nil, fmt.Errorf("menghubungi RabbitMQ: %w", err)
	}
	ch, err := conn.Channel()
	if err == nil {
		err = ch.ExchangeDeclare(Exchange, amqp.ExchangeTopic, true, false, false, false, nil)
	}
	if err != nil {
		_ = conn.Close()
		return nil, nil, err
	}
	return conn, ch, nil
}

func (c *Client) publisher() (*amqp.Channel, error) {
	if c.ch != nil && !c.ch.IsClosed() {
		return c.ch, nil
	}
	if c.conn != nil {
		_ = c.conn.Close()
	}
	conn, ch, err := c.open()
	if err != nil {
		return nil, err
	}
	if err := ch.Confirm(false); err != nil {
		_ = conn.Close()
		return nil, err
	}
	c.conn, c.ch = conn, ch
	return ch, nil
}

// Publish mengirim event dan menunggu konfirmasi broker sampai ctx habis.
func (c *Client) Publish(ctx context.Context, eventType string, data any) error {
	raw, err := json.Marshal(data)
	if err != nil {
		return err
	}
	e := Event{ID: rand.Text(), Type: eventType, OccurredAt: time.Now().UTC(), Data: raw}
	body, err := json.Marshal(e)
	if err != nil {
		return err
	}
	c.mu.Lock()
	ch, err := c.publisher()
	if err != nil {
		c.mu.Unlock()
		return err
	}
	confirm, err := ch.PublishWithDeferredConfirmWithContext(ctx, Exchange, eventType, false, false, amqp.Publishing{
		ContentType: "application/json", DeliveryMode: amqp.Persistent,
		MessageId: e.ID, Type: eventType, Timestamp: e.OccurredAt, Body: body,
	})
	c.mu.Unlock()
	if err != nil {
		return err
	}
	acked, err := confirm.WaitContext(ctx)
	if err == nil && !acked {
		err = errors.New("pesan tidak dikonfirmasi RabbitMQ")
	}
	return err
}

// Consume memproses event dengan tipe tertentu sampai ctx selesai, dan menyambung ulang bila koneksi putus.
// Handler yang gagal dicoba sekali lagi, lalu pesannya pindah ke queue "<queue>.failed" untuk diperiksa.
// Pesan bisa datang lebih dari sekali, jadi handler harus aman diulang.
func (c *Client) Consume(ctx context.Context, queue string, types []string, handle func(context.Context, Event) error) {
	for ctx.Err() == nil {
		err := c.consume(ctx, queue, types, handle)
		if ctx.Err() != nil {
			return
		}
		slog.Warn("consumer RabbitMQ terputus, mencoba lagi", "queue", queue, "err", err)
		wait(ctx, 3*time.Second)
	}
}

func (c *Client) consume(ctx context.Context, queue string, types []string, handle func(context.Context, Event) error) error {
	conn, ch, err := c.open()
	if err != nil {
		return err
	}
	defer conn.Close()

	failed := queue + ".failed"
	if _, err := ch.QueueDeclare(failed, true, false, false, false, nil); err != nil {
		return err
	}
	args := amqp.Table{"x-dead-letter-exchange": "", "x-dead-letter-routing-key": failed}
	if _, err := ch.QueueDeclare(queue, true, false, false, false, args); err != nil {
		return err
	}
	for _, t := range types {
		if err := ch.QueueBind(queue, t, Exchange, false, nil); err != nil {
			return err
		}
	}
	if err := ch.Qos(10, 0, false); err != nil {
		return err
	}
	msgs, err := ch.ConsumeWithContext(ctx, queue, "", false, false, false, false, nil)
	if err != nil {
		return err
	}
	slog.Info("consumer RabbitMQ siap", "queue", queue, "events", types)
	for m := range msgs {
		var e Event
		if err := json.Unmarshal(m.Body, &e); err != nil {
			slog.Error("pesan RabbitMQ rusak", "queue", queue, "err", err)
			_ = m.Nack(false, false)
			continue
		}
		if err := handle(ctx, e); err != nil {
			slog.Error("event gagal diproses", "queue", queue, "event", e.Type, "id", e.ID, "retry", !m.Redelivered, "err", err)
			if !m.Redelivered {
				wait(ctx, 2*time.Second)
			}
			_ = m.Nack(false, !m.Redelivered)
			continue
		}
		_ = m.Ack(false)
	}
	return errors.New("koneksi ditutup")
}

func (c *Client) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn != nil {
		_ = c.conn.Close()
	}
}

func wait(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

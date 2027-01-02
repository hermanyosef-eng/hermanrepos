-- Skema inbox-service: notifikasi, chat, dan tiket bantuan. Data akun ada di auth_db, jadi kolom user tanpa foreign key.
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- event_id membuat event RabbitMQ yang terkirim ulang tidak menghasilkan baris ganda.
CREATE TABLE IF NOT EXISTS notifications (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid        NOT NULL,
    event_id   text        NOT NULL,
    type       text        NOT NULL,
    title      text        NOT NULL,
    body       text        NOT NULL,
    link_url   text        NOT NULL,
    is_read    boolean     NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (event_id, user_id)
);
CREATE INDEX IF NOT EXISTS notifications_user_idx ON notifications (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS notifications_unread_idx ON notifications (user_id) WHERE NOT is_read;

-- space_id kosong untuk chat talent. Judul, slug, dan nama host disalin saat percakapan dibuat.
CREATE TABLE IF NOT EXISTS conversations (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    kind              text         NOT NULL DEFAULT 'space' CHECK (kind IN ('space', 'talent')),
    space_id          uuid,
    space_title       text         NOT NULL,
    space_slug        text         NOT NULL,
    customer_id       uuid         NOT NULL,
    owner_id          uuid         NOT NULL,
    host_display_name varchar(100) NOT NULL DEFAULT '',
    last_message_at   timestamptz,
    created_at        timestamptz  NOT NULL DEFAULT now(),
    UNIQUE (space_id, customer_id, owner_id),
    CHECK (customer_id <> owner_id),
    CONSTRAINT conversations_space_check CHECK ((kind = 'space') = (space_id IS NOT NULL))
);
CREATE INDEX IF NOT EXISTS conversations_customer_idx ON conversations (customer_id, last_message_at DESC);
CREATE INDEX IF NOT EXISTS conversations_owner_idx ON conversations (owner_id, last_message_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS conversations_talent_key ON conversations (customer_id, owner_id) WHERE kind = 'talent';

CREATE TABLE IF NOT EXISTS messages (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id uuid        NOT NULL REFERENCES conversations (id) ON DELETE CASCADE,
    sender_id       uuid        NOT NULL,
    body            text        NOT NULL,
    is_read         boolean     NOT NULL DEFAULT false,
    created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS messages_conversation_idx ON messages (conversation_id, created_at DESC, id DESC);

-- Tiket tamu: tanpa akun, jadi user_id NULL dan ketiga kontaknya wajib terisi.
CREATE TABLE IF NOT EXISTS support_tickets (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     uuid,
    subject     text        NOT NULL,
    category    text        NOT NULL,
    status      text        NOT NULL DEFAULT 'OPEN' CHECK (status IN ('OPEN', 'IN_PROGRESS', 'RESOLVED', 'CLOSED')),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    guest_name  varchar(120),
    guest_email varchar(160),
    guest_phone varchar(40),
    is_guest    boolean     NOT NULL DEFAULT false,
    CONSTRAINT support_tickets_sender_check CHECK (
        CASE WHEN is_guest THEN user_id IS NULL AND guest_name IS NOT NULL AND guest_email IS NOT NULL AND guest_phone IS NOT NULL
             ELSE user_id IS NOT NULL END)
);
ALTER TABLE support_tickets DROP CONSTRAINT IF EXISTS support_tickets_category_check;
ALTER TABLE support_tickets ADD CONSTRAINT support_tickets_category_check CHECK (category IN ('booking', 'payment', 'refund', 'account', 'talent', 'other'));
CREATE INDEX IF NOT EXISTS support_tickets_user_idx ON support_tickets (user_id, updated_at DESC);
CREATE INDEX IF NOT EXISTS support_tickets_status_idx ON support_tickets (status, updated_at DESC);

CREATE TABLE IF NOT EXISTS ticket_messages (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    ticket_id   uuid        NOT NULL REFERENCES support_tickets (id) ON DELETE CASCADE,
    sender_id   uuid,
    sender_role text        NOT NULL,
    body        text        NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS ticket_messages_ticket_idx ON ticket_messages (ticket_id, created_at);

-- Grup inbox komunitas. Komunitas dan anggotanya ada di auth_db, jadi tanpa foreign key.
CREATE TABLE IF NOT EXISTS inbox_threads (
    id           uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    community_id uuid,
    title        varchar(120) NOT NULL,
    type         varchar(20)  NOT NULL CHECK (type IN ('GROUP_CHAT', 'JOIN_REQUEST', 'ANNOUNCEMENT')),
    created_at   timestamptz  NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS inbox_threads_community_idx ON inbox_threads (community_id, type);

-- event_id membuat permintaan bergabung yang terkirim ulang tidak tercatat dua kali.
CREATE TABLE IF NOT EXISTS inbox_messages (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    thread_id  uuid        NOT NULL REFERENCES inbox_threads (id) ON DELETE CASCADE,
    sender_id  uuid        NOT NULL,
    body       text        NOT NULL,
    event_id   text UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS inbox_messages_thread_idx ON inbox_messages (thread_id, created_at DESC);
CREATE INDEX IF NOT EXISTS inbox_messages_sender_idx ON inbox_messages (sender_id);

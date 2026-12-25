CREATE TABLE IF NOT EXISTS users (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    full_name     text        NOT NULL,
    email         text        NOT NULL UNIQUE CHECK (email = lower(email)),
    password_hash text        NOT NULL,
    role          text        NOT NULL CHECK (role IN ('superadmin', 'co_admin', 'spaceowner', 'customer')),
    is_verified   boolean     NOT NULL DEFAULT false,
    created_at    timestamptz NOT NULL DEFAULT now()
);

-- Opsional: akun lama dan akun yang mendaftar tanpa username tetap bisa login dengan email.
ALTER TABLE users ADD COLUMN IF NOT EXISTS username text CHECK (username ~ '^[a-z0-9][a-z0-9_.]{2,29}$');
CREATE UNIQUE INDEX IF NOT EXISTS users_username_key ON users (username);

-- Mengubah tipe ke tipe yang sama tidak menulis ulang tabel, jadi aman dijalankan setiap start.
ALTER TABLE users ALTER COLUMN username TYPE varchar(64);
ALTER TABLE users ADD COLUMN IF NOT EXISTS phone    varchar(20);
ALTER TABLE users ADD COLUMN IF NOT EXISTS location varchar(120);
-- Refresh token yang terbit sebelum waktu ini ditolak.
ALTER TABLE users ADD COLUMN IF NOT EXISTS password_changed_at timestamptz;
-- false berarti akun dinonaktifkan admin: tetap tampil di daftar, tetapi tidak bisa login.
ALTER TABLE users ADD COLUMN IF NOT EXISTS is_active boolean NOT NULL DEFAULT true;

-- Versi lama menandai akun terhapus dengan deleted_at; sekarang akun itu menjadi nonaktif.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_schema = current_schema() AND table_name = 'users' AND column_name = 'deleted_at') THEN
        UPDATE users SET is_active = false WHERE deleted_at IS NOT NULL;
        ALTER TABLE users DROP COLUMN deleted_at;
    END IF;
END $$;

-- Versi lama memakai RENTER, PROVIDER, dan ADMIN. Admin lama punya akses penuh, jadi menjadi superadmin.
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check;
UPDATE users SET role = CASE role WHEN 'RENTER' THEN 'customer' WHEN 'PROVIDER' THEN 'spaceowner' ELSE 'superadmin' END
WHERE role IN ('RENTER', 'PROVIDER', 'ADMIN');
ALTER TABLE users ADD CONSTRAINT users_role_check CHECK (role IN ('superadmin', 'co_admin', 'spaceowner', 'customer'));

-- Boleh menyewakan space. Customer yang mengaktifkannya tetap ber-role customer, jadi tetap bisa booking.
ALTER TABLE users ADD COLUMN IF NOT EXISTS is_spaceowner boolean NOT NULL DEFAULT false;
UPDATE users SET is_spaceowner = true WHERE role IN ('spaceowner', 'superadmin', 'co_admin') AND NOT is_spaceowner;
ALTER TABLE users ADD COLUMN IF NOT EXISTS business_name varchar(120);
ALTER TABLE users ADD COLUMN IF NOT EXISTS avatar_url text;

-- token berisi hash SHA-256, bukan token asli, supaya isi database tidak bisa dipakai menerima undangan.
CREATE TABLE IF NOT EXISTS admin_invitations (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email       text        NOT NULL CHECK (email = lower(email)),
    invited_by  uuid        NOT NULL REFERENCES users (id),
    token       text        NOT NULL UNIQUE,
    expires_at  timestamptz NOT NULL,
    accepted_at timestamptz,
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS admin_invitations_email_idx ON admin_invitations (email) WHERE accepted_at IS NULL;

-- Notifikasi di aplikasi. event_id membuat event RabbitMQ yang terkirim ulang tidak menghasilkan baris ganda.
CREATE TABLE IF NOT EXISTS notifications (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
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

-- space_id tanpa foreign key karena tabel spaces ada di space_db. Judul dan slug disalin saat percakapan dibuat.
CREATE TABLE IF NOT EXISTS conversations (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    space_id        uuid        NOT NULL,
    space_title     text        NOT NULL,
    space_slug      text        NOT NULL,
    customer_id     uuid        NOT NULL REFERENCES users (id),
    owner_id        uuid        NOT NULL REFERENCES users (id),
    last_message_at timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (space_id, customer_id, owner_id),
    CHECK (customer_id <> owner_id)
);
CREATE INDEX IF NOT EXISTS conversations_customer_idx ON conversations (customer_id, last_message_at DESC);
CREATE INDEX IF NOT EXISTS conversations_owner_idx ON conversations (owner_id, last_message_at DESC);

CREATE TABLE IF NOT EXISTS messages (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id uuid        NOT NULL REFERENCES conversations (id) ON DELETE CASCADE,
    sender_id       uuid        NOT NULL REFERENCES users (id),
    body            text        NOT NULL,
    is_read         boolean     NOT NULL DEFAULT false,
    created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS messages_conversation_idx ON messages (conversation_id, created_at DESC, id DESC);

CREATE TABLE IF NOT EXISTS support_tickets (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid        NOT NULL REFERENCES users (id),
    subject    text        NOT NULL,
    category   text        NOT NULL CHECK (category IN ('booking', 'payment', 'refund', 'account', 'other')),
    status     text        NOT NULL DEFAULT 'OPEN' CHECK (status IN ('OPEN', 'IN_PROGRESS', 'RESOLVED', 'CLOSED')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS support_tickets_user_idx ON support_tickets (user_id, updated_at DESC);
CREATE INDEX IF NOT EXISTS support_tickets_status_idx ON support_tickets (status, updated_at DESC);

CREATE TABLE IF NOT EXISTS ticket_messages (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    ticket_id   uuid        NOT NULL REFERENCES support_tickets (id) ON DELETE CASCADE,
    sender_id   uuid        NOT NULL REFERENCES users (id),
    sender_role text        NOT NULL,
    body        text        NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS ticket_messages_ticket_idx ON ticket_messages (ticket_id, created_at);

-- Tiket dari tamu: tanpa akun, jadi user_id NULL dan ketiga kontaknya wajib terisi. Pesan pertamanya tidak punya sender_id.
ALTER TABLE support_tickets ALTER COLUMN user_id DROP NOT NULL;
ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS guest_name  varchar(120);
ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS guest_email varchar(160);
ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS guest_phone varchar(40);
ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS is_guest    boolean NOT NULL DEFAULT false;
ALTER TABLE support_tickets DROP CONSTRAINT IF EXISTS support_tickets_sender_check;
ALTER TABLE support_tickets ADD CONSTRAINT support_tickets_sender_check CHECK (
    CASE WHEN is_guest THEN user_id IS NULL AND guest_name IS NOT NULL AND guest_email IS NOT NULL AND guest_phone IS NOT NULL
         ELSE user_id IS NOT NULL END);
ALTER TABLE ticket_messages ALTER COLUMN sender_id DROP NOT NULL;

-- Token yang dicabut lewat logout. Hanya hash-nya yang disimpan, dan barisnya dihapus setelah token kedaluwarsa.
CREATE TABLE IF NOT EXISTS revoked_tokens (
    token_hash text        PRIMARY KEY,
    expires_at timestamptz NOT NULL
);
CREATE INDEX IF NOT EXISTS revoked_tokens_expires_idx ON revoked_tokens (expires_at);

-- Saldo customer dari refund. Terpisah dari pendapatan space owner, yang dihitung booking-service dari tabel bookings.
ALTER TABLE users ADD COLUMN IF NOT EXISTS customer_balance bigint NOT NULL DEFAULT 0 CHECK (customer_balance >= 0);

-- amount selalu positif; arah uangnya ditentukan type. booking_id tanpa foreign key karena tabel bookings ada di booking_db.
CREATE TABLE IF NOT EXISTS balance_transactions (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       uuid        NOT NULL REFERENCES users (id),
    type          text        NOT NULL CHECK (type IN ('REFUND_CREDIT', 'BOOKING_DEBIT', 'TOPUP', 'WITHDRAWAL')),
    amount        bigint      NOT NULL CHECK (amount > 0),
    booking_id    uuid,
    description   text        NOT NULL,
    balance_after bigint      NOT NULL CHECK (balance_after >= 0),
    created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS balance_transactions_user_idx ON balance_transactions (user_id, created_at DESC);
-- Satu booking hanya bisa di-refund sekali, walau permintaannya terkirim ulang.
CREATE UNIQUE INDEX IF NOT EXISTS balance_transactions_one_refund ON balance_transactions (booking_id) WHERE type = 'REFUND_CREDIT';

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

-- Terisi berarti pemiliknya menghapus akun: data pribadinya sudah dianonimkan dan akunnya tidak bisa diaktifkan lagi.
-- Versi lama memakai kolom ini untuk akun yang dihapus admin tanpa dianonimkan; akun seperti itu menjadi nonaktif biasa.
ALTER TABLE users ADD COLUMN IF NOT EXISTS deleted_at timestamptz;
UPDATE users SET is_active = false, deleted_at = NULL WHERE deleted_at IS NOT NULL AND email NOT LIKE 'deleted\_%@invalid.local';

-- Versi lama memakai RENTER, PROVIDER, dan ADMIN. Admin lama punya akses penuh, jadi menjadi superadmin.
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check;
UPDATE users SET role = CASE role WHEN 'RENTER' THEN 'customer' WHEN 'PROVIDER' THEN 'spaceowner' ELSE 'superadmin' END
WHERE role IN ('RENTER', 'PROVIDER', 'ADMIN');
ALTER TABLE users ADD CONSTRAINT users_role_check CHECK (role IN ('superadmin', 'co_admin', 'spaceowner', 'customer'));

-- Boleh menyewakan space. Customer yang mengaktifkannya tetap ber-role customer, jadi tetap bisa booking.
ALTER TABLE users ADD COLUMN IF NOT EXISTS is_spaceowner boolean NOT NULL DEFAULT false;
UPDATE users SET is_spaceowner = true WHERE role IN ('spaceowner', 'superadmin', 'co_admin') AND NOT is_spaceowner;
-- Pendaftaran lewat jalur space owner dulu memakai role sendiri yang tidak bisa booking. Sekarang satu akun untuk dua peran.
UPDATE users SET role = 'customer' WHERE role = 'spaceowner';
-- Nama yang dilihat user lain. full_name adalah nama asli: hanya untuk pemiliknya, admin, KYC, invoice, pajak, dan payout.
-- Versi lama menyimpan nama brand di business_name; isinya menjadi owner_display_name.
DO $$ BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = 'users' AND column_name = 'business_name') THEN
        ALTER TABLE users RENAME COLUMN business_name TO owner_display_name;
        ALTER TABLE users ALTER COLUMN owner_display_name TYPE varchar(100) USING trim(left(owner_display_name, 100));
    END IF;
END $$;
-- Satu alias pribadi untuk customer dan admin.
DO $$ BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = 'users' AND column_name = 'customer_display_name') THEN
        ALTER TABLE users RENAME COLUMN customer_display_name TO display_name;
    END IF;
END $$;
ALTER TABLE users ADD COLUMN IF NOT EXISTS display_name varchar(80);
ALTER TABLE users ADD COLUMN IF NOT EXISTS owner_display_name varchar(100);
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
-- Salinan spaces.host_display_name, diperbarui bersama judul space.
ALTER TABLE conversations ADD COLUMN IF NOT EXISTS host_display_name varchar(100) NOT NULL DEFAULT '';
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
    category   text        NOT NULL CHECK (category IN ('booking', 'payment', 'refund', 'account', 'talent', 'other')),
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
-- refund_key membedakan refund komplain dari refund pembatalan booking yang sama.
ALTER TABLE balance_transactions ADD COLUMN IF NOT EXISTS refund_key uuid;
DROP INDEX IF EXISTS balance_transactions_one_refund;
CREATE UNIQUE INDEX IF NOT EXISTS balance_transactions_one_refund_per_event ON balance_transactions (booking_id, (COALESCE(refund_key, booking_id))) WHERE type = 'REFUND_CREDIT';

-- Verifikasi email dan WhatsApp. Nilainya dikosongkan lagi kalau email atau nomornya diganti.
ALTER TABLE users ADD COLUMN IF NOT EXISTS email_verified_at timestamptz;
ALTER TABLE users ADD COLUMN IF NOT EXISTS phone_verified_at timestamptz;
UPDATE users SET email_verified_at = now() WHERE is_verified AND email_verified_at IS NULL;

-- Kebijakan password co_admin: wajib diganti saat pertama masuk, lalu tiap 30 hari. Role lain tidak terikat.
ALTER TABLE users ADD COLUMN IF NOT EXISTS must_change_password boolean NOT NULL DEFAULT false;
ALTER TABLE users ADD COLUMN IF NOT EXISTS password_changed_at timestamptz;
ALTER TABLE users ALTER COLUMN password_changed_at SET DEFAULT now();
ALTER TABLE users ADD COLUMN IF NOT EXISTS password_expires_at timestamptz;
UPDATE users SET password_expires_at = now() + interval '30 days' WHERE role = 'co_admin' AND password_expires_at IS NULL;

-- Login Google dan Apple. password_hash kosong berarti akun itu tidak punya password.
ALTER TABLE users ADD COLUMN IF NOT EXISTS oauth_provider varchar(32) CHECK (oauth_provider IN ('google', 'apple'));
ALTER TABLE users ADD COLUMN IF NOT EXISTS oauth_subject varchar(191);
CREATE UNIQUE INDEX IF NOT EXISTS users_oauth_key ON users (oauth_provider, oauth_subject);

-- false hanya untuk akun OAuth yang belum mengisi username, telepon, dan lokasi. Akun lama dianggap lengkap.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns
                   WHERE table_schema = current_schema() AND table_name = 'users' AND column_name = 'profile_completed') THEN
        ALTER TABLE users ADD COLUMN profile_completed boolean NOT NULL DEFAULT false;
        UPDATE users SET profile_completed = true;
    END IF;
END $$;

-- Kolom foto berisi path /kyc/files/<nama>, bukan alamat publik. Filenya hanya bisa dibuka pemiliknya dan admin.
CREATE TABLE IF NOT EXISTS kyc_verifications (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id          uuid        NOT NULL REFERENCES users (id),
    id_number        varchar(64) NOT NULL,
    id_document_url  text        NOT NULL,
    selfie_with_id_url text      NOT NULL,
    photo_360_url    text        NOT NULL, -- JSON array: depan, kiri, kanan
    status           varchar(24) NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'VERIFIED', 'REJECTED')),
    rejection_reason text,
    reviewed_by      uuid REFERENCES users (id),
    submitted_at     timestamptz NOT NULL DEFAULT now(),
    reviewed_at      timestamptz
);
-- KYC untuk dokumen Indonesia, Australia, dan Jepang. Pengajuan lama semuanya KTP Indonesia, jadi nilai bawaannya sudah benar.
-- Format id_number per dokumen diperiksa auth-service.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_schema = current_schema() AND table_name = 'kyc_verifications' AND column_name = 'nik') THEN
        ALTER TABLE kyc_verifications DROP CONSTRAINT IF EXISTS kyc_verifications_nik_check;
        ALTER TABLE kyc_verifications RENAME COLUMN nik TO id_number;
        ALTER TABLE kyc_verifications RENAME COLUMN ktp_image_url TO id_document_url;
        ALTER TABLE kyc_verifications RENAME COLUMN selfie_ktp_url TO selfie_with_id_url;
        ALTER TABLE kyc_verifications ALTER COLUMN id_number TYPE varchar(64);
    END IF;
END $$;
ALTER TABLE kyc_verifications ADD COLUMN IF NOT EXISTS country varchar(8) NOT NULL DEFAULT 'ID' CHECK (country IN ('ID', 'AU', 'JP'));
ALTER TABLE kyc_verifications ADD COLUMN IF NOT EXISTS document_type varchar(32) NOT NULL DEFAULT 'KTP'
    CHECK (document_type IN ('KTP', 'PASSPORT', 'DRIVER_LICENSE', 'PHOTO_ID', 'MY_NUMBER', 'RESIDENCE_CARD'));
CREATE INDEX IF NOT EXISTS kyc_verifications_user_idx ON kyc_verifications (user_id, submitted_at DESC);
CREATE INDEX IF NOT EXISTS kyc_verifications_status_idx ON kyc_verifications (status, submitted_at);
-- Nama dan alamat seperti di dokumen. Pengajuan lama kosong.
ALTER TABLE kyc_verifications ADD COLUMN IF NOT EXISTS full_name varchar(100) NOT NULL DEFAULT '';
ALTER TABLE kyc_verifications ADD COLUMN IF NOT EXISTS address varchar(500) NOT NULL DEFAULT '';
ALTER TABLE kyc_verifications ADD COLUMN IF NOT EXISTS details jsonb NOT NULL DEFAULT '{}';

-- Pengajuan baru hanya boleh setelah yang lama ditolak.
CREATE UNIQUE INDEX IF NOT EXISTS kyc_verifications_one_active ON kyc_verifications (user_id) WHERE status <> 'REJECTED';

-- Negara akun mengunci nomor telepon, dokumen identitas, dan semua space miliknya. NULL berarti belum dipilih.
-- Isian awal hanya sekali: akun space owner memakai negara KYC terakhirnya, atau ID.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns
                   WHERE table_schema = current_schema() AND table_name = 'users' AND column_name = 'registered_country') THEN
        ALTER TABLE users ADD COLUMN registered_country varchar(8) CHECK (registered_country IN ('ID', 'AU', 'JP'));
        UPDATE users u SET registered_country = COALESCE(
            (SELECT k.country FROM kyc_verifications k WHERE k.user_id = u.id ORDER BY k.status = 'REJECTED', k.submitted_at DESC LIMIT 1), 'ID')
        WHERE u.is_spaceowner OR EXISTS (SELECT 1 FROM kyc_verifications k WHERE k.user_id = u.id AND k.status <> 'REJECTED');
    END IF;
END $$;

-- code_hash adalah HMAC-SHA256. Hash biasa untuk 6 digit bisa ditebak dari isi database.
CREATE TABLE IF NOT EXISTS otp_verifications (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     uuid         NOT NULL REFERENCES users (id),
    channel     varchar(16)  NOT NULL CHECK (channel IN ('email', 'whatsapp')),
    target      varchar(160) NOT NULL,
    code_hash   text         NOT NULL,
    expires_at  timestamptz  NOT NULL,
    verified_at timestamptz,
    attempts    int          NOT NULL DEFAULT 0,
    created_at  timestamptz  NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS otp_verifications_user_idx ON otp_verifications (user_id, channel, created_at DESC);

CREATE TABLE IF NOT EXISTS banks (
    code varchar(32)  PRIMARY KEY,
    name varchar(120) NOT NULL
);
INSERT INTO banks (code, name) VALUES
    ('BCA', 'Bank Central Asia (BCA)'),
    ('MANDIRI', 'Bank Mandiri'),
    ('BNI', 'Bank Negara Indonesia (BNI)'),
    ('BRI', 'Bank Rakyat Indonesia (BRI)'),
    ('BSI', 'Bank Syariah Indonesia (BSI)'),
    ('BTN', 'Bank Tabungan Negara (BTN)'),
    ('CIMB', 'Bank CIMB Niaga'),
    ('PERMATA', 'Bank Permata'),
    ('DANAMON', 'Bank Danamon'),
    ('OCBC', 'Bank OCBC NISP'),
    ('PANIN', 'Bank Panin'),
    ('MAYBANK', 'Maybank Indonesia'),
    ('JAGO', 'Bank Jago'),
    ('SEABANK', 'SeaBank Indonesia'),
    ('BTPN', 'Bank SMBC Indonesia (Jenius/BTPN)'),
    ('MEGA', 'Bank Mega'),
    ('ACEH', 'Bank Aceh Syariah'),
    ('ALADIN', 'Bank Aladin Syariah'),
    ('ALLO', 'Allo Bank'),
    ('AMAR', 'Bank Amar Indonesia'),
    ('ANZ', 'Bank ANZ Indonesia'),
    ('ARTHA_GRAHA', 'Bank Artha Graha Internasional'),
    ('BALI', 'BPD Bali'),
    ('BANTEN', 'Bank Banten'),
    ('BCA_DIGITAL', 'blu by BCA Digital'),
    ('BCA_SYARIAH', 'BCA Syariah'),
    ('BENGKULU', 'Bank Bengkulu'),
    ('BJB', 'Bank BJB'),
    ('BJB_SYARIAH', 'Bank BJB Syariah'),
    ('BNP_PARIBAS', 'Bank BNP Paribas Indonesia'),
    ('BOC', 'Bank of China (Hong Kong)'),
    ('BPD_DIY', 'Bank BPD DIY'),
    ('BTPN_SYARIAH', 'Bank BTPN Syariah'),
    ('BUMI_ARTA', 'Bank Bumi Arta'),
    ('CAPITAL', 'Bank Capital Indonesia'),
    ('CCB', 'Bank China Construction Bank Indonesia'),
    ('CITIBANK', 'Citibank'),
    ('CTBC', 'Bank CTBC Indonesia'),
    ('DBS', 'Bank DBS Indonesia'),
    ('DEUTSCHE', 'Deutsche Bank'),
    ('DKI', 'Bank Jakarta (Bank DKI)'),
    ('GANESHA', 'Bank Ganesha'),
    ('HANA', 'Bank KEB Hana Indonesia (LINE Bank)'),
    ('HIBANK', 'Hibank'),
    ('HSBC', 'HSBC Indonesia'),
    ('IBK', 'Bank IBK Indonesia'),
    ('ICBC', 'Bank ICBC Indonesia'),
    ('INA', 'Bank Ina Perdana'),
    ('INDEX', 'Bank Index Selindo'),
    ('JAMBI', 'Bank Jambi'),
    ('JATENG', 'Bank Jateng'),
    ('JATIM', 'Bank Jatim'),
    ('JPMORGAN', 'JPMorgan Chase Bank'),
    ('JTRUST', 'Bank JTrust Indonesia'),
    ('KALBAR', 'Bank Kalbar'),
    ('KALSEL', 'Bank Kalsel'),
    ('KALTENG', 'Bank Kalteng'),
    ('KALTIMTARA', 'Bankaltimtara'),
    ('KB', 'KB Bank (Bukopin)'),
    ('KB_SYARIAH', 'KB Bank Syariah'),
    ('KROM', 'Krom Bank Indonesia'),
    ('LAMPUNG', 'Bank Lampung'),
    ('MALUKU', 'Bank Maluku Malut'),
    ('MANDIRI_TASPEN', 'Bank Mandiri Taspen'),
    ('MASPION', 'Bank Maspion Indonesia'),
    ('MAYAPADA', 'Bank Mayapada'),
    ('MEGA_SYARIAH', 'Bank Mega Syariah'),
    ('MESTIKA', 'Bank Mestika Dharma'),
    ('MIZUHO', 'Bank Mizuho Indonesia'),
    ('MNC', 'MNC Bank (Motion)'),
    ('MUAMALAT', 'Bank Muamalat'),
    ('MUFG', 'MUFG Bank'),
    ('MULTIARTA', 'Bank Multiarta Sentosa'),
    ('NAGARI', 'Bank Nagari'),
    ('NEO', 'Bank Neo Commerce'),
    ('NOBU', 'Bank Nationalnobu'),
    ('NTB_SYARIAH', 'Bank NTB Syariah'),
    ('NTT', 'Bank NTT'),
    ('OKE', 'Bank Oke Indonesia'),
    ('PANIN_SYARIAH', 'Bank Panin Dubai Syariah'),
    ('PAPUA', 'Bank Papua'),
    ('QNB', 'Bank QNB Indonesia'),
    ('RAYA', 'Bank Raya Indonesia'),
    ('RESONA', 'Bank Resona Perdania'),
    ('RIAU_KEPRI', 'Bank Riau Kepri Syariah'),
    ('SAHABAT_SAMPOERNA', 'Bank Sahabat Sampoerna'),
    ('SAQU', 'Bank Saqu'),
    ('SBI', 'Bank SBI Indonesia'),
    ('SHINHAN', 'Bank Shinhan Indonesia'),
    ('SINARMAS', 'Bank Sinarmas'),
    ('STANCHART', 'Standard Chartered Bank'),
    ('SULSELBAR', 'Bank Sulselbar'),
    ('SULTENG', 'Bank Sulteng'),
    ('SULTRA', 'Bank Sultra'),
    ('SULUTGO', 'Bank SulutGo'),
    ('SUMSEL_BABEL', 'Bank Sumsel Babel'),
    ('SUMUT', 'Bank Sumut'),
    ('SUPERBANK', 'Superbank Indonesia'),
    ('UOB', 'Bank UOB Indonesia'),
    ('VICTORIA', 'Bank Victoria International'),
    ('VICTORIA_SYARIAH', 'Bank Victoria Syariah'),
    ('WOORI', 'Bank Woori Saudara')
ON CONFLICT (code) DO NOTHING;

-- Kode bank di luar Indonesia diawali kode negaranya, karena beberapa bank (ANZ, MUFG, Mizuho) ada di lebih dari satu negara.
ALTER TABLE banks ADD COLUMN IF NOT EXISTS country varchar(8) NOT NULL DEFAULT 'ID';
INSERT INTO banks (code, name, country) VALUES
    ('AU_AMP', 'AMP Bank', 'AU'),
    ('AU_ANZ', 'ANZ', 'AU'),
    ('AU_BANKWEST', 'Bankwest', 'AU'),
    ('AU_BENDIGO', 'Bendigo Bank', 'AU'),
    ('AU_BOM', 'Bank of Melbourne', 'AU'),
    ('AU_BOQ', 'Bank of Queensland', 'AU'),
    ('AU_BSA', 'BankSA', 'AU'),
    ('AU_CBA', 'Commonwealth Bank', 'AU'),
    ('AU_GSB', 'Great Southern Bank', 'AU'),
    ('AU_HSBC', 'HSBC Australia', 'AU'),
    ('AU_ING', 'ING Australia', 'AU'),
    ('AU_MACQUARIE', 'Macquarie Bank', 'AU'),
    ('AU_ME', 'ME Bank', 'AU'),
    ('AU_NAB', 'National Australia Bank (NAB)', 'AU'),
    ('AU_STGEORGE', 'St.George Bank', 'AU'),
    ('AU_SUNCORP', 'Suncorp Bank', 'AU'),
    ('AU_UBANK', 'ubank', 'AU'),
    ('AU_WESTPAC', 'Westpac', 'AU'),
    ('JP_AEON', 'イオン銀行 (AEON Bank)', 'JP'),
    ('JP_AUJIBUN', 'auじぶん銀行 (au Jibun Bank)', 'JP'),
    ('JP_FUKUOKA', '福岡銀行 (Bank of Fukuoka)', 'JP'),
    ('JP_MIZUHO', 'みずほ銀行 (Mizuho Bank)', 'JP'),
    ('JP_MUFG', '三菱UFJ銀行 (MUFG Bank)', 'JP'),
    ('JP_PAYPAY', 'PayPay銀行 (PayPay Bank)', 'JP'),
    ('JP_RAKUTEN', '楽天銀行 (Rakuten Bank)', 'JP'),
    ('JP_RESONA', 'りそな銀行 (Resona Bank)', 'JP'),
    ('JP_SAITAMA', '埼玉りそな銀行 (Saitama Resona Bank)', 'JP'),
    ('JP_SBI', '住信SBIネット銀行 (SBI Sumishin Net Bank)', 'JP'),
    ('JP_SBISHINSEI', 'SBI新生銀行 (SBI Shinsei Bank)', 'JP'),
    ('JP_SEVEN', 'セブン銀行 (Seven Bank)', 'JP'),
    ('JP_SMBC', '三井住友銀行 (SMBC)', 'JP'),
    ('JP_SONY', 'ソニー銀行 (Sony Bank)', 'JP'),
    ('JP_YOKOHAMA', '横浜銀行 (Bank of Yokohama)', 'JP'),
    ('JP_YUCHO', 'ゆうちょ銀行 (Japan Post Bank)', 'JP')
ON CONFLICT (code) DO NOTHING;

CREATE TABLE IF NOT EXISTS user_bank_accounts (
    id                  uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             uuid         NOT NULL REFERENCES users (id),
    bank_code           varchar(32)  NOT NULL REFERENCES banks (code),
    account_number      varchar(64)  NOT NULL,
    account_holder_name varchar(160) NOT NULL,
    is_verified         boolean      NOT NULL DEFAULT false,
    is_primary          boolean      NOT NULL DEFAULT true,
    provider_ref        text,
    created_at          timestamptz  NOT NULL DEFAULT now(),
    UNIQUE (user_id, bank_code, account_number)
);
CREATE UNIQUE INDEX IF NOT EXISTS user_bank_accounts_one_primary ON user_bank_accounts (user_id) WHERE is_primary;

-- Saldo per mata uang, karena refund dari space di Sydney berupa dolar dan tidak dikonversi.
-- users.customer_balance tidak dipakai lagi; isinya disalin ke sini sekali.
CREATE TABLE IF NOT EXISTS customer_balances (
    user_id  uuid   NOT NULL REFERENCES users (id),
    currency text   NOT NULL CHECK (currency IN ('IDR', 'AUD', 'JPY')),
    balance  bigint NOT NULL CHECK (balance >= 0),
    PRIMARY KEY (user_id, currency)
);
INSERT INTO customer_balances (user_id, currency, balance)
SELECT id, 'IDR', customer_balance FROM users WHERE customer_balance > 0 ON CONFLICT DO NOTHING;
ALTER TABLE balance_transactions ADD COLUMN IF NOT EXISTS currency text NOT NULL DEFAULT 'IDR' CHECK (currency IN ('IDR', 'AUD', 'JPY'));

-- Kontak resmi brand, hanya untuk customer yang booking-nya sudah dibayar. phone dan email di atas tetap pribadi.
ALTER TABLE users
    ADD COLUMN IF NOT EXISTS owner_contact_phone varchar(32),
    ADD COLUMN IF NOT EXISTS owner_contact_email varchar(150);

-- Link atur ulang password. Satu link per akun; yang disimpan hash-nya. email mencegah link lama berlaku setelah email diganti.
CREATE TABLE IF NOT EXISTS password_resets (
    user_id    uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    token_hash text        NOT NULL UNIQUE,
    email      text        NOT NULL,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- Admin hanya boleh login di satu perangkat: token admin dengan ID sesi selain ini ditolak.
ALTER TABLE users ADD COLUMN IF NOT EXISTS active_session text;

-- Kode sekali pakai sebelum login (masuk, reset password, browser baru). code_hash adalah HMAC-SHA256.
CREATE TABLE IF NOT EXISTS auth_codes (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    purpose    varchar(16) NOT NULL CHECK (purpose IN ('login', 'reset', 'device')),
    channel    varchar(16) NOT NULL CHECK (channel IN ('email', 'whatsapp')),
    code_hash  text        NOT NULL,
    expires_at timestamptz NOT NULL,
    used_at    timestamptz,
    attempts   int         NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS auth_codes_user_idx ON auth_codes (user_id, purpose, created_at DESC);

-- Aktivitas terakhir sesi admin, untuk auto logout saat idle.
ALTER TABLE users ADD COLUMN IF NOT EXISTS session_seen_at timestamptz;

-- PIN transaksi (bcrypt). Kode email juga dipakai untuk membuatnya.
ALTER TABLE users ADD COLUMN IF NOT EXISTS pin_hash text;
ALTER TABLE auth_codes DROP CONSTRAINT IF EXISTS auth_codes_purpose_check;
ALTER TABLE auth_codes ADD CONSTRAINT auth_codes_purpose_check CHECK (purpose IN ('login', 'reset', 'device', 'pin'));

-- Riwayat perubahan. Dicatat trigger, jadi semua jalur perubahan tercatat tanpa bergantung pada kode aplikasi.
-- changes: {kolom: [sebelum, sesudah]}; null berarti nilainya rahasia dan hanya dicatat bahwa ia berubah.
CREATE TABLE IF NOT EXISTS change_history (
    id         bigserial PRIMARY KEY,
    entity     text        NOT NULL,
    row_id     text        NOT NULL DEFAULT '',
    action     text        NOT NULL,
    actor_id   text        NOT NULL DEFAULT '', -- kosong berarti sistem, atau pengunjung tanpa login
    actor_role text        NOT NULL DEFAULT '',
    owners     text[]      NOT NULL DEFAULT '{}', -- selain admin, hanya mereka yang boleh melihatnya
    changes    jsonb       NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS change_history_owners_idx ON change_history USING gin (owners);

-- Argumen: kolom pemilik, kolom yang dicatat, kolom rahasia. Kolom pemilik "space_id" diterjemahkan ke pemilik space-nya.
CREATE OR REPLACE FUNCTION record_change() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    o     jsonb := CASE WHEN TG_OP = 'INSERT' THEN '{}'::jsonb ELSE to_jsonb(OLD) END;
    n     jsonb := CASE WHEN TG_OP = 'DELETE' THEN '{}'::jsonb ELSE to_jsonb(NEW) END;
    diff  jsonb := '{}';
    who   text[] := '{}';
    actor text := coalesce(current_setting('app.actor', true), '');
    col   text;
    v     text;
BEGIN
    FOREACH col IN ARRAY string_to_array(TG_ARGV[1], ',') LOOP
        CONTINUE WHEN coalesce(o -> col, 'null') = coalesce(n -> col, 'null');
        IF col = ANY (string_to_array(TG_ARGV[2], ',')) THEN
            diff := diff || jsonb_build_object(col, NULL);
        ELSIF col = 'account_number' THEN
            diff := diff || jsonb_build_object(col, jsonb_build_array('••••' || right(o ->> col, 4), '••••' || right(n ->> col, 4)));
        ELSE
            diff := diff || jsonb_build_object(col, jsonb_build_array(o -> col, n -> col));
        END IF;
    END LOOP;
    IF diff = '{}' THEN
        RETURN NULL;
    END IF;
    FOREACH col IN ARRAY string_to_array(TG_ARGV[0], ',') LOOP
        v := coalesce(n ->> col, o ->> col);
        IF col = 'space_id' THEN
            SELECT provider_id::text INTO v FROM spaces WHERE id = v::uuid;
        END IF;
        IF v IS NOT NULL THEN
            who := who || v;
        END IF;
    END LOOP;
    INSERT INTO change_history (entity, row_id, action, actor_id, actor_role, owners, changes)
    VALUES (TG_TABLE_NAME, coalesce(n ->> 'id', o ->> 'id', ''), lower(TG_OP), split_part(actor, '|', 1), split_part(actor, '|', 2), who, diff);
    RETURN NULL;
END $$;

CREATE OR REPLACE FUNCTION keep_history() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'riwayat perubahan tidak boleh diubah atau dihapus';
END $$;
CREATE OR REPLACE TRIGGER change_history_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON change_history
    FOR EACH STATEMENT EXECUTE FUNCTION keep_history();
ALTER TABLE users ADD COLUMN IF NOT EXISTS residential_address varchar(500);
CREATE OR REPLACE TRIGGER users_history AFTER INSERT OR UPDATE OR DELETE ON users
    FOR EACH ROW EXECUTE FUNCTION record_change('id',
    'full_name,username,email,phone,location,residential_address,role,is_active,is_verified,is_spaceowner,display_name,owner_display_name,owner_contact_phone,owner_contact_email,deleted_at,password_hash,pin_hash',
    'password_hash,pin_hash,full_name,username,email,phone,location,residential_address,display_name,owner_display_name,owner_contact_phone,owner_contact_email');
CREATE OR REPLACE TRIGGER kyc_verifications_history AFTER INSERT OR UPDATE OR DELETE ON kyc_verifications
    FOR EACH ROW EXECUTE FUNCTION record_change('user_id',
    'status,rejection_reason,document_type,country', '');
CREATE OR REPLACE TRIGGER user_bank_accounts_history AFTER INSERT OR UPDATE OR DELETE ON user_bank_accounts
    FOR EACH ROW EXECUTE FUNCTION record_change('user_id',
    'bank_code,account_number,account_holder_name,is_primary,is_verified', 'account_holder_name');

-- Nilai data pribadi yang terlanjur tercatat dihapus, supaya akun yang dihapus tidak tertinggal di riwayat. Aman diulang.
DO $$
DECLARE
    keys constant text[] := ARRAY['full_name', 'username', 'email', 'phone', 'location', 'display_name', 'owner_display_name',
        'owner_contact_phone', 'owner_contact_email', 'account_holder_name'];
BEGIN
    IF EXISTS (SELECT 1 FROM change_history h, jsonb_each(h.changes) c WHERE h.entity IN ('users', 'user_bank_accounts') AND c.key = ANY (keys) AND c.value <> 'null') THEN
        ALTER TABLE change_history DISABLE TRIGGER change_history_immutable;
        UPDATE change_history h SET changes = (SELECT jsonb_object_agg(c.key, CASE WHEN c.key = ANY (keys) THEN 'null'::jsonb ELSE c.value END) FROM jsonb_each(h.changes) c)
            WHERE h.entity IN ('users', 'user_bank_accounts') AND h.changes ?| keys;
        ALTER TABLE change_history ENABLE TRIGGER change_history_immutable;
    END IF;
END $$;

-- Dompet (PAY-02, PAY-04). Semua perubahan saldo tercatat di balance_transactions.
ALTER TABLE balance_transactions DROP CONSTRAINT IF EXISTS balance_transactions_type_check;
ALTER TABLE balance_transactions ADD CONSTRAINT balance_transactions_type_check
    CHECK (type IN ('REFUND_CREDIT', 'BOOKING_DEBIT', 'TOPUP', 'WITHDRAWAL', 'WITHDRAWAL_RETURN', 'TALENT_VERIFICATION'));
-- Satu booking hanya bisa dibayar sekali dari saldo.
CREATE UNIQUE INDEX IF NOT EXISTS balance_transactions_one_debit ON balance_transactions (booking_id) WHERE type = 'BOOKING_DEBIT';
-- Booking yang pembayaran saldonya sudah dibatalkan: pemotongan yang terlambat datang ditolak.
CREATE TABLE IF NOT EXISTS balance_voids (
    booking_id uuid        PRIMARY KEY,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS balance_topups (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     uuid        NOT NULL REFERENCES users (id),
    currency    text        NOT NULL CHECK (currency IN ('IDR', 'AUD', 'JPY')),
    amount      bigint      NOT NULL CHECK (amount > 0),
    status      text        NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'PAID', 'FAILED')),
    payment_ref text,
    created_at  timestamptz NOT NULL DEFAULT now(),
    paid_at     timestamptz
);
CREATE INDEX IF NOT EXISTS balance_topups_user_idx ON balance_topups (user_id, created_at DESC);

-- Rekeningnya disalin, supaya pengajuan tetap utuh walau rekeningnya dihapus sesudahnya.
CREATE TABLE IF NOT EXISTS withdrawals (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         uuid        NOT NULL REFERENCES users (id),
    currency        text        NOT NULL CHECK (currency IN ('IDR', 'AUD', 'JPY')),
    amount          bigint      NOT NULL CHECK (amount > 0),
    fee             bigint      NOT NULL DEFAULT 0 CHECK (fee >= 0),
    bank_name       text        NOT NULL,
    account_number  text        NOT NULL,
    account_holder  text        NOT NULL,
    status          text        NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'PROCESSING', 'PAID', 'REJECTED')),
    note            text        NOT NULL DEFAULT '',
    idempotency_key text        NOT NULL,
    decided_by      uuid REFERENCES users (id),
    created_at      timestamptz NOT NULL DEFAULT now(),
    decided_at      timestamptz,
    UNIQUE (user_id, idempotency_key)
);
CREATE INDEX IF NOT EXISTS withdrawals_status_idx ON withdrawals (status, created_at);
CREATE OR REPLACE TRIGGER withdrawals_history AFTER INSERT OR UPDATE OR DELETE ON withdrawals
    FOR EACH ROW EXECUTE FUNCTION record_change('user_id', 'currency,amount,status,bank_name,account_number,note', '');

-- Malaysia dan Singapura: perlebar daftar di CHECK yang sudah ada. Aman diulang.
DO $$
DECLARE
    c record;
    def text;
BEGIN
    FOR c IN SELECT conrelid::regclass AS tbl, conname, pg_get_constraintdef(oid) AS def FROM pg_constraint
             WHERE contype = 'c' AND connamespace = current_schema()::regnamespace LOOP
        def := c.def;
        IF def LIKE '%''JPY''%' AND def NOT LIKE '%''SGD''%' THEN
            def := regexp_replace(def, ', ''JPY''::(text|character varying)', ', ''JPY''::\1, ''MYR''::\1, ''SGD''::\1');
        END IF;
        IF def LIKE '%''JP''%' AND def NOT LIKE '%''SG''%' THEN
            def := regexp_replace(def, ', ''JP''::(text|character varying)', ', ''JP''::\1, ''MY''::\1, ''SG''::\1');
        END IF;
        IF def LIKE '%''RESIDENCE_CARD''%' AND def NOT LIKE '%''MYKAD''%' THEN
            def := regexp_replace(def, ', ''RESIDENCE_CARD''::(text|character varying)', ', ''RESIDENCE_CARD''::\1, ''MYKAD''::\1, ''NRIC''::\1');
        END IF;
        IF def <> c.def THEN
            EXECUTE format('ALTER TABLE %s DROP CONSTRAINT %I, ADD CONSTRAINT %I %s', c.tbl, c.conname, c.conname, def);
        END IF;
    END LOOP;
END $$;

INSERT INTO banks (code, name, country) VALUES
    ('MY_AFFIN', 'Affin Bank', 'MY'), ('MY_ALLIANCE', 'Alliance Bank', 'MY'), ('MY_AMBANK', 'AmBank', 'MY'),
    ('MY_BANKISLAM', 'Bank Islam', 'MY'), ('MY_BANKRAKYAT', 'Bank Rakyat', 'MY'), ('MY_BSN', 'Bank Simpanan Nasional', 'MY'),
    ('MY_CIMB', 'CIMB Bank', 'MY'), ('MY_HLB', 'Hong Leong Bank', 'MY'), ('MY_HSBC', 'HSBC Malaysia', 'MY'), ('MY_MAYBANK', 'Maybank', 'MY'),
    ('MY_PUBLIC', 'Public Bank', 'MY'), ('MY_RHB', 'RHB Bank', 'MY'), ('MY_UOB', 'UOB Malaysia', 'MY'),
    ('SG_CIMB', 'CIMB Singapore', 'SG'), ('SG_CITI', 'Citibank Singapore', 'SG'), ('SG_DBS', 'DBS / POSB', 'SG'), ('SG_HSBC', 'HSBC Singapore', 'SG'),
    ('SG_MAYBANK', 'Maybank Singapore', 'SG'), ('SG_OCBC', 'OCBC Bank', 'SG'), ('SG_SC', 'Standard Chartered Singapore', 'SG'), ('SG_UOB', 'UOB', 'SG')
ON CONFLICT (code) DO NOTHING;

-- Jasa & Talent: profil, portofolio, paket harga tetap, dan permintaan job. Tanpa pembayaran di platform.
ALTER TABLE users ADD COLUMN IF NOT EXISTS is_talent boolean NOT NULL DEFAULT false;
CREATE TABLE IF NOT EXISTS talent_profiles (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id          uuid         NOT NULL UNIQUE REFERENCES users (id),
    slug             text         NOT NULL UNIQUE,
    name             varchar(80)  NOT NULL,
    headline         varchar(120) NOT NULL DEFAULT '',
    bio              text         NOT NULL DEFAULT '',
    photo_url        text         NOT NULL DEFAULT '',
    categories       text[]       NOT NULL DEFAULT '{}',
    cities           text[]       NOT NULL DEFAULT '{}',
    availability     text         NOT NULL DEFAULT 'AVAILABLE' CHECK (availability IN ('AVAILABLE', 'FULL')),
    status           text         NOT NULL DEFAULT 'DRAFT' CHECK (status IN ('DRAFT', 'PENDING', 'PUBLISHED', 'REJECTED', 'HIDDEN')),
    rejection_reason text         NOT NULL DEFAULT '',
    created_at       timestamptz  NOT NULL DEFAULT now(),
    updated_at       timestamptz  NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS talent_portfolio (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    profile_id uuid         NOT NULL REFERENCES talent_profiles (id) ON DELETE CASCADE,
    media_url  text         NOT NULL,
    media_type text         NOT NULL CHECK (media_type IN ('IMAGE', 'LINK')),
    caption    varchar(120) NOT NULL DEFAULT '',
    created_at timestamptz  NOT NULL DEFAULT now()
);
-- Paket yang dihapus hanya dinonaktifkan, karena job lama masih merujuknya.
CREATE TABLE IF NOT EXISTS talent_packages (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    profile_id     uuid        NOT NULL REFERENCES talent_profiles (id) ON DELETE CASCADE,
    title          varchar(80) NOT NULL,
    description    text        NOT NULL DEFAULT '',
    price          bigint      NOT NULL CHECK (price > 0),
    currency       char(3)     NOT NULL,
    duration_hours int         NOT NULL CHECK (duration_hours BETWEEN 1 AND 72),
    is_active      boolean     NOT NULL DEFAULT true,
    created_at     timestamptz NOT NULL DEFAULT now()
);
-- title, price, currency, dan durasi disalin dari paket saat diajukan.
CREATE TABLE IF NOT EXISTS talent_jobs (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    profile_id       uuid         NOT NULL REFERENCES talent_profiles (id),
    package_id       uuid         NOT NULL REFERENCES talent_packages (id),
    customer_id      uuid         NOT NULL REFERENCES users (id),
    title            varchar(80)  NOT NULL,
    price            bigint       NOT NULL,
    currency         char(3)      NOT NULL,
    duration_hours   int          NOT NULL,
    job_date         date         NOT NULL,
    location         varchar(200) NOT NULL DEFAULT '',
    note             text         NOT NULL DEFAULT '',
    status           text         NOT NULL DEFAULT 'REQUESTED' CHECK (status IN ('REQUESTED', 'CONFIRMED', 'COMPLETED', 'REJECTED', 'CANCELLED')),
    rejection_reason text         NOT NULL DEFAULT '',
    created_at       timestamptz  NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS talent_jobs_customer_idx ON talent_jobs (customer_id, created_at DESC);
CREATE INDEX IF NOT EXISTS talent_jobs_profile_idx ON talent_jobs (profile_id, created_at DESC);
-- Satu permintaan terbuka per paket dan tanggal, supaya tombol yang ditekan dua kali tidak membuat dua job.
CREATE UNIQUE INDEX IF NOT EXISTS talent_jobs_open_key ON talent_jobs (package_id, customer_id, job_date) WHERE status IN ('REQUESTED', 'CONFIRMED');

-- Chat talent memakai tabel chat yang sama: tanpa space, owner_id adalah akun talent.
ALTER TABLE conversations ADD COLUMN IF NOT EXISTS kind text NOT NULL DEFAULT 'space' CHECK (kind IN ('space', 'talent'));
ALTER TABLE conversations ALTER COLUMN space_id DROP NOT NULL;
ALTER TABLE conversations DROP CONSTRAINT IF EXISTS conversations_space_check;
ALTER TABLE conversations ADD CONSTRAINT conversations_space_check CHECK ((kind = 'space') = (space_id IS NOT NULL));
CREATE UNIQUE INDEX IF NOT EXISTS conversations_talent_key ON conversations (customer_id, owner_id) WHERE kind = 'talent';

-- Badge verified talent: opsional, berbayar, berlaku satu tahun. Terpisah dari KYC, dan profil tetap tayang tanpanya.
ALTER TABLE talent_profiles ADD COLUMN IF NOT EXISTS verified_until timestamptz;
-- Tarif per mata uang yang diubah admin. Yang belum diubah memakai nilai bawaan di kode.
CREATE TABLE IF NOT EXISTS talent_fees (
    currency   text        PRIMARY KEY,
    amount     bigint      NOT NULL CHECK (amount > 0),
    updated_by uuid        NOT NULL REFERENCES users (id),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- Ulasan talent: satu per customer per talent, jadi poin selalu datang dari customer yang berbeda.
CREATE TABLE IF NOT EXISTS talent_reviews (
    profile_id  uuid        NOT NULL REFERENCES talent_profiles (id) ON DELETE CASCADE,
    customer_id uuid        NOT NULL REFERENCES users (id),
    job_id      uuid        NOT NULL REFERENCES talent_jobs (id),
    rating      int         NOT NULL CHECK (rating BETWEEN 1 AND 5),
    comment     text        NOT NULL DEFAULT '',
    updated_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (profile_id, customer_id)
);
-- Moderasi: ulasan yang disembunyikan admin tidak tampil dan tidak dihitung poinnya.
ALTER TABLE talent_reviews ADD COLUMN IF NOT EXISTS hidden boolean NOT NULL DEFAULT false;
ALTER TABLE talent_reviews ADD COLUMN IF NOT EXISTS hidden_reason text NOT NULL DEFAULT '';
ALTER TABLE talent_reviews ADD COLUMN IF NOT EXISTS hidden_by uuid REFERENCES users (id);
-- Pengingat badge verified yang sudah dikirim: 0 belum, 1 tinggal 30 hari, 2 tinggal 7 hari, 3 sudah habis.
ALTER TABLE talent_profiles ADD COLUMN IF NOT EXISTS verified_reminder smallint NOT NULL DEFAULT 0;

-- Sertifikasi keahlian: dikirim talent, diputuskan admin. Satu saja yang disetujui memberi badge Certified.
-- file_name ada di penyimpanan privat: hanya pemilik dan admin yang bisa membukanya.
CREATE TABLE IF NOT EXISTS talent_certificates (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    profile_id       uuid         NOT NULL REFERENCES talent_profiles (id) ON DELETE CASCADE,
    title            varchar(120) NOT NULL,
    issuer           varchar(120) NOT NULL,
    file_name        text         NOT NULL,
    status           text         NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'APPROVED', 'REJECTED')),
    rejection_reason text         NOT NULL DEFAULT '',
    reviewed_by      uuid REFERENCES users (id),
    created_at       timestamptz  NOT NULL DEFAULT now()
);
-- Poin: bintang 5 = 10, 4 = 5, 3 = 0, 2 = -5, 1 = -10. Top talent adalah 20% talent tayang dengan poin tertinggi
-- (yang seri di batas ikut), dan poinnya harus di atas nol.
CREATE OR REPLACE VIEW talent_scores AS
WITH score AS (
    SELECT p.id AS profile_id,
           COALESCE(sum(CASE r.rating WHEN 5 THEN 10 WHEN 4 THEN 5 WHEN 2 THEN -5 WHEN 1 THEN -10 ELSE 0 END), 0)::bigint AS points,
           count(r.rating) AS reviews,
           COALESCE(round(avg(r.rating), 1), 0)::float8 AS rating,
           (p.status = 'PUBLISHED' AND u.is_active) AS listed,
           EXISTS (SELECT 1 FROM talent_certificates c WHERE c.profile_id = p.id AND c.status = 'APPROVED') AS is_certified
    FROM talent_profiles p JOIN users u ON u.id = p.user_id LEFT JOIN talent_reviews r ON r.profile_id = p.id AND NOT r.hidden
    GROUP BY p.id, u.is_active
)
SELECT profile_id, points, reviews, rating,
       listed AND points > 0 AND rank() OVER (PARTITION BY listed ORDER BY points DESC) <= ceil(count(*) OVER (PARTITION BY listed) * 0.2) AS is_top,
       is_certified
FROM score;

-- Kategori tiket bantuan untuk Jasa & Talent.
ALTER TABLE support_tickets DROP CONSTRAINT IF EXISTS support_tickets_category_check;
ALTER TABLE support_tickets ADD CONSTRAINT support_tickets_category_check CHECK (category IN ('booking', 'payment', 'refund', 'account', 'talent', 'other'));

-- Community Hub: customer berkelompok, diajukan ke admin, lalu tampil di /community.
CREATE TABLE IF NOT EXISTS communities (
    id               uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    name             varchar(80)  NOT NULL,
    slug             text         NOT NULL UNIQUE,
    description      text         NOT NULL,
    city             varchar(80)  NOT NULL,
    category         varchar(20)  NOT NULL CHECK (category IN ('photography', 'music', 'craft', 'dance', 'podcast', 'other')),
    cover_image_url  text         NOT NULL DEFAULT '',
    invite_url       text         NOT NULL DEFAULT '',
    platform         varchar(10)  NOT NULL DEFAULT 'other' CHECK (platform IN ('whatsapp', 'discord', 'telegram', 'other')),
    created_by       uuid         NOT NULL REFERENCES users (id),
    status           varchar(20)  NOT NULL DEFAULT 'DRAFT' CHECK (status IN ('DRAFT', 'PENDING_APPROVAL', 'APPROVED', 'REJECTED')),
    rejection_reason text,
    approved_at      timestamptz,
    reviewed_by      uuid REFERENCES users (id),
    -- Kode di link undangan; siapa pun yang memegangnya bisa bergabung.
    invite_code      text         NOT NULL UNIQUE DEFAULT replace(gen_random_uuid()::text, '-', ''),
    -- Jatah email undangan per hari.
    invites_day      date,
    invites_sent     int          NOT NULL DEFAULT 0,
    created_at       timestamptz  NOT NULL DEFAULT now(),
    updated_at       timestamptz  NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS communities_name_idx ON communities (lower(name));
CREATE INDEX IF NOT EXISTS communities_status_idx ON communities (status, approved_at DESC);

CREATE TABLE IF NOT EXISTS community_members (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    community_id uuid        NOT NULL REFERENCES communities (id) ON DELETE CASCADE,
    user_id      uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role         varchar(6)  NOT NULL CHECK (role IN ('LEADER', 'MEMBER')),
    joined_at    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (community_id, user_id)
);
CREATE INDEX IF NOT EXISTS community_members_user_idx ON community_members (user_id);

-- Perlindungan data identitas (UU PDP). File di penyimpanan privat dienkripsi; id_number hanya berisi empat digit terakhir,
-- nomor lengkapnya terenkripsi selama diperiksa, dan hash-nya dipakai untuk menemukan nomor yang sama.
ALTER TABLE kyc_verifications ADD COLUMN IF NOT EXISTS id_number_hash text NOT NULL DEFAULT '';
ALTER TABLE kyc_verifications ADD COLUMN IF NOT EXISTS id_number_encrypted text NOT NULL DEFAULT '';
ALTER TABLE kyc_verifications ADD COLUMN IF NOT EXISTS files_purge_requested_at timestamptz;
ALTER TABLE kyc_verifications ADD COLUMN IF NOT EXISTS file_deleted_at timestamptz;
CREATE INDEX IF NOT EXISTS kyc_verifications_number_idx ON kyc_verifications (id_number_hash);

-- Jejak audit akses identitas. admin_user_id kosong berarti dikerjakan sistem.
CREATE TABLE IF NOT EXISTS ktp_access_logs (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    verification_id uuid REFERENCES kyc_verifications (id) ON DELETE SET NULL,
    admin_user_id   uuid REFERENCES users (id),
    action          varchar(16) NOT NULL CHECK (action IN ('VIEW_KTP', 'APPROVE', 'REJECT', 'DELETE_FILE')),
    ip_address      varchar(64) NOT NULL DEFAULT '',
    accessed_at     timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE ktp_access_logs ADD COLUMN IF NOT EXISTS case_number text NOT NULL DEFAULT '';
ALTER TABLE ktp_access_logs ADD COLUMN IF NOT EXISTS reason      text NOT NULL DEFAULT '';
ALTER TABLE ktp_access_logs DROP CONSTRAINT IF EXISTS ktp_access_logs_action_check;
ALTER TABLE ktp_access_logs ADD CONSTRAINT ktp_access_logs_action_check CHECK (action IN ('VIEW_KTP', 'VIEW_ARCHIVE', 'APPROVE', 'REJECT', 'DELETE_FILE'));
CREATE INDEX IF NOT EXISTS ktp_access_logs_verification_idx ON ktp_access_logs (verification_id, accessed_at);

-- Kemampuan mitra: menyewakan space, menyelenggarakan event, dan memandu experience diaktifkan sendiri-sendiri.
-- Status KYC tidak disalin ke sini, dibaca langsung dari kyc_verifications supaya tidak basi.
CREATE TABLE IF NOT EXISTS partner_capabilities (
    user_id              uuid        PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    can_list_spaces      boolean     NOT NULL DEFAULT false,
    can_host_events      boolean     NOT NULL DEFAULT false,
    can_host_experiences boolean     NOT NULL DEFAULT false,
    updated_at           timestamptz NOT NULL DEFAULT now()
);
-- Space owner lama tetap bisa melakukan semua yang selama ini bisa. Mitra baru selalu punya baris sendiri sejak diaktifkan.
INSERT INTO partner_capabilities (user_id, can_list_spaces, can_host_events, can_host_experiences)
SELECT id, true, true, true FROM users WHERE (is_spaceowner OR role = 'spaceowner') AND deleted_at IS NULL
ON CONFLICT (user_id) DO NOTHING;

-- Tata kelola komunitas: pendiri dan leader, permintaan bergabung, serta webhook Discord atau Slack.
ALTER TABLE community_members ALTER COLUMN role TYPE varchar(10);
ALTER TABLE community_members DROP CONSTRAINT IF EXISTS community_members_role_check;
ALTER TABLE community_members ADD CONSTRAINT community_members_role_check CHECK (role IN ('FOUNDER', 'LEADER', 'MEMBER'));
UPDATE community_members m SET role = 'FOUNDER' FROM communities c WHERE c.id = m.community_id AND m.user_id = c.created_by AND m.role = 'LEADER';
-- Anggota yang sudah ada dianggap disetujui; baris baru menunggu persetujuan kecuali diisi lain.
ALTER TABLE community_members ADD COLUMN IF NOT EXISTS status varchar(10) NOT NULL DEFAULT 'APPROVED' CHECK (status IN ('PENDING', 'APPROVED', 'REJECTED'));
ALTER TABLE community_members ALTER COLUMN status SET DEFAULT 'PENDING';
ALTER TABLE community_members ADD COLUMN IF NOT EXISTS join_message text;
ALTER TABLE community_members ADD COLUMN IF NOT EXISTS reviewed_by uuid REFERENCES users (id) ON DELETE SET NULL;
ALTER TABLE community_members ADD COLUMN IF NOT EXISTS reviewed_at timestamptz;
ALTER TABLE communities ADD COLUMN IF NOT EXISTS external_webhook_url text;
ALTER TABLE communities ADD COLUMN IF NOT EXISTS webhook_platform varchar(8) NOT NULL DEFAULT 'NONE' CHECK (webhook_platform IN ('NONE', 'DISCORD', 'SLACK'));
ALTER TABLE communities DROP CONSTRAINT IF EXISTS communities_platform_check;
ALTER TABLE communities ADD CONSTRAINT communities_platform_check CHECK (platform IN ('whatsapp', 'discord', 'slack', 'telegram', 'other'));

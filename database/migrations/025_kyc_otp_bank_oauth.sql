BEGIN;

-- Verifikasi email dan WhatsApp. Nilainya dikosongkan lagi kalau email atau nomornya diganti.
ALTER TABLE users ADD COLUMN IF NOT EXISTS email_verified_at timestamptz;
ALTER TABLE users ADD COLUMN IF NOT EXISTS phone_verified_at timestamptz;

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
    nik              varchar(32) NOT NULL CHECK (nik ~ '^[0-9]{16}$'),
    ktp_image_url    text        NOT NULL,
    selfie_ktp_url   text        NOT NULL,
    photo_360_url    text        NOT NULL, -- JSON array: depan, kiri, kanan
    status           varchar(24) NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'VERIFIED', 'REJECTED')),
    rejection_reason text,
    reviewed_by      uuid REFERENCES users (id),
    submitted_at     timestamptz NOT NULL DEFAULT now(),
    reviewed_at      timestamptz
);
CREATE INDEX IF NOT EXISTS kyc_verifications_user_idx ON kyc_verifications (user_id, submitted_at DESC);
CREATE INDEX IF NOT EXISTS kyc_verifications_status_idx ON kyc_verifications (status, submitted_at);
-- Pengajuan baru hanya boleh setelah yang lama ditolak.
CREATE UNIQUE INDEX IF NOT EXISTS kyc_verifications_one_active ON kyc_verifications (user_id) WHERE status <> 'REJECTED';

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

COMMIT;

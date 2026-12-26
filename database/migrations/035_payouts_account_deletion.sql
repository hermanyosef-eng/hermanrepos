BEGIN;

-- Saldo owner = pendapatan bersih dari booking yang sudah selesai (dihitung dari bookings) dikurangi withdrawn.
-- Baris ini dikunci FOR UPDATE setiap kali saldo ditarik atau dikembalikan. Mata uang berbeda tidak dijumlahkan.
CREATE TABLE owner_wallets (
    owner_id  uuid   NOT NULL REFERENCES users (id),
    currency  text   NOT NULL CHECK (currency IN ('IDR', 'AUD', 'JPY')),
    withdrawn bigint NOT NULL DEFAULT 0 CHECK (withdrawn >= 0),
    PRIMARY KEY (owner_id, currency)
);

-- Rekening disalin saat pengajuan dibuat, jadi mengganti rekening tidak mengubah tujuan payout yang sedang diproses.
CREATE TABLE payout_requests (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id       uuid         NOT NULL REFERENCES users (id),
    bank_name      varchar(64)  NOT NULL,
    account_number varchar(64)  NOT NULL,
    account_holder varchar(120) NOT NULL,
    currency       text         NOT NULL DEFAULT 'IDR' CHECK (currency IN ('IDR', 'AUD', 'JPY')),
    amount         bigint       NOT NULL CHECK (amount > 0),
    status         varchar(20)  NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'PROCESSING', 'PAID', 'REJECTED')),
    admin_note     text,
    processed_by   uuid         REFERENCES users (id),
    processed_at   timestamptz,
    created_at     timestamptz  NOT NULL DEFAULT now()
);
CREATE INDEX payout_requests_owner_idx ON payout_requests (owner_id, created_at DESC);
CREATE INDEX payout_requests_status_idx ON payout_requests (status, created_at);

-- Terisi berarti pemiliknya menghapus akun dan data pribadinya sudah dianonimkan.
ALTER TABLE users ADD COLUMN IF NOT EXISTS deleted_at timestamptz;

COMMIT;

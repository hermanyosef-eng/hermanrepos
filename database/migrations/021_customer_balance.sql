BEGIN;

-- Saldo customer dari refund. Terpisah dari pendapatan dan payout space owner, yang dihitung dari tabel bookings.
ALTER TABLE users ADD COLUMN IF NOT EXISTS customer_balance bigint NOT NULL DEFAULT 0 CHECK (customer_balance >= 0);

-- amount selalu positif; arah uangnya ditentukan type. balance_after adalah saldo setelah mutasi ini.
CREATE TABLE IF NOT EXISTS balance_transactions (
    id            uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       uuid        NOT NULL REFERENCES users (id),
    type          text        NOT NULL CHECK (type IN ('REFUND_CREDIT', 'BOOKING_DEBIT', 'TOPUP', 'WITHDRAWAL')),
    amount        bigint      NOT NULL CHECK (amount > 0),
    booking_id    uuid        REFERENCES bookings (id),
    description   text        NOT NULL,
    balance_after bigint      NOT NULL CHECK (balance_after >= 0),
    created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS balance_transactions_user_idx ON balance_transactions (user_id, created_at DESC);
-- Satu booking hanya bisa di-refund sekali, walau permintaannya terkirim ulang.
CREATE UNIQUE INDEX IF NOT EXISTS balance_transactions_one_refund ON balance_transactions (booking_id) WHERE type = 'REFUND_CREDIT';

-- NULL pada pembatalan APPROVED berarti refund-nya belum masuk ke saldo customer dan akan dicoba lagi.
ALTER TABLE booking_cancellations ADD COLUMN IF NOT EXISTS refund_credited_at timestamptz;

COMMIT;

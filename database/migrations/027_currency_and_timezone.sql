BEGIN;

-- Harga memakai mata uang negara space (ID: IDR, AU: AUD, JP: JPY) tanpa konversi.
-- start_time dan end_time tetap timestamptz (UTC); timezone hanya untuk menampilkannya dalam waktu setempat.
ALTER TABLE bookings ADD COLUMN IF NOT EXISTS currency text NOT NULL DEFAULT 'IDR' CHECK (currency IN ('IDR', 'AUD', 'JPY'));
ALTER TABLE bookings ADD COLUMN IF NOT EXISTS timezone text NOT NULL DEFAULT 'Asia/Jakarta';

-- Saldo customer per mata uang, menggantikan users.customer_balance.
CREATE TABLE IF NOT EXISTS customer_balances (
    user_id  uuid   NOT NULL REFERENCES users (id),
    currency text   NOT NULL CHECK (currency IN ('IDR', 'AUD', 'JPY')),
    balance  bigint NOT NULL CHECK (balance >= 0),
    PRIMARY KEY (user_id, currency)
);
INSERT INTO customer_balances (user_id, currency, balance)
SELECT id, 'IDR', customer_balance FROM users WHERE customer_balance > 0 ON CONFLICT DO NOTHING;
ALTER TABLE balance_transactions ADD COLUMN IF NOT EXISTS currency text NOT NULL DEFAULT 'IDR' CHECK (currency IN ('IDR', 'AUD', 'JPY'));

COMMIT;

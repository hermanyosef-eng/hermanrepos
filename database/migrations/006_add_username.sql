BEGIN;

-- Login bisa memakai username atau email. Boleh NULL: akun lama belum punya username.
ALTER TABLE users ADD COLUMN IF NOT EXISTS username text CHECK (username ~ '^[a-z0-9][a-z0-9_.]{2,29}$');
CREATE UNIQUE INDEX IF NOT EXISTS users_username_key ON users (username);

COMMENT ON COLUMN users.username IS 'Huruf kecil dan tanpa @, supaya tidak tertukar dengan email saat login';

COMMIT;

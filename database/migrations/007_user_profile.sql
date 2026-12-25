BEGIN;

ALTER TABLE users ADD COLUMN IF NOT EXISTS username varchar(64);
ALTER TABLE users ALTER COLUMN username TYPE varchar(64);
CREATE UNIQUE INDEX IF NOT EXISTS users_username_key ON users (username);

ALTER TABLE users ADD COLUMN IF NOT EXISTS phone    varchar(20);
ALTER TABLE users ADD COLUMN IF NOT EXISTS location varchar(120);
ALTER TABLE users ADD COLUMN IF NOT EXISTS password_changed_at timestamptz;

COMMENT ON COLUMN users.location IS 'Kota atau daerah, diisi bebas oleh user';
COMMENT ON COLUMN users.password_changed_at IS 'Refresh token yang terbit sebelum waktu ini ditolak';

COMMIT;

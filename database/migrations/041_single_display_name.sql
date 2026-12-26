-- Satu alias pribadi (display_name) untuk customer dan admin. Nama toko tetap di owner_display_name.
BEGIN;

ALTER TABLE users RENAME COLUMN customer_display_name TO display_name;

COMMENT ON COLUMN users.display_name IS 'Alias pribadi di ulasan, chat, dan balasan tiket. NULL: nama asli yang disingkat, atau LockinSpace Official untuk akun admin';

COMMIT;

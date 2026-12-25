BEGIN;

ALTER TABLE users ADD COLUMN IF NOT EXISTS is_active boolean NOT NULL DEFAULT true;
UPDATE users SET is_active = false WHERE deleted_at IS NOT NULL;
ALTER TABLE users DROP COLUMN deleted_at;

COMMENT ON COLUMN users.is_active IS 'false = dinonaktifkan admin: tetap tampil di daftar, tidak bisa login, space miliknya tidak tampil';

ALTER TABLE users DROP CONSTRAINT users_role_check;
UPDATE users SET role = CASE role WHEN 'host' THEN 'spaceowner' ELSE 'superadmin' END WHERE role IN ('host', 'admin');
ALTER TABLE users ADD CONSTRAINT users_role_check CHECK (role IN ('superadmin', 'co_admin', 'spaceowner', 'customer'));

COMMENT ON COLUMN users.role IS 'customer = penyewa, spaceowner = penyedia tempat, co_admin = admin lewat undangan, superadmin = pengelola utama';

COMMIT;

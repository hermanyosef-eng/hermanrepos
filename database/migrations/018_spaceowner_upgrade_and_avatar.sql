BEGIN;

ALTER TABLE users ADD COLUMN IF NOT EXISTS is_spaceowner boolean DEFAULT false;
ALTER TABLE users ADD COLUMN IF NOT EXISTS business_name varchar(120);
ALTER TABLE users ADD COLUMN IF NOT EXISTS avatar_url    text;

UPDATE users SET is_spaceowner = true WHERE role IN ('spaceowner', 'superadmin', 'co_admin') AND is_spaceowner IS NOT TRUE;
ALTER TABLE users ALTER COLUMN is_spaceowner SET NOT NULL;

COMMENT ON COLUMN users.is_spaceowner IS 'Boleh menyewakan space. Customer yang mengaktifkannya tetap ber-role customer, jadi tetap bisa booking';
COMMENT ON COLUMN users.business_name IS 'Nama brand atau studio yang tampil di detail space';

COMMIT;

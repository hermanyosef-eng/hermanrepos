BEGIN;

ALTER TABLE users ADD COLUMN IF NOT EXISTS deleted_at timestamptz NULL;

COMMENT ON COLUMN users.deleted_at IS 'Terisi berarti akun dihapus. Barisnya disimpan supaya riwayat booking tetap utuh';

COMMIT;

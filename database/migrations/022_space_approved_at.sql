BEGIN;

-- Kapan space pertama kali disetujui. is_active false dengan approved_at terisi berarti space diturunkan admin,
-- sedangkan approved_at NULL berarti masih menunggu persetujuan.
ALTER TABLE spaces ADD COLUMN IF NOT EXISTS approved_at timestamptz;
UPDATE spaces SET approved_at = created_at WHERE is_active AND approved_at IS NULL;

COMMIT;

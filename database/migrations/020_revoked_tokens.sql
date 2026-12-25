BEGIN;

-- Token yang dicabut lewat logout. Hanya hash-nya yang disimpan, dan barisnya dihapus setelah token kedaluwarsa.
CREATE TABLE IF NOT EXISTS revoked_tokens (
    token_hash text        PRIMARY KEY,
    expires_at timestamptz NOT NULL
);
CREATE INDEX IF NOT EXISTS revoked_tokens_expires_idx ON revoked_tokens (expires_at);

COMMIT;

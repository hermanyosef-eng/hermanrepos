BEGIN;

CREATE TABLE admin_invitations (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    email       text        NOT NULL CHECK (email = lower(email)),
    invited_by  uuid        NOT NULL REFERENCES users (id),
    token       text        NOT NULL UNIQUE,
    expires_at  timestamptz NOT NULL,
    accepted_at timestamptz,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX admin_invitations_email_idx ON admin_invitations (email) WHERE accepted_at IS NULL;

COMMENT ON COLUMN admin_invitations.token IS 'Hash SHA-256; token asli hanya ada di email undangan';

COMMIT;

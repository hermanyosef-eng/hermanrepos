BEGIN;

CREATE TABLE space_views (
    id        bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    space_id  uuid        NOT NULL REFERENCES spaces (id) ON DELETE CASCADE,
    viewer_id uuid        REFERENCES users (id),
    ip_hash   text        NOT NULL,
    viewed_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX space_views_space_idx ON space_views (space_id, viewed_at);

COMMENT ON COLUMN space_views.viewer_id IS 'NULL untuk pengunjung yang belum login';
COMMENT ON COLUMN space_views.ip_hash IS 'HMAC dari alamat IP; IP asli tidak disimpan';

COMMIT;

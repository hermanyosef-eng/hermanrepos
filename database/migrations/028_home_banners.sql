BEGIN;

-- Banner di atas halaman utama. Yang tampil maksimal 5, dibatasi space-service.
CREATE TABLE IF NOT EXISTS home_banners (
    id              uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    title           varchar(160) NOT NULL, -- alt text dan label promo
    category        varchar(40)  NOT NULL DEFAULT 'promo' CHECK (category IN ('seasonal', 'promo', 'announcement', 'other')),
    image_url       text         NOT NULL,
    image_width     int          NOT NULL,
    image_height    int          NOT NULL,
    link_url        text,                  -- NULL berarti banner tidak bisa diklik
    open_in_new_tab boolean      NOT NULL DEFAULT false,
    display_order   int          NOT NULL DEFAULT 0,
    is_active       boolean      NOT NULL DEFAULT true,
    starts_at       timestamptz,
    ends_at         timestamptz,
    created_by      uuid REFERENCES users (id),
    created_at      timestamptz  NOT NULL DEFAULT now(),
    updated_at      timestamptz  NOT NULL DEFAULT now(),
    CHECK (ends_at > starts_at)
);
CREATE INDEX IF NOT EXISTS home_banners_active_idx ON home_banners (display_order, created_at DESC) WHERE is_active;

COMMIT;

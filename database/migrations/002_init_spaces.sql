BEGIN;

CREATE TABLE categories (
    id        uuid    PRIMARY KEY DEFAULT gen_random_uuid(),
    name      text    NOT NULL,
    slug      text    NOT NULL UNIQUE,
    icon      text    NOT NULL,
    is_active boolean NOT NULL DEFAULT true
);

COMMENT ON COLUMN categories.icon IS 'Nama ikon, dipetakan ke lucide-react di FloatingSpaceSearch.tsx';

CREATE TABLE spaces (
    id                 uuid          PRIMARY KEY DEFAULT gen_random_uuid(),
    host_id            uuid          NOT NULL REFERENCES users (id),
    category_id        uuid          NOT NULL REFERENCES categories (id),
    title              text          NOT NULL,
    slug               text          NOT NULL UNIQUE,
    description        text          NOT NULL DEFAULT '',
    address            text          NOT NULL,
    city               text          NOT NULL,
    area_sqm           numeric(8, 2) NOT NULL CHECK (area_sqm > 0),
    capacity           integer       NOT NULL CHECK (capacity > 0),
    price_per_hour     bigint        NOT NULL CHECK (price_per_hour > 0),
    min_duration_hours integer       NOT NULL DEFAULT 1 CHECK (min_duration_hours > 0),
    max_duration_hours integer       NOT NULL DEFAULT 24,
    buffer_minutes     integer       NOT NULL DEFAULT 0 CHECK (buffer_minutes >= 0),
    is_highlighted     boolean       NOT NULL DEFAULT false,
    is_active          boolean       NOT NULL DEFAULT true,
    created_at         timestamptz   NOT NULL DEFAULT now(),
    updated_at         timestamptz   NOT NULL DEFAULT now(),
    CHECK (max_duration_hours BETWEEN min_duration_hours AND 24)
);

CREATE INDEX spaces_host_id_idx ON spaces (host_id);
CREATE INDEX spaces_category_id_idx ON spaces (category_id);
CREATE INDEX spaces_city_idx ON spaces (city);

CREATE TRIGGER spaces_set_updated_at BEFORE UPDATE ON spaces
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

COMMENT ON COLUMN spaces.price_per_hour IS 'Rupiah penuh, tanpa desimal';
COMMENT ON COLUMN spaces.buffer_minutes IS 'Jeda bersih-bersih antar booking. Dicek aplikasi, tidak dijaga constraint bookings';
COMMENT ON COLUMN spaces.is_highlighted IS 'Ditampilkan sebagai unggulan di landing page, diatur admin';

-- Syarat minimal 1 video dan 5 foto per space dicek di aplikasi.
CREATE TABLE space_media (
    id         uuid    PRIMARY KEY DEFAULT gen_random_uuid(),
    space_id   uuid    NOT NULL REFERENCES spaces (id) ON DELETE CASCADE,
    media_type text    NOT NULL CHECK (media_type IN ('image', 'video')),
    url        text    NOT NULL,
    sort_order integer NOT NULL DEFAULT 0,
    is_cover   boolean NOT NULL DEFAULT false
);

CREATE INDEX space_media_space_id_idx ON space_media (space_id, sort_order);
CREATE UNIQUE INDEX space_media_one_cover_idx ON space_media (space_id) WHERE is_cover;

COMMENT ON COLUMN space_media.is_cover IS 'Gambar sampul; maksimal satu per space';

COMMIT;

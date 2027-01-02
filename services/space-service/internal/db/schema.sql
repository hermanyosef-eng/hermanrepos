-- Sumber tunggal kategori space dan room. Database lama masih memakai nama categories.
DO $$
BEGIN
    IF to_regclass('categories') IS NOT NULL AND to_regclass('space_categories') IS NULL THEN
        ALTER TABLE categories RENAME TO space_categories;
        ALTER TABLE space_categories
            ALTER COLUMN slug TYPE varchar(64),
            ALTER COLUMN name TYPE varchar(100),
            ALTER COLUMN icon TYPE varchar(64),
            ALTER COLUMN icon DROP NOT NULL,
            ADD COLUMN is_highlighted boolean     NOT NULL DEFAULT false,
            ADD COLUMN is_active      boolean     NOT NULL DEFAULT true,
            ADD COLUMN display_order  int         NOT NULL DEFAULT 0,
            ADD COLUMN created_at     timestamptz NOT NULL DEFAULT now(),
            ADD COLUMN updated_at     timestamptz NOT NULL DEFAULT now();
        -- Kategori lama semuanya sudah tampil di halaman utama.
        UPDATE space_categories SET is_highlighted = true,
            display_order = COALESCE(array_position(ARRAY['music-studio', 'photo-studio', 'podcast', 'meeting-room', 'stage-performance', 'dance-studio', 'workshop-space', 'rooftop'], slug::text), 100);
        UPDATE space_categories SET icon = 'briefcase' WHERE slug = 'meeting-room' AND icon = 'users';
        UPDATE space_categories SET name = 'Ruang Pertunjukan' WHERE slug = 'stage-performance' AND name = 'Panggung';
    END IF;
END $$;

CREATE TABLE IF NOT EXISTS space_categories (
    id             uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    slug           varchar(64)  NOT NULL UNIQUE, -- dirujuk rooms.category, jadi tidak pernah berubah
    name           varchar(100) NOT NULL,
    icon           varchar(64),                  -- nama ikon lucide
    is_highlighted boolean      NOT NULL DEFAULT false, -- tampil di halaman utama
    is_active      boolean      NOT NULL DEFAULT true,
    display_order  int          NOT NULL DEFAULT 0,
    created_at     timestamptz  NOT NULL DEFAULT now(),
    updated_at     timestamptz  NOT NULL DEFAULT now()
);

-- Hanya untuk tabel yang masih kosong, supaya kategori yang dihapus admin tidak muncul lagi saat service dimulai ulang.
INSERT INTO space_categories (name, slug, icon, is_highlighted, display_order)
SELECT v.name, v.slug, v.icon, true, v.display_order FROM (VALUES
    ('Studio Musik', 'music-studio', 'music', 1),
    ('Studio Foto', 'photo-studio', 'camera', 2),
    ('Podcast', 'podcast', 'mic', 3),
    ('Ruang Meeting', 'meeting-room', 'briefcase', 4),
    ('Ruang Pertunjukan', 'stage-performance', 'theater', 5),
    ('Studio Tari', 'dance-studio', 'activity', 6),
    ('Workshop', 'workshop-space', 'scissors', 7),
    ('Rooftop', 'rooftop', 'sun', 8)
) v (name, slug, icon, display_order)
WHERE NOT EXISTS (SELECT 1 FROM space_categories);
INSERT INTO space_categories (name, slug, icon, display_order) VALUES ('Lainnya', 'other', 'shapes', 999)
ON CONFLICT (slug) DO NOTHING;

CREATE TABLE IF NOT EXISTS spaces (
    id                  uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    provider_id         uuid          NOT NULL,
    category_id         uuid          NOT NULL REFERENCES space_categories (id),
    title               text          NOT NULL,
    slug                text          NOT NULL UNIQUE,
    description         text          NOT NULL,
    area_sqm            numeric(8, 2) NOT NULL CHECK (area_sqm > 0),
    max_capacity        integer       NOT NULL CHECK (max_capacity > 0),
    price_per_hour      bigint        NOT NULL CHECK (price_per_hour > 0),
    min_duration_hours  integer       NOT NULL CHECK (min_duration_hours > 0),
    duration_step_hours integer       NOT NULL DEFAULT 1 CHECK (duration_step_hours > 0),
    location_city       text          NOT NULL,
    address             text          NOT NULL,
    is_active           boolean       NOT NULL DEFAULT false, -- true setelah disetujui admin
    created_at          timestamptz   NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS spaces_active_idx ON spaces (category_id) WHERE is_active;
CREATE INDEX IF NOT EXISTS spaces_provider_idx ON spaces (provider_id);

-- Syarat minimal 1 VIDEO dan 5 IMAGE dijaga di models.SpaceInput.Validate.
CREATE TABLE IF NOT EXISTS space_media (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    space_id   uuid    NOT NULL REFERENCES spaces (id) ON DELETE CASCADE,
    media_type text    NOT NULL CHECK (media_type IN ('VIDEO', 'IMAGE')),
    url        text    NOT NULL,
    sort_order integer NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS space_media_space_idx ON space_media (space_id, sort_order);

CREATE TABLE IF NOT EXISTS landing_tiles (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    space_id       uuid    NOT NULL UNIQUE REFERENCES spaces (id) ON DELETE CASCADE,
    title_override text    NOT NULL DEFAULT '',
    col_span       integer NOT NULL DEFAULT 1 CHECK (col_span BETWEEN 1 AND 2),
    row_span       integer NOT NULL DEFAULT 1 CHECK (row_span BETWEEN 1 AND 2),
    order_index    integer NOT NULL DEFAULT 0,
    is_visible     boolean NOT NULL DEFAULT true
);

-- Jam operasional dibaca menurut zona waktu lokal space.
ALTER TABLE spaces ADD COLUMN IF NOT EXISTS timezone text NOT NULL DEFAULT 'Asia/Jakarta'
    CHECK (timezone IN ('Asia/Jakarta', 'Asia/Makassar', 'Asia/Jayapura'));

-- Jeda bersih-bersih di antara dua booking, ditegakkan booking-service.
ALTER TABLE spaces ADD COLUMN IF NOT EXISTS buffer_minutes integer NOT NULL DEFAULT 0
    CHECK (buffer_minutes BETWEEN 0 AND 240);

-- Satu baris per hari buka; hari tanpa baris berarti tutup. close_time 24:00 berarti sampai tengah malam.
CREATE TABLE IF NOT EXISTS space_operating_hours (
    space_id    uuid     NOT NULL REFERENCES spaces (id) ON DELETE CASCADE,
    day_of_week smallint NOT NULL CHECK (day_of_week BETWEEN 0 AND 6), -- 0 = Minggu
    open_time   time     NOT NULL,
    close_time  time     NOT NULL,
    PRIMARY KEY (space_id, day_of_week),
    CHECK (close_time > open_time)
);

-- Salinan status akun dari auth-service. Semua space milik user di sini tidak tampil untuk publik dan tidak bisa dibooking.
CREATE TABLE IF NOT EXISTS inactive_users (
    user_id uuid PRIMARY KEY
);

-- Satu baris per kunjungan ke halaman detail. ip_hash adalah HMAC, jadi alamat IP asli tidak tersimpan.
CREATE TABLE IF NOT EXISTS space_views (
    id        bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    space_id  uuid        NOT NULL REFERENCES spaces (id) ON DELETE CASCADE,
    viewer_id uuid, -- NULL untuk pengunjung yang belum login
    ip_hash   text        NOT NULL,
    viewed_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS space_views_space_idx ON space_views (space_id, viewed_at);

-- Lokasi di peta, opsional. Koordinat selalu diisi berpasangan.
ALTER TABLE spaces ADD COLUMN IF NOT EXISTS latitude double precision CHECK (latitude BETWEEN -90 AND 90);
ALTER TABLE spaces ADD COLUMN IF NOT EXISTS longitude double precision CHECK (longitude BETWEEN -180 AND 180);
ALTER TABLE spaces ADD COLUMN IF NOT EXISTS google_maps_url text NOT NULL DEFAULT '';

-- Artikel dari /admin/blog. Tabel ini sumber utama; WordPress hanya salinan. author_id adalah ID user di auth_db.
CREATE TABLE IF NOT EXISTS blog_posts (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    title        text        NOT NULL,
    slug         text        NOT NULL UNIQUE,
    category     text        NOT NULL CHECK (category IN ('help', 'faq', 'privacy', 'pemberitahuan', 'artikel')),
    content      text        NOT NULL,
    cover_url    text        NOT NULL DEFAULT '',
    status       text        NOT NULL DEFAULT 'DRAFT' CHECK (status IN ('DRAFT', 'PUBLISHED')),
    author_id    uuid        NOT NULL,
    wp_post_id   bigint, -- ID salinannya di WordPress, NULL jika belum pernah tersinkron
    published_at timestamptz, -- diisi saat pertama kali terbit
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS blog_posts_published_idx ON blog_posts (published_at DESC) WHERE status = 'PUBLISHED';
-- Artikel yang sudah ada ditulis dalam Markdown. Yang baru dan yang disimpan ulang berisi HTML dari editor.
ALTER TABLE blog_posts ADD COLUMN IF NOT EXISTS content_format text NOT NULL DEFAULT 'MARKDOWN' CHECK (content_format IN ('MARKDOWN', 'HTML'));

-- Kapan space pertama kali disetujui. is_active false dengan approved_at terisi berarti space diturunkan admin,
-- sedangkan approved_at NULL berarti masih menunggu persetujuan.
ALTER TABLE spaces ADD COLUMN IF NOT EXISTS approved_at timestamptz;
UPDATE spaces SET approved_at = created_at WHERE is_active AND approved_at IS NULL;

-- Alamat per negara. Kolomnya boleh kosong karena space lama hanya punya location_city dan address.
-- province_state: provinsi, state, atau prefecture. regency_district: kabupaten/kota, suburb, atau city/ward.
ALTER TABLE spaces ADD COLUMN IF NOT EXISTS country varchar(8) DEFAULT 'ID' CHECK (country IN ('ID', 'AU', 'JP'));
ALTER TABLE spaces ADD COLUMN IF NOT EXISTS province_state varchar(120);
ALTER TABLE spaces ADD COLUMN IF NOT EXISTS regency_district varchar(120);
ALTER TABLE spaces ADD COLUMN IF NOT EXISTS subdistrict varchar(120); -- kecamatan, hanya Indonesia
ALTER TABLE spaces ADD COLUMN IF NOT EXISTS postal_code varchar(32);
ALTER TABLE spaces ADD COLUMN IF NOT EXISTS po_box varchar(64);
-- Zona waktu Australia dan Jepang, supaya jam operasional dan slot booking mengikuti waktu setempat.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'spaces'::regclass AND conname = 'spaces_timezone_country_check') THEN
        ALTER TABLE spaces DROP CONSTRAINT IF EXISTS spaces_timezone_check;
        ALTER TABLE spaces ADD CONSTRAINT spaces_timezone_country_check CHECK (
            (country = 'ID' AND timezone IN ('Asia/Jakarta', 'Asia/Makassar', 'Asia/Jayapura')) OR
            (country = 'AU' AND timezone IN ('Australia/Sydney', 'Australia/Melbourne', 'Australia/Brisbane', 'Australia/Adelaide',
                                             'Australia/Darwin', 'Australia/Perth', 'Australia/Hobart')) OR
            (country = 'JP' AND timezone = 'Asia/Tokyo'));
    END IF;
END $$;
UPDATE spaces SET country = 'ID' WHERE country IS NULL;

-- Banner di atas halaman utama. Yang tampil maksimal 5, dibatasi repository.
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
    created_by      uuid,                  -- user di auth_db, jadi tanpa foreign key
    created_at      timestamptz  NOT NULL DEFAULT now(),
    updated_at      timestamptz  NOT NULL DEFAULT now(),
    CHECK (ends_at > starts_at)
);
CREATE INDEX IF NOT EXISTS home_banners_active_idx ON home_banners (display_order, created_at DESC) WHERE is_active;

-- Lowongan kerja di /careers. Yang lewat expires_at tetap tersimpan supaya bisa ditayangkan ulang.
CREATE TABLE IF NOT EXISTS career_jobs (
    id              uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    title           varchar(150) NOT NULL,
    department      varchar(80),
    location        varchar(100),
    employment_type varchar(32)  NOT NULL DEFAULT 'FULL_TIME' CHECK (employment_type IN ('FULL_TIME', 'PART_TIME', 'CONTRACT', 'INTERNSHIP')),
    description     text,
    requirements    text         NOT NULL, -- teks biasa, satu poin per baris
    apply_url       text,                  -- https://, http://, atau mailto:
    expires_at      timestamptz,           -- NULL berarti tanpa batas waktu
    is_active       boolean      NOT NULL DEFAULT true,
    created_by      uuid,                  -- user di auth_db, jadi tanpa foreign key
    created_at      timestamptz  NOT NULL DEFAULT now(),
    updated_at      timestamptz  NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS career_jobs_public_idx ON career_jobs (expires_at, created_at DESC) WHERE is_active;

-- Room adalah ruangan yang dibooking; satu space bisa punya banyak. category berisi slug kategori.
CREATE TABLE IF NOT EXISTS rooms (
    id                  uuid           PRIMARY KEY DEFAULT gen_random_uuid(),
    space_id            uuid           NOT NULL REFERENCES spaces (id) ON DELETE CASCADE,
    name                varchar(120)   NOT NULL,
    category            varchar(64)    NOT NULL REFERENCES space_categories (slug),
    description         text,
    area_sqm            numeric(10, 2) CHECK (area_sqm > 0),
    capacity            int            NOT NULL CHECK (capacity > 0),
    price_per_hour      bigint         NOT NULL CHECK (price_per_hour > 0), -- dalam mata uang space
    min_duration_hours  int            NOT NULL DEFAULT 1 CHECK (min_duration_hours > 0),
    duration_step_hours int            NOT NULL DEFAULT 1 CHECK (duration_step_hours > 0),
    buffer_minutes      int            NOT NULL DEFAULT 0 CHECK (buffer_minutes BETWEEN 0 AND 240),
    is_active           boolean        NOT NULL DEFAULT true,
    created_at          timestamptz    NOT NULL DEFAULT now(),
    updated_at          timestamptz    NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS rooms_space_idx ON rooms (space_id, created_at);

-- Space lama mendapat satu room default. ID-nya sama dengan ID space, supaya booking lama di
-- booking_db bisa diisi tanpa membaca database ini.
INSERT INTO rooms (id, space_id, name, category, area_sqm, capacity, price_per_hour, min_duration_hours, duration_step_hours, buffer_minutes)
SELECT s.id, s.id, s.title, c.slug, s.area_sqm, s.max_capacity, s.price_per_hour, s.min_duration_hours, s.duration_step_hours, s.buffer_minutes
FROM spaces s JOIN space_categories c ON c.id = s.category_id
WHERE NOT EXISTS (SELECT 1 FROM rooms r WHERE r.space_id = s.id)
ON CONFLICT (id) DO NOTHING;

-- Kebijakan reschedule dan pembatalan per space. booking-service menyalinnya ke booking saat dibuat, jadi mengubahnya di sini
-- tidak mengubah aturan booking yang sudah ada.
ALTER TABLE spaces
    ADD COLUMN IF NOT EXISTS reschedule_deadline_days    int           NOT NULL DEFAULT 1 CHECK (reschedule_deadline_days >= 1),
    ADD COLUMN IF NOT EXISTS cancel_free_days_before     int           NOT NULL DEFAULT 3 CHECK (cancel_free_days_before >= 0),
    ADD COLUMN IF NOT EXISTS late_cancel_penalty_percent numeric(5, 2) NOT NULL DEFAULT 50.00
        CHECK (late_cancel_penalty_percent >= 0 AND late_cancel_penalty_percent <= 100);

-- Kunci di URL feed kalender room. NULL berarti pemiliknya belum pernah meminta URL-nya, jadi feed-nya tertutup.
ALTER TABLE rooms ADD COLUMN IF NOT EXISTS ical_feed_token varchar(64) UNIQUE;

-- Status operasional. Selama op_from sampai op_until (tanggal setempat, keduanya termasuk) ruangan yang tidak AVAILABLE
-- tidak menerima booking. NULL berarti sejak sekarang, atau sampai diubah lagi.
ALTER TABLE rooms
    ADD COLUMN IF NOT EXISTS op_status varchar(16)  NOT NULL DEFAULT 'AVAILABLE' CHECK (op_status IN ('AVAILABLE', 'MAINTENANCE', 'CLOSED')),
    ADD COLUMN IF NOT EXISTS op_note   varchar(300) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS op_from   date,
    ADD COLUMN IF NOT EXISTS op_until  date;

-- Ulasan customer. Satu booking maksimal satu ulasan. booking_id dan user_id ada di database lain, jadi tanpa foreign key;
-- space-service menanyakan pemilik dan status bookingnya ke booking-service sebelum menyimpan.
CREATE TABLE IF NOT EXISTS space_reviews (
    id               uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id       uuid        NOT NULL UNIQUE,
    space_id         uuid        NOT NULL REFERENCES spaces (id) ON DELETE CASCADE,
    room_id          uuid        REFERENCES rooms (id) ON DELETE SET NULL,
    user_id          uuid        NOT NULL,
    rating           smallint    NOT NULL CHECK (rating >= 1 AND rating <= 5),
    comment          text        NOT NULL,
    photo_urls       jsonb       NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(photo_urls) = 'array' AND jsonb_array_length(photo_urls) <= 3),
    owner_reply      text,
    owner_replied_at timestamptz,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS space_reviews_space_idx ON space_reviews (space_id, created_at DESC);
CREATE INDEX IF NOT EXISTS space_reviews_user_idx ON space_reviews (user_id);
-- Dihitung ulang trigger di bawah, di transaksi yang sama dengan ulasannya, supaya daftar space tidak perlu menghitung rata-rata.
ALTER TABLE spaces
    ADD COLUMN IF NOT EXISTS avg_rating   numeric(3, 2) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS review_count int           NOT NULL DEFAULT 0;
-- Database lama menyimpan rating sebagai integer. Harus sebelum trigger dibuat: tipe kolom yang dipakai trigger tidak bisa diubah.
DO $$
BEGIN
    IF (SELECT atttypid FROM pg_attribute WHERE attrelid = 'space_reviews'::regclass AND attname = 'rating') = 'integer'::regtype THEN
        ALTER TABLE space_reviews ALTER COLUMN rating TYPE smallint;
    END IF;
END $$;
-- Baris space dikunci dulu, supaya dua ulasan yang berubah bersamaan tidak saling menimpa hasil hitungannya.
CREATE OR REPLACE FUNCTION refresh_space_rating() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    target uuid := COALESCE(NEW.space_id, OLD.space_id);
BEGIN
    PERFORM 1 FROM spaces WHERE id = target FOR NO KEY UPDATE;
    UPDATE spaces SET (avg_rating, review_count) =
        (SELECT COALESCE(round(avg(rating), 2), 0), count(*) FROM space_reviews WHERE space_id = target) WHERE id = target;
    RETURN NULL;
END $$;
CREATE OR REPLACE TRIGGER space_reviews_rating AFTER INSERT OR DELETE OR UPDATE OF rating ON space_reviews
    FOR EACH ROW EXECUTE FUNCTION refresh_space_rating();

-- Nama host khusus untuk space ini. NULL berarti memakai nama host di akun pemiliknya.
ALTER TABLE spaces ADD COLUMN IF NOT EXISTS host_display_name varchar(100);

-- Nomor telepon khusus lokasi ini, hanya untuk customer yang booking-nya sudah dibayar. NULL berarti memakai kontak brand di akun pemiliknya.
ALTER TABLE spaces ADD COLUMN IF NOT EXISTS contact_phone varchar(32);

-- Check-in lewat web. checkin_code ada di URL QR poster; bukan rahasia, karena posternya ditempel di lokasi. Portal staf memakai staff_code
-- sendiri, supaya orang yang melihat poster tidak bisa mengunci PIN staf dengan sengaja salah menebak.
-- staff_pin_hash NULL berarti portal staf nonaktif. Dua kolom terakhir membatasi tebakan PIN per space.
ALTER TABLE spaces
    ADD COLUMN IF NOT EXISTS checkin_code         varchar(64) NOT NULL UNIQUE DEFAULT left(replace(gen_random_uuid()::text, '-', ''), 12),
    ADD COLUMN IF NOT EXISTS staff_pin_hash       text,
    ADD COLUMN IF NOT EXISTS staff_pin_updated_at timestamptz,
    ADD COLUMN IF NOT EXISTS staff_pin_attempts   int         NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS staff_pin_window_at  timestamptz;

-- paused_at: dijeda pemiliknya sendiri, terpisah dari persetujuan admin (is_active). takedown_reason: alasan admin menurunkannya.
ALTER TABLE spaces
    ADD COLUMN IF NOT EXISTS paused_at       timestamptz,
    ADD COLUMN IF NOT EXISTS takedown_reason text;

ALTER TABLE spaces ADD COLUMN IF NOT EXISTS staff_code varchar(64) NOT NULL UNIQUE DEFAULT replace(gen_random_uuid()::text, '-', '');

-- Riwayat persetujuan dan penurunan space. takedown_reason hanya berisi alasan yang sedang berlaku. admin_id tanpa foreign key karena
-- tabel users ada di auth_db.
CREATE TABLE IF NOT EXISTS space_moderations (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    space_id   uuid        NOT NULL REFERENCES spaces (id) ON DELETE CASCADE,
    admin_id   uuid        NOT NULL,
    is_active  boolean     NOT NULL,
    reason     text        NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS space_moderations_space_idx ON space_moderations (space_id, created_at DESC);

-- Riwayat perubahan. Dicatat trigger, jadi semua jalur perubahan tercatat tanpa bergantung pada kode aplikasi.
-- changes: {kolom: [sebelum, sesudah]}; null berarti nilainya rahasia dan hanya dicatat bahwa ia berubah.
CREATE TABLE IF NOT EXISTS change_history (
    id         bigserial PRIMARY KEY,
    entity     text        NOT NULL,
    row_id     text        NOT NULL DEFAULT '',
    action     text        NOT NULL,
    actor_id   text        NOT NULL DEFAULT '', -- kosong berarti sistem, atau pengunjung tanpa login
    actor_role text        NOT NULL DEFAULT '',
    owners     text[]      NOT NULL DEFAULT '{}', -- selain admin, hanya mereka yang boleh melihatnya
    changes    jsonb       NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS change_history_owners_idx ON change_history USING gin (owners);

-- Argumen: kolom pemilik, kolom yang dicatat, kolom rahasia. Kolom pemilik "space_id" diterjemahkan ke pemilik space-nya.
CREATE OR REPLACE FUNCTION record_change() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    o     jsonb := CASE WHEN TG_OP = 'INSERT' THEN '{}'::jsonb ELSE to_jsonb(OLD) END;
    n     jsonb := CASE WHEN TG_OP = 'DELETE' THEN '{}'::jsonb ELSE to_jsonb(NEW) END;
    diff  jsonb := '{}';
    who   text[] := '{}';
    actor text := coalesce(current_setting('app.actor', true), '');
    col   text;
    v     text;
BEGIN
    FOREACH col IN ARRAY string_to_array(TG_ARGV[1], ',') LOOP
        CONTINUE WHEN coalesce(o -> col, 'null') = coalesce(n -> col, 'null');
        IF col = ANY (string_to_array(TG_ARGV[2], ',')) THEN
            diff := diff || jsonb_build_object(col, NULL);
        ELSIF col = 'account_number' THEN
            diff := diff || jsonb_build_object(col, jsonb_build_array('••••' || right(o ->> col, 4), '••••' || right(n ->> col, 4)));
        ELSE
            diff := diff || jsonb_build_object(col, jsonb_build_array(o -> col, n -> col));
        END IF;
    END LOOP;
    IF diff = '{}' THEN
        RETURN NULL;
    END IF;
    FOREACH col IN ARRAY string_to_array(TG_ARGV[0], ',') LOOP
        v := coalesce(n ->> col, o ->> col);
        IF col = 'space_id' THEN
            SELECT provider_id::text INTO v FROM spaces WHERE id = v::uuid;
        END IF;
        IF v IS NOT NULL THEN
            who := who || v;
        END IF;
    END LOOP;
    INSERT INTO change_history (entity, row_id, action, actor_id, actor_role, owners, changes)
    VALUES (TG_TABLE_NAME, coalesce(n ->> 'id', o ->> 'id', ''), lower(TG_OP), split_part(actor, '|', 1), split_part(actor, '|', 2), who, diff);
    RETURN NULL;
END $$;

CREATE OR REPLACE FUNCTION keep_history() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'riwayat perubahan tidak boleh diubah atau dihapus';
END $$;
CREATE OR REPLACE TRIGGER change_history_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON change_history
    FOR EACH STATEMENT EXECUTE FUNCTION keep_history();
CREATE OR REPLACE TRIGGER spaces_history AFTER INSERT OR UPDATE OR DELETE ON spaces
    FOR EACH ROW EXECUTE FUNCTION record_change('provider_id',
    'title,price_per_hour,max_capacity,area_sqm,min_duration_hours,address,location_city,is_active,paused_at,takedown_reason,staff_pin_hash,host_display_name,contact_phone', 'staff_pin_hash,host_display_name,contact_phone');
CREATE OR REPLACE TRIGGER rooms_history AFTER INSERT OR UPDATE OR DELETE ON rooms
    FOR EACH ROW EXECUTE FUNCTION record_change('space_id',
    'name,price_per_hour,capacity,min_duration_hours,is_active,op_status,op_note,op_from,op_until', '');
CREATE OR REPLACE TRIGGER space_categories_history AFTER INSERT OR UPDATE OR DELETE ON space_categories
    FOR EACH ROW EXECUTE FUNCTION record_change('',
    'name,is_active,is_highlighted', '');
CREATE OR REPLACE TRIGGER space_moderations_history AFTER INSERT OR UPDATE OR DELETE ON space_moderations
    FOR EACH ROW EXECUTE FUNCTION record_change('space_id',
    'is_active,reason', '');
CREATE OR REPLACE TRIGGER space_reviews_history AFTER INSERT OR UPDATE OR DELETE ON space_reviews
    FOR EACH ROW EXECUTE FUNCTION record_change('user_id,space_id',
    'rating,comment,owner_reply', '');

-- Malaysia dan Singapura: perlebar daftar di CHECK yang sudah ada. Aman diulang.
DO $$
DECLARE
    c record;
    def text;
BEGIN
    FOR c IN SELECT conrelid::regclass AS tbl, conname, pg_get_constraintdef(oid) AS def FROM pg_constraint
             WHERE contype = 'c' AND connamespace = current_schema()::regnamespace LOOP
        def := c.def;
        IF def LIKE '%''JPY''%' AND def NOT LIKE '%''SGD''%' THEN
            def := regexp_replace(def, ', ''JPY''::(text|character varying)', ', ''JPY''::\1, ''MYR''::\1, ''SGD''::\1');
        END IF;
        IF def LIKE '%''JP''%' AND def NOT LIKE '%''SG''%' THEN
            def := regexp_replace(def, ', ''JP''::(text|character varying)', ', ''JP''::\1, ''MY''::\1, ''SG''::\1');
        END IF;
        IF def LIKE '%''RESIDENCE_CARD''%' AND def NOT LIKE '%''MYKAD''%' THEN
            def := regexp_replace(def, ', ''RESIDENCE_CARD''::(text|character varying)', ', ''RESIDENCE_CARD''::\1, ''MYKAD''::\1, ''NRIC''::\1');
        END IF;
        IF def <> c.def THEN
            EXECUTE format('ALTER TABLE %s DROP CONSTRAINT %I, ADD CONSTRAINT %I %s', c.tbl, c.conname, c.conname, def);
        END IF;
    END LOOP;
END $$;

-- Zona waktu Malaysia dan Singapura.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'spaces'::regclass AND conname = 'spaces_timezone_country_check'
               AND pg_get_constraintdef(oid) NOT LIKE '%Asia/Singapore%') THEN
        ALTER TABLE spaces DROP CONSTRAINT spaces_timezone_country_check;
        ALTER TABLE spaces ADD CONSTRAINT spaces_timezone_country_check CHECK (
            (country = 'ID' AND timezone IN ('Asia/Jakarta', 'Asia/Makassar', 'Asia/Jayapura')) OR
            (country = 'AU' AND timezone IN ('Australia/Sydney', 'Australia/Melbourne', 'Australia/Brisbane', 'Australia/Adelaide',
                                             'Australia/Darwin', 'Australia/Perth', 'Australia/Hobart')) OR
            (country = 'JP' AND timezone = 'Asia/Tokyo') OR
            (country = 'MY' AND timezone IN ('Asia/Kuala_Lumpur', 'Asia/Kuching')) OR
            (country = 'SG' AND timezone = 'Asia/Singapore'));
    END IF;
END $$;

-- Katalog add-on milik owner (alat, makanan, dan lainnya) dan tautannya ke space. Harga dalam mata uang item.
CREATE TABLE IF NOT EXISTS addons (
    id           uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id     uuid         NOT NULL,
    name         varchar(120) NOT NULL,
    description  varchar(500) NOT NULL DEFAULT '',
    category     varchar(32)  NOT NULL CHECK (category IN ('music_gear', 'food_beverage', 'games_equipment', 'other')),
    addon_type   varchar(8)   NOT NULL CHECK (addon_type IN ('rent', 'buy')),
    pricing_unit varchar(16)  NOT NULL CHECK (pricing_unit IN ('per_item', 'per_hour', 'per_booking')),
    currency     varchar(3)   NOT NULL,
    base_price   bigint       NOT NULL CHECK (base_price >= 0),
    image_url    varchar(500) NOT NULL DEFAULT '',
    pay_at_venue boolean      NOT NULL DEFAULT false, -- hanya daftar menu; dipesan dan dibayar di lokasi
    is_active    boolean      NOT NULL DEFAULT true,
    created_at   timestamptz  NOT NULL DEFAULT now(),
    updated_at   timestamptz  NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS addons_owner_idx ON addons (owner_id, created_at);
-- Stok dihitung per space. stock_set_at: penjualan barang habis pakai dihitung sejak stok terakhir diisi.
CREATE TABLE IF NOT EXISTS space_addons (
    space_id       uuid        NOT NULL REFERENCES spaces (id) ON DELETE CASCADE,
    addon_id       uuid        NOT NULL REFERENCES addons (id) ON DELETE CASCADE,
    override_price bigint      CHECK (override_price >= 0),
    stock_qty      int         CHECK (stock_qty >= 0),
    stock_set_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (space_id, addon_id)
);
CREATE OR REPLACE TRIGGER addons_history AFTER INSERT OR UPDATE OR DELETE ON addons
    FOR EACH ROW EXECUTE FUNCTION record_change('owner_id', 'name,base_price,pay_at_venue,is_active', '');

-- Jumlah barang di katalog; dipakai di space yang tidak mengisi stok sendiri. NULL berarti tanpa batas.
ALTER TABLE addons
    ADD COLUMN IF NOT EXISTS stock_qty    int         CHECK (stock_qty >= 0),
    ADD COLUMN IF NOT EXISTS stock_set_at timestamptz NOT NULL DEFAULT now();
-- Harga dinamis per ruangan: aturan hari dan jam, serta diskon last-minute untuk sesi besok.
ALTER TABLE rooms
    ADD COLUMN IF NOT EXISTS price_rules         jsonb NOT NULL DEFAULT '[]',
    ADD COLUMN IF NOT EXISTS last_minute_percent int   NOT NULL DEFAULT 0 CHECK (last_minute_percent BETWEEN 0 AND 90);

-- Kategori alat foto ditambahkan belakangan.
ALTER TABLE addons DROP CONSTRAINT IF EXISTS addons_category_check;
ALTER TABLE addons ADD CONSTRAINT addons_category_check CHECK (category IN ('music_gear', 'photo_gear', 'food_beverage', 'games_equipment', 'other'));

BEGIN;

-- Satu sumber kategori untuk space, room, filter, dan halaman utama. Relasi dari spaces dan rooms ikut ke nama baru.
ALTER TABLE categories RENAME TO space_categories;
ALTER TABLE space_categories
    ALTER COLUMN slug TYPE varchar(64),
    ALTER COLUMN name TYPE varchar(100),
    ALTER COLUMN icon TYPE varchar(64),
    ALTER COLUMN icon DROP NOT NULL,
    ADD COLUMN is_highlighted boolean     NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS is_active boolean NOT NULL DEFAULT true,
    ADD COLUMN display_order  int         NOT NULL DEFAULT 0,
    ADD COLUMN created_at     timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN updated_at     timestamptz NOT NULL DEFAULT now();
-- Isinya disamakan dengan kategori bawaan space-service. Semuanya sudah tampil di halaman utama.
INSERT INTO space_categories (name, slug, icon, is_highlighted, display_order) VALUES
    ('Studio Musik', 'music-studio', 'music', true, 1),
    ('Studio Foto', 'photo-studio', 'camera', true, 2),
    ('Podcast', 'podcast', 'mic', true, 3),
    ('Ruang Meeting', 'meeting-room', 'briefcase', true, 4),
    ('Ruang Pertunjukan', 'stage-performance', 'theater', true, 5),
    ('Studio Tari', 'dance-studio', 'activity', true, 6),
    ('Workshop', 'workshop-space', 'scissors', true, 7),
    ('Rooftop', 'rooftop', 'sun', true, 8)
ON CONFLICT (slug) DO UPDATE
    SET name = EXCLUDED.name, icon = EXCLUDED.icon, is_highlighted = true, display_order = EXCLUDED.display_order;

-- Pilihan untuk space yang tidak cocok dengan kategori lain. Selalu aktif dan selalu di urutan terakhir.
INSERT INTO space_categories (name, slug, icon, display_order) VALUES ('Lainnya', 'other', 'shapes', 999)
ON CONFLICT (slug) DO NOTHING;

COMMENT ON COLUMN space_categories.slug IS 'Dirujuk rooms.category, jadi tidak pernah berubah';
COMMENT ON COLUMN space_categories.icon IS 'Nama ikon lucide, dipetakan di frontend/src/lib/categories.ts';

COMMIT;

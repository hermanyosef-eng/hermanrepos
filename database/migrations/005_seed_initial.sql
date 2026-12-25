BEGIN;

-- Slug disamakan dengan docs/seed/seed_data.json dan API kategori yang sudah berjalan.
INSERT INTO categories (name, slug, icon) VALUES
    ('Music Studio', 'music-studio', 'music'),
    ('Photo Studio', 'photo-studio', 'camera'),
    ('Meeting Room', 'meeting-room', 'users'),
    ('Podcast Room', 'podcast', 'mic'),
    ('Performing Arts Hall', 'stage-performance', 'theater')
ON CONFLICT (slug) DO NOTHING;

-- HANYA UNTUK DEVELOPMENT. Password dummy: AdminDummy123
-- Hapus akun ini atau ganti password-nya sebelum dipakai di luar komputer lokal.
INSERT INTO users (name, email, password_hash, role) VALUES
    ('LockinSpace Admin', 'admin@lockinspace.com', '$2a$10$Pdvri8NpMJxtoqdzChb6e.zFC.jQA7klHbfyFmws4A7uel0VA9yPu', 'admin')
ON CONFLICT (email) DO NOTHING;

COMMIT;

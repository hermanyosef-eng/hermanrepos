-- Kontak resmi brand dan nomor telepon lokasi. Hanya terlihat oleh customer yang booking-nya sudah dibayar;
-- users.phone dan users.email tetap pribadi.
BEGIN;

ALTER TABLE users
    ADD COLUMN owner_contact_phone varchar(32),
    ADD COLUMN owner_contact_email varchar(150);

COMMENT ON COLUMN users.owner_contact_phone IS 'Telepon atau WhatsApp brand untuk customer yang sudah membayar, format internasional. NULL: tidak ditampilkan';
COMMENT ON COLUMN users.owner_contact_email IS 'Email brand untuk customer yang sudah membayar. NULL: tidak ditampilkan';

ALTER TABLE spaces ADD COLUMN contact_phone varchar(32);

COMMENT ON COLUMN spaces.contact_phone IS 'Telepon khusus lokasi ini, untuk customer yang sudah membayar. NULL: memakai users.owner_contact_phone';

COMMIT;

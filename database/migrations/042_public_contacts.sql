-- Kontak resmi brand dan nomor telepon lokasi. users.phone dan users.email tetap pribadi dan tidak pernah tampil ke publik.
BEGIN;

ALTER TABLE users
    ADD COLUMN owner_contact_phone varchar(32),
    ADD COLUMN owner_contact_email varchar(150);

COMMENT ON COLUMN users.owner_contact_phone IS 'Telepon atau WhatsApp brand yang tampil ke publik, format internasional. NULL: tidak ditampilkan';
COMMENT ON COLUMN users.owner_contact_email IS 'Email brand yang tampil ke publik. NULL: tidak ditampilkan';

ALTER TABLE spaces ADD COLUMN contact_phone varchar(32);

COMMENT ON COLUMN spaces.contact_phone IS 'Telepon khusus lokasi ini, tampil ke publik. NULL: memakai users.owner_contact_phone';

COMMIT;

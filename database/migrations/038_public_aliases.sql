-- Nama asli dipisahkan dari nama yang dilihat publik.
BEGIN;

-- business_name sudah berfungsi sebagai nama brand publik, jadi isinya menjadi alias host.
ALTER TABLE users RENAME COLUMN business_name TO owner_display_name;
ALTER TABLE users ALTER COLUMN owner_display_name TYPE varchar(100) USING trim(left(owner_display_name, 100));
ALTER TABLE users ADD COLUMN customer_display_name varchar(80);

ALTER TABLE spaces ADD COLUMN host_display_name varchar(100);
-- Salinan spaces.host_display_name untuk nama lawan bicara di chat.
ALTER TABLE conversations ADD COLUMN host_display_name varchar(100) NOT NULL DEFAULT '';

COMMENT ON COLUMN users.name IS 'Nama asli. Hanya untuk pemiliknya, admin, pemilik space yang dibooking, KYC, invoice, pajak, dan payout';
COMMENT ON COLUMN users.customer_display_name IS 'Nama publik sebagai customer. NULL: nama asli yang disingkat, misalnya Andi S.';
COMMENT ON COLUMN users.owner_display_name IS 'Nama publik sebagai space owner. NULL: Host LockinSpace. Diabaikan untuk akun admin';
COMMENT ON COLUMN spaces.host_display_name IS 'Nama host khusus space ini. NULL: owner_display_name pemiliknya, atau LockinSpace Official untuk akun admin';

COMMIT;

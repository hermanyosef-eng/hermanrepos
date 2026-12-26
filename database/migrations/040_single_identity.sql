-- Satu akun, satu nama asli: space owner adalah customer dengan is_spaceowner = true.
BEGIN;

UPDATE users SET role = 'customer', is_spaceowner = true WHERE role = 'spaceowner';

COMMENT ON COLUMN users.role IS 'customer = penyewa, co_admin = admin lewat undangan, superadmin = pengelola utama. Space owner adalah customer dengan is_spaceowner = true';
COMMENT ON COLUMN users.owner_display_name IS 'Nama toko atau brand studio. NULL: Host LockinSpace, atau LockinSpace Official untuk akun admin';
COMMENT ON COLUMN spaces.host_display_name IS 'Nama host khusus space ini. NULL: owner_display_name pemiliknya, lalu nama bawaannya';

COMMIT;

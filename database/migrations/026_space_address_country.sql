BEGIN;

-- Alamat per negara. Kolomnya boleh kosong karena space lama hanya punya city dan address.
-- province_state: provinsi, state, atau prefecture. regency_district: kabupaten/kota, suburb, atau city/ward.
ALTER TABLE spaces ADD COLUMN IF NOT EXISTS country varchar(8) DEFAULT 'ID' CHECK (country IN ('ID', 'AU', 'JP'));
ALTER TABLE spaces ADD COLUMN IF NOT EXISTS province_state varchar(120);
ALTER TABLE spaces ADD COLUMN IF NOT EXISTS regency_district varchar(120);
ALTER TABLE spaces ADD COLUMN IF NOT EXISTS subdistrict varchar(120); -- kecamatan, hanya Indonesia
ALTER TABLE spaces ADD COLUMN IF NOT EXISTS postal_code varchar(32);
ALTER TABLE spaces ADD COLUMN IF NOT EXISTS po_box varchar(64);

COMMIT;

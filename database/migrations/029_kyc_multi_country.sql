BEGIN;

-- KYC untuk dokumen Indonesia, Australia, dan Jepang. Pengajuan lama semuanya KTP Indonesia, jadi nilai bawaannya sudah benar.
-- Format id_number per dokumen diperiksa auth-service.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_schema = current_schema() AND table_name = 'kyc_verifications' AND column_name = 'nik') THEN
        ALTER TABLE kyc_verifications DROP CONSTRAINT IF EXISTS kyc_verifications_nik_check;
        ALTER TABLE kyc_verifications RENAME COLUMN nik TO id_number;
        ALTER TABLE kyc_verifications RENAME COLUMN ktp_image_url TO id_document_url;
        ALTER TABLE kyc_verifications RENAME COLUMN selfie_ktp_url TO selfie_with_id_url;
        ALTER TABLE kyc_verifications ALTER COLUMN id_number TYPE varchar(64);
    END IF;
END $$;
ALTER TABLE kyc_verifications ADD COLUMN IF NOT EXISTS country varchar(8) NOT NULL DEFAULT 'ID' CHECK (country IN ('ID', 'AU', 'JP'));
ALTER TABLE kyc_verifications ADD COLUMN IF NOT EXISTS document_type varchar(32) NOT NULL DEFAULT 'KTP'
    CHECK (document_type IN ('KTP', 'PASSPORT', 'DRIVER_LICENSE', 'PHOTO_ID', 'MY_NUMBER', 'RESIDENCE_CARD'));

COMMIT;

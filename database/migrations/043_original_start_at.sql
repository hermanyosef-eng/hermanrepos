-- Jadwal asli booking, supaya reschedule ke tanggal jauh tidak menghapus denda pembatalan.
-- reschedule_count sudah ada sejak 034. Kolom jadwal di tabel ini bernama start_time.
BEGIN;

ALTER TABLE bookings
    ADD COLUMN IF NOT EXISTS original_start_at timestamptz,
    ADD COLUMN IF NOT EXISTS reschedule_count  int NOT NULL DEFAULT 0;

UPDATE bookings SET original_start_at = start_time WHERE original_start_at IS NULL;

COMMENT ON COLUMN bookings.original_start_at IS 'Jadwal saat booking dibuat. Denda dihitung dari yang lebih awal antara kolom ini dan start_time';

COMMIT;

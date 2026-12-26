CREATE EXTENSION IF NOT EXISTS btree_gist;

CREATE TABLE IF NOT EXISTS bookings (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    space_id       uuid        NOT NULL,
    space_title    text        NOT NULL,
    renter_id      uuid        NOT NULL,
    start_time     timestamptz NOT NULL,
    end_time       timestamptz NOT NULL,
    duration_hours integer     NOT NULL CHECK (duration_hours > 0),
    total_price    bigint      NOT NULL CHECK (total_price > 0),
    status         text        NOT NULL DEFAULT 'PENDING_PAYMENT'
                   CHECK (status IN ('PENDING_PAYMENT', 'CONFIRMED', 'CANCELLED', 'COMPLETED')),
    payment_ref_id text UNIQUE,
    created_at     timestamptz NOT NULL DEFAULT now(),
    CHECK (end_time > start_time),
    -- Pencegah double booking. Dijaga database, jadi aman dari dua request yang datang bersamaan.
    -- Rentang '[)' membuat booking 10.00-12.00 dan 12.00-14.00 tidak dianggap bentrok.
    CONSTRAINT bookings_no_overlap EXCLUDE USING gist (
        space_id WITH =,
        tstzrange(start_time, end_time, '[)') WITH &&
    ) WHERE (status IN ('PENDING_PAYMENT', 'CONFIRMED'))
);

CREATE INDEX IF NOT EXISTS bookings_renter_idx ON bookings (renter_id, created_at DESC);

CREATE INDEX IF NOT EXISTS bookings_space_idx ON bookings (space_id, start_time DESC);

-- owner_approved dan customer_approved NULL berarti pihak itu belum menjawab. Pengaju otomatis menyetujui.
CREATE TABLE IF NOT EXISTS booking_cancellations (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id        uuid        NOT NULL REFERENCES bookings (id),
    requested_by      uuid        NOT NULL,
    requester_role    text        NOT NULL CHECK (requester_role IN ('customer', 'spaceowner')),
    reason            text        NOT NULL,
    status            text        NOT NULL
                      CHECK (status IN ('PENDING_OWNER', 'PENDING_CUSTOMER', 'PENDING_ADMIN', 'APPROVED', 'REJECTED')),
    owner_approved    boolean,
    customer_approved boolean,
    admin_resolved_by uuid,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS booking_cancellations_booking_idx ON booking_cancellations (booking_id, created_at DESC);
-- Satu booking hanya boleh punya satu permintaan yang masih menunggu, juga saat dua request datang bersamaan.
CREATE UNIQUE INDEX IF NOT EXISTS booking_cancellations_one_pending ON booking_cancellations (booking_id)
    WHERE status IN ('PENDING_OWNER', 'PENDING_CUSTOMER', 'PENDING_ADMIN');

-- NULL pada pembatalan APPROVED berarti refund-nya belum masuk ke saldo customer di auth-service dan akan dicoba lagi.
ALTER TABLE booking_cancellations ADD COLUMN IF NOT EXISTS refund_credited_at timestamptz;
CREATE INDEX IF NOT EXISTS booking_cancellations_unrefunded_idx ON booking_cancellations (updated_at)
    WHERE status = 'APPROVED' AND refund_credited_at IS NULL;

-- Mata uang dan zona waktu space saat dibooking. Tidak ikut berubah kalau space-nya pindah lokasi.
-- start_time dan end_time tetap UTC; timezone hanya untuk menampilkannya dalam waktu setempat.
ALTER TABLE bookings ADD COLUMN IF NOT EXISTS currency text NOT NULL DEFAULT 'IDR' CHECK (currency IN ('IDR', 'AUD', 'JPY'));
ALTER TABLE bookings ADD COLUMN IF NOT EXISTS timezone text NOT NULL DEFAULT 'Asia/Jakarta';

-- Bentrok dihitung per room, jadi dua room di satu space bisa dibooking di jam yang sama. Tabel rooms ada di space_db,
-- jadi kolom ini tanpa foreign key. ID room default sama dengan ID space-nya, sehingga booking lama bisa langsung diisi.
ALTER TABLE bookings ADD COLUMN IF NOT EXISTS room_id uuid;
UPDATE bookings SET room_id = space_id WHERE room_id IS NULL;
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'bookings'::regclass AND conname = 'bookings_room_no_overlap') THEN
        ALTER TABLE bookings ADD CONSTRAINT bookings_room_no_overlap EXCLUDE USING gist (
            (COALESCE(room_id, space_id)) WITH =,
            tstzrange(start_time, end_time, '[)') WITH &&
        ) WHERE (status IN ('PENDING_PAYMENT', 'CONFIRMED'));
        ALTER TABLE bookings DROP CONSTRAINT IF EXISTS bookings_no_overlap;
    END IF;
END $$;

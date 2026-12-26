BEGIN;

-- Negara akun mengunci nomor telepon, dokumen identitas, dan semua space miliknya. NULL berarti belum dipilih.
-- Isian awal hanya sekali: akun space owner memakai negara KYC terakhirnya, atau ID.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns
                   WHERE table_schema = current_schema() AND table_name = 'users' AND column_name = 'registered_country') THEN
        ALTER TABLE users ADD COLUMN registered_country varchar(8) CHECK (registered_country IN ('ID', 'AU', 'JP'));
        UPDATE users u SET registered_country = COALESCE(
            (SELECT k.country FROM kyc_verifications k WHERE k.user_id = u.id ORDER BY k.status = 'REJECTED', k.submitted_at DESC LIMIT 1), 'ID')
        WHERE u.is_spaceowner OR EXISTS (SELECT 1 FROM kyc_verifications k WHERE k.user_id = u.id AND k.status <> 'REJECTED');
    END IF;
END $$;

-- Room adalah ruangan yang dibooking; satu space bisa punya banyak. category berisi slug kategori.
CREATE TABLE IF NOT EXISTS rooms (
    id                  uuid           PRIMARY KEY DEFAULT gen_random_uuid(),
    space_id            uuid           NOT NULL REFERENCES spaces (id) ON DELETE CASCADE,
    name                varchar(120)   NOT NULL,
    category            varchar(64)    NOT NULL REFERENCES categories (slug),
    description         text,
    area_sqm            numeric(10, 2) CHECK (area_sqm > 0),
    capacity            int            NOT NULL CHECK (capacity > 0),
    price_per_hour      bigint         NOT NULL CHECK (price_per_hour > 0), -- dalam mata uang space
    min_duration_hours  int            NOT NULL DEFAULT 1 CHECK (min_duration_hours > 0),
    duration_step_hours int            NOT NULL DEFAULT 1 CHECK (duration_step_hours > 0),
    buffer_minutes      int            NOT NULL DEFAULT 0 CHECK (buffer_minutes BETWEEN 0 AND 240),
    is_active           boolean        NOT NULL DEFAULT true,
    created_at          timestamptz    NOT NULL DEFAULT now(),
    updated_at          timestamptz    NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS rooms_space_idx ON rooms (space_id, created_at);

-- Space lama mendapat satu room default. ID-nya sama dengan ID space, supaya booking lamanya mudah diisi.
INSERT INTO rooms (id, space_id, name, category, area_sqm, capacity, price_per_hour, min_duration_hours, duration_step_hours, buffer_minutes)
SELECT s.id, s.id, s.title, c.slug, s.area_sqm, s.capacity, s.price_per_hour, s.min_duration_hours, 1, s.buffer_minutes
FROM spaces s JOIN categories c ON c.id = s.category_id
WHERE NOT EXISTS (SELECT 1 FROM rooms r WHERE r.space_id = s.id)
ON CONFLICT (id) DO NOTHING;

ALTER TABLE bookings ADD COLUMN IF NOT EXISTS room_id uuid REFERENCES rooms (id);
UPDATE bookings SET room_id = space_id WHERE room_id IS NULL;
CREATE INDEX IF NOT EXISTS bookings_room_date_idx ON bookings (room_id, booking_date);
-- Bentrok dihitung per room, jadi dua room di satu space bisa dibooking di jam yang sama.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'bookings'::regclass AND conname = 'bookings_room_no_overlap') THEN
        ALTER TABLE bookings ADD CONSTRAINT bookings_room_no_overlap EXCLUDE USING gist (
            (COALESCE(room_id, space_id)) WITH =,
            tsrange(booking_date + start_time, booking_date + end_time, '[)') WITH &&
        ) WHERE (status IN ('PENDING_PAYMENT', 'CONFIRMED'));
        ALTER TABLE bookings DROP CONSTRAINT IF EXISTS bookings_no_overlap;
    END IF;
END $$;

COMMIT;

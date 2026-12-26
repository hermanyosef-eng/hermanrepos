BEGIN;

-- Check-in di lokasi. Customer yang sudah datang tetap menempati slotnya sampai booking selesai.
ALTER TABLE bookings DROP CONSTRAINT IF EXISTS bookings_status_check;
ALTER TABLE bookings ADD CONSTRAINT bookings_status_check
    CHECK (status IN ('PENDING_PAYMENT', 'CONFIRMED', 'CHECKED_IN', 'CANCELLED', 'COMPLETED'));
ALTER TABLE bookings DROP CONSTRAINT IF EXISTS bookings_room_no_overlap;
ALTER TABLE bookings ADD CONSTRAINT bookings_room_no_overlap EXCLUDE USING gist (
    (COALESCE(room_id, space_id)) WITH =,
    tsrange(booking_date + start_time, booking_date + end_time, '[)') WITH &&
) WHERE (status IN ('PENDING_PAYMENT', 'CONFIRMED', 'CHECKED_IN'));

ALTER TABLE bookings
    ADD COLUMN IF NOT EXISTS checkin_token varchar(64) UNIQUE,
    ADD COLUMN IF NOT EXISTS checked_in_at timestamptz,
    ADD COLUMN IF NOT EXISTS checked_in_by uuid REFERENCES users (id);

COMMENT ON COLUMN bookings.checkin_token IS 'Hex acak dari crypto/rand, dibuat saat booking lunas; isi QR milik penyewa';
COMMENT ON COLUMN bookings.checked_in_at IS 'Jam scan pertama; scan berikutnya tidak menimpanya';

-- Ulasan customer. Satu booking maksimal satu ulasan, dan bookingnya harus COMPLETED (diperiksa backend).
CREATE TABLE IF NOT EXISTS space_reviews (
    id               uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id       uuid        NOT NULL UNIQUE REFERENCES bookings (id),
    space_id         uuid        NOT NULL REFERENCES spaces (id) ON DELETE CASCADE,
    room_id          uuid        REFERENCES rooms (id) ON DELETE SET NULL,
    user_id          uuid        NOT NULL REFERENCES users (id),
    rating           int         NOT NULL CHECK (rating >= 1 AND rating <= 5),
    comment          text        NOT NULL,
    photo_urls       jsonb       NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(photo_urls) = 'array' AND jsonb_array_length(photo_urls) <= 3),
    owner_reply      text,
    owner_replied_at timestamptz,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS space_reviews_space_idx ON space_reviews (space_id, created_at DESC);
CREATE INDEX IF NOT EXISTS space_reviews_user_idx ON space_reviews (user_id);

ALTER TABLE spaces
    ADD COLUMN IF NOT EXISTS avg_rating   numeric(3, 2) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS review_count int           NOT NULL DEFAULT 0;

COMMENT ON COLUMN spaces.avg_rating IS 'Dihitung ulang di transaksi yang sama dengan setiap ulasan baru';

COMMIT;

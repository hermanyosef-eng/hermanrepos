BEGIN;

CREATE EXTENSION IF NOT EXISTS btree_gist; -- agar uuid bisa dipakai di EXCLUDE USING gist

CREATE TABLE bookings (
    id             uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    space_id       uuid        NOT NULL REFERENCES spaces (id),
    customer_id    uuid        NOT NULL REFERENCES users (id),
    booking_date   date        NOT NULL,
    start_time     time        NOT NULL,
    end_time       time        NOT NULL,
    duration_hours integer     NOT NULL CHECK (duration_hours > 0),
    total_price    bigint      NOT NULL CHECK (total_price > 0),
    status         text        NOT NULL DEFAULT 'PENDING_PAYMENT'
                   CHECK (status IN ('PENDING_PAYMENT', 'CONFIRMED', 'CANCELLED', 'COMPLETED')),
    payment_ref    varchar(100) UNIQUE,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    CHECK (end_time > start_time),
    CHECK (end_time - start_time = make_interval(hours => duration_hours)),
    -- Pencegah double booking, aman juga untuk dua transaksi yang berjalan bersamaan.
    -- Rentang '[)' membuat 10:00-12:00 dan 12:00-14:00 tidak dianggap bentrok.
    CONSTRAINT bookings_no_overlap EXCLUDE USING gist (
        space_id WITH =,
        tsrange(booking_date + start_time, booking_date + end_time, '[)') WITH &&
    ) WHERE (status IN ('PENDING_PAYMENT', 'CONFIRMED'))
);

CREATE INDEX bookings_space_date_idx ON bookings (space_id, booking_date);
CREATE INDEX bookings_date_idx ON bookings (booking_date);
CREATE INDEX bookings_customer_id_idx ON bookings (customer_id, created_at DESC);

CREATE TRIGGER bookings_set_updated_at BEFORE UPDATE ON bookings
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

COMMENT ON COLUMN bookings.booking_date IS 'Tanggal menurut waktu lokal space; booking tidak bisa melewati tengah malam';
COMMENT ON COLUMN bookings.end_time IS 'Eksklusif; 24:00 = tengah malam';
COMMENT ON COLUMN bookings.total_price IS 'Rupiah penuh, dihitung backend dari price_per_hour';
COMMENT ON COLUMN bookings.payment_ref IS 'Nomor referensi dari payment gateway';

COMMIT;

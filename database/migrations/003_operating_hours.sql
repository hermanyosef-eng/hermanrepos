BEGIN;

CREATE TABLE space_operating_hours (
    id          uuid     PRIMARY KEY DEFAULT gen_random_uuid(),
    space_id    uuid     NOT NULL REFERENCES spaces (id) ON DELETE CASCADE,
    day_of_week smallint NOT NULL CHECK (day_of_week BETWEEN 0 AND 6),
    open_time   time,
    close_time  time,
    is_closed   boolean  NOT NULL DEFAULT false,
    UNIQUE (space_id, day_of_week), -- sekaligus index untuk pencarian per space_id
    -- IS NOT NULL ditulis eksplisit: CHECK yang hasilnya NULL dianggap lolos.
    CHECK (is_closed OR (open_time IS NOT NULL AND close_time IS NOT NULL AND close_time > open_time))
);

COMMENT ON COLUMN space_operating_hours.day_of_week IS '0 = Minggu ... 6 = Sabtu, sama dengan EXTRACT(DOW)';
COMMENT ON COLUMN space_operating_hours.close_time IS 'Setelah open_time di hari yang sama; 24:00 = tengah malam';
COMMENT ON COLUMN space_operating_hours.is_closed IS 'true = tutup seharian, open_time dan close_time diabaikan';

COMMIT;

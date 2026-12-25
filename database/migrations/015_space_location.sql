BEGIN;

ALTER TABLE spaces
    ADD COLUMN latitude        double precision CHECK (latitude BETWEEN -90 AND 90),
    ADD COLUMN longitude       double precision CHECK (longitude BETWEEN -180 AND 180),
    ADD COLUMN google_maps_url text NOT NULL DEFAULT '',
    ADD CHECK ((latitude IS NULL) = (longitude IS NULL));

COMMIT;

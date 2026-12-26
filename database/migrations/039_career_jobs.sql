-- Lowongan kerja di /careers, dikelola admin di /admin/careers.
BEGIN;

CREATE TABLE career_jobs (
    id              uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    title           varchar(150) NOT NULL,
    department      varchar(80),
    location        varchar(100),
    employment_type varchar(32)  NOT NULL DEFAULT 'FULL_TIME'
        CHECK (employment_type IN ('FULL_TIME', 'PART_TIME', 'CONTRACT', 'INTERNSHIP')),
    description     text,
    requirements    text         NOT NULL,
    apply_url       text,
    expires_at      timestamptz,
    is_active       boolean      NOT NULL DEFAULT true,
    created_by      uuid         REFERENCES users (id) ON DELETE SET NULL,
    created_at      timestamptz  NOT NULL DEFAULT now(),
    updated_at      timestamptz  NOT NULL DEFAULT now()
);
CREATE INDEX career_jobs_public_idx ON career_jobs (expires_at, created_at DESC) WHERE is_active;

COMMENT ON COLUMN career_jobs.requirements IS 'Teks biasa, satu poin per baris';
COMMENT ON COLUMN career_jobs.apply_url IS 'https://, http://, atau mailto:';
COMMENT ON COLUMN career_jobs.expires_at IS 'NULL: tanpa batas waktu. Diganti ke tanggal mendatang: lowongan tayang lagi';

COMMIT;

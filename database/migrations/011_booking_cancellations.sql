BEGIN;

CREATE TABLE booking_cancellations (
    id                uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id        uuid        NOT NULL REFERENCES bookings (id),
    requested_by      uuid        NOT NULL REFERENCES users (id),
    requester_role    text        NOT NULL CHECK (requester_role IN ('customer', 'spaceowner')),
    reason            text        NOT NULL,
    status            text        NOT NULL
                      CHECK (status IN ('PENDING_OWNER', 'PENDING_CUSTOMER', 'PENDING_ADMIN', 'APPROVED', 'REJECTED')),
    owner_approved    boolean,
    customer_approved boolean,
    admin_resolved_by uuid        REFERENCES users (id),
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX booking_cancellations_booking_idx ON booking_cancellations (booking_id, created_at DESC);
CREATE UNIQUE INDEX booking_cancellations_one_pending ON booking_cancellations (booking_id)
    WHERE status IN ('PENDING_OWNER', 'PENDING_CUSTOMER', 'PENDING_ADMIN');

CREATE TRIGGER booking_cancellations_set_updated_at BEFORE UPDATE ON booking_cancellations
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

COMMENT ON COLUMN booking_cancellations.owner_approved IS 'NULL = belum menjawab. Pengaju otomatis tercatat setuju';
COMMENT ON COLUMN booking_cancellations.admin_resolved_by IS 'Admin yang memutuskan saat salah satu pihak nonaktif';

COMMIT;

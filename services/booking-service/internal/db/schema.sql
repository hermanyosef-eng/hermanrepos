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
                   CHECK (status IN ('PENDING_PAYMENT', 'CONFIRMED', 'CHECKED_IN', 'CANCELLED', 'COMPLETED')),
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

-- Tabel yang dibuat sebelum ada check-in belum mengenal CHECKED_IN.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'bookings'::regclass AND conname = 'bookings_status_check'
                   AND pg_get_constraintdef(oid) LIKE '%CHECKED_IN%') THEN
        ALTER TABLE bookings DROP CONSTRAINT IF EXISTS bookings_status_check;
        ALTER TABLE bookings ADD CONSTRAINT bookings_status_check
            CHECK (status IN ('PENDING_PAYMENT', 'CONFIRMED', 'CHECKED_IN', 'CANCELLED', 'COMPLETED'));
    END IF;
END $$;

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
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'bookings'::regclass AND conname = 'bookings_room_no_overlap'
                   AND pg_get_constraintdef(oid) LIKE '%CHECKED_IN%') THEN
        ALTER TABLE bookings DROP CONSTRAINT IF EXISTS bookings_room_no_overlap;
        ALTER TABLE bookings ADD CONSTRAINT bookings_room_no_overlap EXCLUDE USING gist (
            (COALESCE(room_id, space_id)) WITH =,
            tstzrange(start_time, end_time, '[)') WITH &&
        ) WHERE (status IN ('PENDING_PAYMENT', 'CONFIRMED', 'CHECKED_IN'));
        ALTER TABLE bookings DROP CONSTRAINT IF EXISTS bookings_no_overlap;
    END IF;
END $$;

-- Tier komisi platform. Batas bawah termasuk, batas atas tidak termasuk (NULL berarti tanpa batas). Nominalnya berbeda per mata uang.
-- Baris awal hanya diisi kalau mata uangnya belum punya tier, jadi perubahan admin tidak tertimpa.
CREATE TABLE IF NOT EXISTS commission_tiers (
    id                  uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    currency            text          NOT NULL DEFAULT 'IDR' CHECK (currency IN ('IDR', 'AUD', 'JPY')),
    min_monthly_revenue bigint        NOT NULL CHECK (min_monthly_revenue >= 0),
    max_monthly_revenue bigint        CHECK (max_monthly_revenue > min_monthly_revenue),
    commission_rate     numeric(5, 2) NOT NULL CHECK (commission_rate BETWEEN 10 AND 25),
    updated_at          timestamptz   DEFAULT now(),
    UNIQUE (currency, min_monthly_revenue)
);
INSERT INTO commission_tiers (currency, min_monthly_revenue, max_monthly_revenue, commission_rate)
SELECT v.* FROM (VALUES
    ('IDR', 0::bigint, 10000000::bigint, 25.00), ('IDR', 10000000, 50000000, 20.00), ('IDR', 50000000, 100000000, 15.00), ('IDR', 100000000, NULL, 10.00),
    ('AUD', 0, 1000, 25.00), ('AUD', 1000, 5000, 20.00), ('AUD', 5000, 10000, 15.00), ('AUD', 10000, NULL, 10.00),
    ('JPY', 0, 100000, 25.00), ('JPY', 100000, 500000, 20.00), ('JPY', 500000, 1000000, 15.00), ('JPY', 1000000, NULL, 10.00)
) AS v (currency, min_monthly_revenue, max_monthly_revenue, commission_rate)
WHERE NOT EXISTS (SELECT 1 FROM commission_tiers t WHERE t.currency = v.currency);

-- Voucher 'admin' disubsidi platform dan baru berlaku di space milik owner yang mengaktifkannya (voucher_activations).
-- Voucher 'spaceowner' hanya berlaku di space milik pembuatnya. Tabel users dan spaces ada di database lain,
-- jadi kolomnya tanpa foreign key; space_id diperiksa booking-service.
CREATE TABLE IF NOT EXISTS vouchers (
    id                  uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    code                varchar(32)   NOT NULL UNIQUE CHECK (code = upper(code)),
    name                varchar(120)  NOT NULL,
    created_by_role     varchar(16)   NOT NULL CHECK (created_by_role IN ('admin', 'spaceowner')),
    created_by_user_id  uuid          NOT NULL,
    discount_percent    numeric(5, 2) NOT NULL CHECK (discount_percent > 0 AND discount_percent <= 100),
    max_discount_amount bigint        CHECK (max_discount_amount > 0),
    min_transaction     bigint        NOT NULL DEFAULT 0 CHECK (min_transaction >= 0),
    currency            text          NOT NULL DEFAULT 'IDR' CHECK (currency IN ('IDR', 'AUD', 'JPY')),
    usage_limit         int           CHECK (usage_limit > 0),
    used_count          int           NOT NULL DEFAULT 0 CHECK (used_count >= 0),
    space_id            uuid,
    starts_at           timestamptz,
    ends_at             timestamptz,
    is_active           boolean       NOT NULL DEFAULT true,
    created_at          timestamptz   NOT NULL DEFAULT now(),
    CHECK (ends_at > starts_at),
    CHECK (created_by_role = 'spaceowner' OR space_id IS NULL)
);
CREATE INDEX IF NOT EXISTS vouchers_owner_idx ON vouchers (created_by_role, created_by_user_id, created_at DESC);

-- Voucher lama tetap privat: kodenya baru terlihat di halaman Promo setelah pemiliknya menyalakannya.
ALTER TABLE vouchers
    ADD COLUMN IF NOT EXISTS is_public   boolean       NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS description varchar(1000) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS terms       varchar(1000) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS image_url   varchar(500)  NOT NULL DEFAULT '';

-- Syarat pemakaian. Array kosong dan 0 berarti tidak dibatasi. windows berisi [{"days":[3],"from":"09:00","to":"13:00"}]:
-- hari 0 = Minggu, jam menurut zona waktu space.
ALTER TABLE vouchers
    ADD COLUMN IF NOT EXISTS windows    jsonb      NOT NULL DEFAULT '[]',
    ADD COLUMN IF NOT EXISTS min_hours  int        NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS room_ids   uuid[]     NOT NULL DEFAULT '{}';

-- Voucher publik yang disimpan customer untuk dipakai saat booking. users ada di database lain.
CREATE TABLE IF NOT EXISTS saved_vouchers (
    user_id    uuid        NOT NULL,
    voucher_id uuid        NOT NULL REFERENCES vouchers (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, voucher_id)
);

CREATE TABLE IF NOT EXISTS voucher_activations (
    voucher_id uuid        NOT NULL REFERENCES vouchers (id) ON DELETE CASCADE,
    owner_id   uuid        NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (voucher_id, owner_id)
);

-- Rincian uang disalin ke booking saat dibuat, jadi laporan tidak berubah ketika voucher, tier, atau tarif pajak diganti.
-- total_price selalu sama dengan total_paid_amount: angka yang ditagihkan, dicocokkan dengan webhook, dan di-refund.
ALTER TABLE bookings
    ADD COLUMN IF NOT EXISTS owner_id          uuid,
    ADD COLUMN IF NOT EXISTS voucher_id        uuid REFERENCES vouchers (id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS voucher_code      varchar(32),
    ADD COLUMN IF NOT EXISTS voucher_funded_by varchar(16) CHECK (voucher_funded_by IN ('admin', 'spaceowner')),
    ADD COLUMN IF NOT EXISTS subtotal_amount   bigint NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS discount_amount   bigint NOT NULL DEFAULT 0 CHECK (discount_amount >= 0),
    ADD COLUMN IF NOT EXISTS admin_fee_amount  bigint NOT NULL DEFAULT 0 CHECK (admin_fee_amount >= 0),
    ADD COLUMN IF NOT EXISTS tax_rate          numeric(5, 2) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS tax_amount        bigint NOT NULL DEFAULT 0 CHECK (tax_amount >= 0),
    ADD COLUMN IF NOT EXISTS total_paid_amount bigint NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS commission_rate   numeric(5, 2) NOT NULL DEFAULT 25.00,
    ADD COLUMN IF NOT EXISTS commission_amount bigint NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS owner_net_amount  bigint NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS invoice_number    varchar(64) UNIQUE,
    ADD COLUMN IF NOT EXISTS paid_at           timestamptz;
CREATE INDEX IF NOT EXISTS bookings_owner_paid_idx ON bookings (owner_id, paid_at);
CREATE INDEX IF NOT EXISTS bookings_paid_idx ON bookings (paid_at);

-- Booking dari sebelum ada komisi: seluruh harganya milik owner, tanpa biaya admin dan pajak.
UPDATE bookings SET subtotal_amount = total_price, total_paid_amount = total_price, owner_net_amount = total_price, commission_rate = 0
WHERE subtotal_amount = 0;
UPDATE bookings b SET paid_at = b.created_at
WHERE b.paid_at IS NULL AND (b.status IN ('CONFIRMED', 'COMPLETED')
   OR EXISTS (SELECT 1 FROM booking_cancellations c WHERE c.booking_id = b.id AND c.status = 'APPROVED'));

-- Nomor invoice berurutan per negara dan bulan, misalnya INV-ID-202612-0001. Dipanggil di transaksi yang mencatat pembayaran,
-- jadi nomornya tidak pernah kembar dan tidak ada yang terlewat.
CREATE TABLE IF NOT EXISTS invoice_counters (
    prefix      text PRIMARY KEY,
    last_number int NOT NULL
);
CREATE OR REPLACE FUNCTION next_invoice_number(currency text, paid_local timestamp) RETURNS text LANGUAGE plpgsql AS $$
DECLARE
    p text := 'INV-' || CASE currency WHEN 'AUD' THEN 'AU' WHEN 'JPY' THEN 'JP' WHEN 'MYR' THEN 'MY' WHEN 'SGD' THEN 'SG' ELSE 'ID' END || '-' || to_char(paid_local, 'YYYYMM') || '-';
    n int;
BEGIN
    INSERT INTO invoice_counters AS c (prefix, last_number) VALUES (p, 1)
    ON CONFLICT (prefix) DO UPDATE SET last_number = c.last_number + 1 RETURNING c.last_number INTO n;
    RETURN p || lpad(n::text, greatest(4, length(n::text)), '0');
END $$;
DO $$
DECLARE
    b record;
BEGIN
    FOR b IN SELECT id, currency, paid_at AT TIME ZONE timezone AS paid_local FROM bookings
             WHERE paid_at IS NOT NULL AND invoice_number IS NULL ORDER BY paid_at, id LOOP
        UPDATE bookings SET invoice_number = next_invoice_number(b.currency, b.paid_local) WHERE id = b.id;
    END LOOP;
END $$;

-- used_count adalah jumlah booking yang masih memakai voucher. Booking yang batal, dari jalur mana pun, mengembalikan kuotanya.
CREATE OR REPLACE FUNCTION release_voucher() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    UPDATE vouchers SET used_count = greatest(used_count - 1, 0) WHERE id = NEW.voucher_id;
    RETURN NULL;
END $$;
CREATE OR REPLACE TRIGGER bookings_release_voucher AFTER UPDATE OF status ON bookings FOR EACH ROW
    WHEN (NEW.status = 'CANCELLED' AND OLD.status <> 'CANCELLED' AND NEW.voucher_id IS NOT NULL)
    EXECUTE FUNCTION release_voucher();

-- Kebijakan disalin dari space saat booking dibuat, jadi owner tidak bisa menaikkan denda setelah customer membayar.
-- Booking yang sudah ada dibuat tanpa aturan denda, jadi dendanya 0%. reschedule_requested_* adalah jadwal terakhir yang diminta
-- lewat reschedule; start_time dan end_time selalu berisi jadwal yang berlaku.
DO $$
DECLARE
    first_run boolean := NOT EXISTS (SELECT 1 FROM information_schema.columns
        WHERE table_schema = current_schema() AND table_name = 'bookings' AND column_name = 'refund_amount');
BEGIN
    ALTER TABLE bookings
        ADD COLUMN IF NOT EXISTS reschedule_deadline_days    int           NOT NULL DEFAULT 1,
        ADD COLUMN IF NOT EXISTS cancel_free_days_before     int           NOT NULL DEFAULT 3,
        ADD COLUMN IF NOT EXISTS late_cancel_penalty_percent numeric(5, 2) NOT NULL DEFAULT 0
            CHECK (late_cancel_penalty_percent >= 0 AND late_cancel_penalty_percent <= 100),
        ADD COLUMN IF NOT EXISTS reschedule_count            int           NOT NULL DEFAULT 0,
        ADD COLUMN IF NOT EXISTS reschedule_requested_start  timestamptz,
        ADD COLUMN IF NOT EXISTS reschedule_requested_end    timestamptz,
        ADD COLUMN IF NOT EXISTS cancel_penalty_amount       bigint        NOT NULL DEFAULT 0 CHECK (cancel_penalty_amount >= 0),
        ADD COLUMN IF NOT EXISTS refund_amount               bigint        NOT NULL DEFAULT 0 CHECK (refund_amount >= 0);
    IF first_run THEN -- Pembatalan sebelum aturan ini mengembalikan seluruh pembayaran.
        UPDATE bookings SET refund_amount = total_paid_amount, commission_amount = 0, owner_net_amount = 0
        WHERE status = 'CANCELLED' AND paid_at IS NOT NULL;
    END IF;
END $$;

-- Alasan yang ditulis pihak yang menolak pembatalan. NULL di penolakan lama.
ALTER TABLE booking_cancellations ADD COLUMN IF NOT EXISTS response_note text;

-- Kunci dari browser: permintaan yang sama dan dikirim dua kali menghasilkan satu booking.
ALTER TABLE bookings ADD COLUMN IF NOT EXISTS idempotency_key varchar(64);
CREATE UNIQUE INDEX IF NOT EXISTS bookings_idempotency_idx ON bookings (renter_id, idempotency_key) WHERE idempotency_key IS NOT NULL;

-- Jadwal saat booking dibuat, tidak berubah saat reschedule. Denda dihitung dari yang lebih awal antara kolom ini dan start_time.
-- Dipakai lagi kalau customer menutup halaman pembayaran sebelum selesai.
ALTER TABLE bookings ADD COLUMN IF NOT EXISTS payment_url text;
ALTER TABLE bookings ADD COLUMN IF NOT EXISTS original_start_at timestamptz;
UPDATE bookings SET original_start_at = start_time WHERE original_start_at IS NULL;

-- Saldo owner = pendapatan bersih dari booking yang sudah selesai (dihitung dari bookings) dikurangi withdrawn. Baris ini dikunci
-- FOR UPDATE setiap kali saldo ditarik atau dikembalikan, jadi dua permintaan bersamaan tidak bisa memakai uang yang sama.
CREATE TABLE IF NOT EXISTS owner_wallets (
    owner_id  uuid   NOT NULL,
    currency  text   NOT NULL CHECK (currency IN ('IDR', 'AUD', 'JPY')),
    withdrawn bigint NOT NULL DEFAULT 0 CHECK (withdrawn >= 0),
    PRIMARY KEY (owner_id, currency)
);
-- Rekening disalin saat pengajuan dibuat, jadi mengganti rekening tidak mengubah tujuan payout yang sedang diproses.
-- owner_id dan processed_by tanpa foreign key karena tabel users ada di auth_db.
CREATE TABLE IF NOT EXISTS payout_requests (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id       uuid         NOT NULL,
    bank_name      varchar(64)  NOT NULL,
    account_number varchar(64)  NOT NULL,
    account_holder varchar(120) NOT NULL,
    currency       text         NOT NULL DEFAULT 'IDR' CHECK (currency IN ('IDR', 'AUD', 'JPY')),
    amount         bigint       NOT NULL CHECK (amount > 0),
    status         varchar(20)  NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'PROCESSING', 'PAID', 'REJECTED')),
    admin_note     text,
    processed_by   uuid,
    processed_at   timestamptz,
    created_at     timestamptz  NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS payout_requests_owner_idx ON payout_requests (owner_id, created_at DESC);
CREATE INDEX IF NOT EXISTS payout_requests_status_idx ON payout_requests (status, created_at);

-- Check-in di lokasi. Token dibuat saat booking lunas dan tampil sebagai QR milik penyewanya. checked_in_by adalah pemilik space
-- yang men-scan, atau penyewa yang check-in sendiri lewat QR di lokasi; NULL untuk portal staf. Tanpa foreign key karena tabel users ada di auth_db.
ALTER TABLE bookings
    ADD COLUMN IF NOT EXISTS checkin_token varchar(64) UNIQUE,
    ADD COLUMN IF NOT EXISTS checked_in_at timestamptz,
    ADD COLUMN IF NOT EXISTS checked_in_by uuid;
CREATE INDEX IF NOT EXISTS bookings_unfinished_idx ON bookings (end_time) WHERE status IN ('CONFIRMED', 'CHECKED_IN');

-- Riwayat perubahan. Dicatat trigger, jadi semua jalur perubahan tercatat tanpa bergantung pada kode aplikasi.
-- changes: {kolom: [sebelum, sesudah]}; null berarti nilainya rahasia dan hanya dicatat bahwa ia berubah.
CREATE TABLE IF NOT EXISTS change_history (
    id         bigserial PRIMARY KEY,
    entity     text        NOT NULL,
    row_id     text        NOT NULL DEFAULT '',
    action     text        NOT NULL,
    actor_id   text        NOT NULL DEFAULT '', -- kosong berarti sistem, atau pengunjung tanpa login
    actor_role text        NOT NULL DEFAULT '',
    owners     text[]      NOT NULL DEFAULT '{}', -- selain admin, hanya mereka yang boleh melihatnya
    changes    jsonb       NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS change_history_owners_idx ON change_history USING gin (owners);

-- Argumen: kolom pemilik, kolom yang dicatat, kolom rahasia. Kolom pemilik "space_id" diterjemahkan ke pemilik space-nya.
CREATE OR REPLACE FUNCTION record_change() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    o     jsonb := CASE WHEN TG_OP = 'INSERT' THEN '{}'::jsonb ELSE to_jsonb(OLD) END;
    n     jsonb := CASE WHEN TG_OP = 'DELETE' THEN '{}'::jsonb ELSE to_jsonb(NEW) END;
    diff  jsonb := '{}';
    who   text[] := '{}';
    actor text := coalesce(current_setting('app.actor', true), '');
    col   text;
    v     text;
BEGIN
    FOREACH col IN ARRAY string_to_array(TG_ARGV[1], ',') LOOP
        CONTINUE WHEN coalesce(o -> col, 'null') = coalesce(n -> col, 'null');
        IF col = ANY (string_to_array(TG_ARGV[2], ',')) THEN
            diff := diff || jsonb_build_object(col, NULL);
        ELSIF col = 'account_number' THEN
            diff := diff || jsonb_build_object(col, jsonb_build_array('••••' || right(o ->> col, 4), '••••' || right(n ->> col, 4)));
        ELSE
            diff := diff || jsonb_build_object(col, jsonb_build_array(o -> col, n -> col));
        END IF;
    END LOOP;
    IF diff = '{}' THEN
        RETURN NULL;
    END IF;
    FOREACH col IN ARRAY string_to_array(TG_ARGV[0], ',') LOOP
        v := coalesce(n ->> col, o ->> col);
        IF col = 'space_id' THEN
            SELECT provider_id::text INTO v FROM spaces WHERE id = v::uuid;
        END IF;
        IF v IS NOT NULL THEN
            who := who || v;
        END IF;
    END LOOP;
    INSERT INTO change_history (entity, row_id, action, actor_id, actor_role, owners, changes)
    VALUES (TG_TABLE_NAME, coalesce(n ->> 'id', o ->> 'id', ''), lower(TG_OP), split_part(actor, '|', 1), split_part(actor, '|', 2), who, diff);
    RETURN NULL;
END $$;

CREATE OR REPLACE FUNCTION keep_history() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'riwayat perubahan tidak boleh diubah atau dihapus';
END $$;
CREATE OR REPLACE TRIGGER change_history_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON change_history
    FOR EACH STATEMENT EXECUTE FUNCTION keep_history();
CREATE OR REPLACE TRIGGER bookings_history AFTER INSERT OR UPDATE OR DELETE ON bookings
    FOR EACH ROW EXECUTE FUNCTION record_change('renter_id,owner_id',
    'status,space_title,start_time,end_time,total_price,billing_name,billing_tax_id,billing_address', '');
CREATE OR REPLACE TRIGGER booking_cancellations_history AFTER INSERT OR UPDATE OR DELETE ON booking_cancellations
    FOR EACH ROW EXECUTE FUNCTION record_change('requested_by',
    'status,reason,owner_approved,customer_approved,response_note', '');
CREATE OR REPLACE TRIGGER commission_tiers_history AFTER INSERT OR UPDATE OR DELETE ON commission_tiers
    FOR EACH ROW EXECUTE FUNCTION record_change('',
    'currency,min_monthly_revenue,max_monthly_revenue,commission_rate', '');
CREATE OR REPLACE TRIGGER vouchers_history AFTER INSERT OR UPDATE OR DELETE ON vouchers
    FOR EACH ROW EXECUTE FUNCTION record_change('created_by_user_id',
    'code,name,discount_percent,max_discount_amount,min_transaction,usage_limit,starts_at,ends_at,is_active', '');
CREATE OR REPLACE TRIGGER voucher_activations_history AFTER INSERT OR UPDATE OR DELETE ON voucher_activations
    FOR EACH ROW EXECUTE FUNCTION record_change('owner_id',
    'voucher_id', '');
CREATE OR REPLACE TRIGGER payout_requests_history AFTER INSERT OR UPDATE OR DELETE ON payout_requests
    FOR EACH ROW EXECUTE FUNCTION record_change('owner_id',
    'status,amount,currency,bank_name,account_number,admin_note', '');

-- Arsip: data lama tidak dihapus, hanya disembunyikan dari daftar customer dan spaceowner. Saldo, laporan pajak, dan unduhan
-- bulanan tetap menghitungnya, dan admin membacanya lewat GET /admin/archive.
ALTER TABLE bookings ADD COLUMN IF NOT EXISTS archived_at timestamptz;
ALTER TABLE payout_requests ADD COLUMN IF NOT EXISTS archived_at timestamptz;

-- Pengingat yang sudah dikirim. start_time ikut jadi kunci, jadi jadwal yang dipindah diingatkan lagi.
CREATE TABLE IF NOT EXISTS booking_reminders (
    booking_id uuid        NOT NULL REFERENCES bookings (id) ON DELETE CASCADE,
    kind       text        NOT NULL CHECK (kind IN ('day', 'hour', 'payment')),
    start_time timestamptz NOT NULL,
    sent_at    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (booking_id, kind, start_time)
);

-- Jadwal yang ditutup owner (perawatan, sewa di luar aplikasi). Diperlakukan seperti slot terisi.
CREATE TABLE IF NOT EXISTS room_blackouts (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    space_id   uuid        NOT NULL,
    room_id    uuid        NOT NULL,
    start_time timestamptz NOT NULL,
    end_time   timestamptz NOT NULL,
    reason     text        NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (end_time > start_time)
);
CREATE INDEX IF NOT EXISTS room_blackouts_room_idx ON room_blackouts (room_id, end_time);

-- Metode yang dipilih customer. Kosong berarti dipilih di halaman payment gateway (tanpa biaya kartu).
ALTER TABLE bookings ADD COLUMN IF NOT EXISTS payment_method  text   NOT NULL DEFAULT '' CHECK (payment_method IN ('', 'qris', 'va', 'card', 'balance'));
ALTER TABLE bookings ADD COLUMN IF NOT EXISTS card_fee_amount bigint NOT NULL DEFAULT 0 CHECK (card_fee_amount >= 0);

-- Diisi setelah auth-service memastikan tidak ada saldo yang tertahan untuk booking saldo yang batal.
ALTER TABLE bookings ADD COLUMN IF NOT EXISTS balance_voided_at timestamptz;

-- Malaysia dan Singapura: perlebar daftar di CHECK yang sudah ada. Aman diulang.
DO $$
DECLARE
    c record;
    def text;
BEGIN
    FOR c IN SELECT conrelid::regclass AS tbl, conname, pg_get_constraintdef(oid) AS def FROM pg_constraint
             WHERE contype = 'c' AND connamespace = current_schema()::regnamespace LOOP
        def := c.def;
        IF def LIKE '%''JPY''%' AND def NOT LIKE '%''SGD''%' THEN
            def := regexp_replace(def, ', ''JPY''::(text|character varying)', ', ''JPY''::\1, ''MYR''::\1, ''SGD''::\1');
        END IF;
        IF def LIKE '%''JP''%' AND def NOT LIKE '%''SG''%' THEN
            def := regexp_replace(def, ', ''JP''::(text|character varying)', ', ''JP''::\1, ''MY''::\1, ''SG''::\1');
        END IF;
        IF def LIKE '%''RESIDENCE_CARD''%' AND def NOT LIKE '%''MYKAD''%' THEN
            def := regexp_replace(def, ', ''RESIDENCE_CARD''::(text|character varying)', ', ''RESIDENCE_CARD''::\1, ''MYKAD''::\1, ''NRIC''::\1');
        END IF;
        IF def <> c.def THEN
            EXECUTE format('ALTER TABLE %s DROP CONSTRAINT %I, ADD CONSTRAINT %I %s', c.tbl, c.conname, c.conname, def);
        END IF;
    END LOOP;
END $$;

INSERT INTO commission_tiers (currency, min_monthly_revenue, max_monthly_revenue, commission_rate)
SELECT v.* FROM (VALUES
    ('MYR', 0::bigint, 3000::bigint, 25.00), ('MYR', 3000, 15000, 20.00), ('MYR', 15000, 30000, 15.00), ('MYR', 30000, NULL, 10.00),
    ('SGD', 0, 1000, 25.00), ('SGD', 1000, 5000, 20.00), ('SGD', 5000, 10000, 15.00), ('SGD', 10000, NULL, 10.00)
) AS v (currency, min_monthly_revenue, max_monthly_revenue, commission_rate)
WHERE NOT EXISTS (SELECT 1 FROM commission_tiers t WHERE t.currency = v.currency);

-- Komplain setelah check-in: satu per booking, dengan bukti foto dan video di penyimpanan privat. Selama belum diputuskan,
-- dana sewa booking itu ditahan. proposed_amount adalah tawaran terakhir; amount adalah keputusan admin.
CREATE TABLE IF NOT EXISTS booking_complaints (
    id                 uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id         uuid        NOT NULL UNIQUE REFERENCES bookings (id),
    reason             text        NOT NULL,
    evidence           text[]      NOT NULL,
    status             text        NOT NULL DEFAULT 'OPEN' CHECK (status IN ('OPEN', 'AGREED', 'ESCALATED', 'RESOLVED', 'REJECTED', 'WITHDRAWN')),
    proposed_amount    bigint      NOT NULL CHECK (proposed_amount > 0),
    proposed_by        text        NOT NULL CHECK (proposed_by IN ('customer', 'owner')),
    history            jsonb       NOT NULL DEFAULT '[]',
    amount             bigint      NOT NULL DEFAULT 0 CHECK (amount >= 0),
    admin_note         text        NOT NULL DEFAULT '',
    decided_by         uuid,
    refund_credited_at timestamptz,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now()
);

-- Catatan akses (kode pintu, petunjuk masuk) yang ditulis owner: bawaan per ruangan, bisa diganti per booking.
-- Hanya dikirim ke penyewa yang bookingnya lunas dan masih berjalan.
ALTER TABLE bookings ADD COLUMN IF NOT EXISTS access_note text NOT NULL DEFAULT '';
CREATE TABLE IF NOT EXISTS room_access_notes (
    room_id    uuid          PRIMARY KEY,
    space_id   uuid          NOT NULL,
    note       varchar(500)  NOT NULL,
    updated_at timestamptz   NOT NULL DEFAULT now()
);

-- Data pembeli untuk reimburse. Opsional, diisi penyewa sesudah lunas sampai 7 hari setelah sesi.
ALTER TABLE bookings
    ADD COLUMN IF NOT EXISTS billing_name    varchar(150) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS billing_tax_id  varchar(30)  NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS billing_address varchar(300) NOT NULL DEFAULT '';

-- Item tambahan yang dibayar bersama booking. Nama dan harga disalin saat dipesan. amount 0 untuk item hadiah voucher.
CREATE TABLE IF NOT EXISTS booking_addons (
    booking_id   uuid         NOT NULL REFERENCES bookings (id) ON DELETE CASCADE,
    addon_id     uuid         NOT NULL,
    name         varchar(120) NOT NULL,
    addon_type   varchar(8)   NOT NULL,
    pricing_unit varchar(16)  NOT NULL,
    unit_price   bigint       NOT NULL CHECK (unit_price >= 0),
    quantity     int          NOT NULL CHECK (quantity > 0),
    amount       bigint       NOT NULL CHECK (amount >= 0),
    stock_limit  int,
    PRIMARY KEY (booking_id, addon_id)
);
CREATE INDEX IF NOT EXISTS booking_addons_addon_idx ON booking_addons (addon_id);
ALTER TABLE bookings ADD COLUMN IF NOT EXISTS addon_amount bigint NOT NULL DEFAULT 0 CHECK (addon_amount >= 0);
ALTER TABLE vouchers
    ADD COLUMN IF NOT EXISTS free_addon_id   uuid,
    ADD COLUMN IF NOT EXISTS free_addon_name varchar(120) NOT NULL DEFAULT '';
-- Voucher item gratis boleh tanpa diskon.
ALTER TABLE vouchers DROP CONSTRAINT IF EXISTS vouchers_discount_percent_check;
ALTER TABLE vouchers DROP CONSTRAINT IF EXISTS vouchers_benefit_check;
ALTER TABLE vouchers ADD CONSTRAINT vouchers_benefit_check
    CHECK (discount_percent >= 0 AND discount_percent <= 100 AND (discount_percent > 0 OR free_addon_id IS NOT NULL));

-- Tagihan tambahan sesudah booking lunas. Begitu dibayar, nilainya dilebur ke baris booking, jadi pencairan, komisi, denda,
-- komplain, dan laporan ikut tanpa hitungan terpisah. REFUNDED: uang diterima lalu dikembalikan (ditolak owner atau terlambat).
CREATE TABLE IF NOT EXISTS booking_charges (
    id              uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id      uuid         NOT NULL REFERENCES bookings (id) ON DELETE CASCADE,
    kind            varchar(16)  NOT NULL CHECK (kind IN ('ADDON', 'RESCHEDULE')),
    lines           jsonb        NOT NULL DEFAULT '[]',
    rent_amount     bigint       NOT NULL DEFAULT 0 CHECK (rent_amount >= 0),
    addon_amount    bigint       NOT NULL DEFAULT 0 CHECK (addon_amount >= 0),
    tax_amount      bigint       NOT NULL DEFAULT 0,
    card_fee_amount bigint       NOT NULL DEFAULT 0,
    total           bigint       NOT NULL CHECK (total > 0),
    commission      bigint       NOT NULL DEFAULT 0,
    owner_net       bigint       NOT NULL DEFAULT 0,
    currency        text         NOT NULL,
    payment_method  varchar(16)  NOT NULL DEFAULT '',
    payment_ref_id  varchar(128),
    payment_url     text,
    status          varchar(16)  NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'PAID', 'CANCELLED', 'REFUNDED')),
    new_start       timestamptz,
    new_end         timestamptz,
    idempotency_key varchar(64),
    served_at       timestamptz,
    paid_at         timestamptz,
    credited_at     timestamptz, -- refund sudah dikembalikan
    voided_at       timestamptz, -- saldo yang batal sudah dipastikan
    created_at      timestamptz  NOT NULL DEFAULT now(),
    UNIQUE (booking_id, idempotency_key)
);
CREATE INDEX IF NOT EXISTS booking_charges_booking_idx ON booking_charges (booking_id, created_at);

-- Paket jam per ruangan. Yang sudah dibeli menyimpan salinan syaratnya, jadi mengubah paket tidak mengubah pembelian lama.
CREATE TABLE IF NOT EXISTS hour_packages (
    id          uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id    uuid         NOT NULL,
    space_id    uuid         NOT NULL,
    room_id     uuid         NOT NULL,
    title       text         NOT NULL,
    name        varchar(120) NOT NULL,
    hours       int          NOT NULL CHECK (hours BETWEEN 2 AND 500),
    price       bigint       NOT NULL CHECK (price >= hours),
    currency    text         NOT NULL,
    valid_days  int          NOT NULL CHECK (valid_days BETWEEN 1 AND 730),
    days        jsonb        NOT NULL DEFAULT '[0,1,2,3,4,5,6]',
    from_hour   int          NOT NULL DEFAULT 0,
    to_hour     int          NOT NULL DEFAULT 24,
    is_active   boolean      NOT NULL DEFAULT true,
    created_at  timestamptz  NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS hour_packages_space_idx ON hour_packages (space_id);

-- Pembelian paket. blocked_hours: jam yang kembali karena booking dibatalkan owner atau admin; kalau tidak terpakai, di-refund.
CREATE TABLE IF NOT EXISTS package_purchases (
    id              uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    package_id      uuid        NOT NULL REFERENCES hour_packages (id),
    renter_id       uuid        NOT NULL,
    owner_id        uuid        NOT NULL,
    space_id        uuid        NOT NULL,
    room_id         uuid        NOT NULL,
    title           text        NOT NULL,
    name            text        NOT NULL,
    hours_total     int         NOT NULL,
    hours_used      int         NOT NULL DEFAULT 0 CHECK (hours_used BETWEEN 0 AND hours_total),
    blocked_hours   int         NOT NULL DEFAULT 0,
    price           bigint      NOT NULL,
    admin_fee       bigint      NOT NULL,
    tax_rate        numeric     NOT NULL,
    tax_amount      bigint      NOT NULL,
    card_fee        bigint      NOT NULL DEFAULT 0,
    total           bigint      NOT NULL CHECK (total > 0),
    commission_rate numeric     NOT NULL,
    currency        text        NOT NULL,
    valid_days      int         NOT NULL,
    days            jsonb       NOT NULL,
    from_hour       int         NOT NULL,
    to_hour         int         NOT NULL,
    payment_method  text        NOT NULL DEFAULT '',
    payment_ref_id  text,
    payment_url     text        NOT NULL DEFAULT '',
    status          text        NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'ACTIVE', 'CLOSED', 'CANCELLED', 'REFUNDED')),
    expires_at      timestamptz,
    paid_at         timestamptz,
    closed_at       timestamptz,
    owner_net_forfeit  bigint   NOT NULL DEFAULT 0, -- bagian owner dari sisa jam yang hangus
    refund_amount      bigint   NOT NULL DEFAULT 0,
    refund_credited_at timestamptz,
    voided_at          timestamptz,
    idempotency_key text,
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (renter_id, idempotency_key)
);
CREATE INDEX IF NOT EXISTS package_purchases_renter_idx ON package_purchases (renter_id, created_at DESC);

-- package_rent dan package_tax: bagian booking yang dibayar dengan jam paket; tidak pernah dikembalikan sebagai uang.
ALTER TABLE bookings
    ADD COLUMN IF NOT EXISTS package_id   uuid REFERENCES package_purchases (id),
    ADD COLUMN IF NOT EXISTS package_rent bigint NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS package_tax  bigint NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS package_hours int   NOT NULL DEFAULT 0;

-- Tagihan susulan juga dipakai untuk tambah jam.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'booking_charges'::regclass AND conname = 'booking_charges_kind_check'
                   AND pg_get_constraintdef(oid) LIKE '%EXTEND%') THEN
        ALTER TABLE booking_charges DROP CONSTRAINT IF EXISTS booking_charges_kind_check;
        ALTER TABLE booking_charges ADD CONSTRAINT booking_charges_kind_check CHECK (kind IN ('ADDON', 'RESCHEDULE', 'EXTEND'));
    END IF;
END $$;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'bookings'::regclass AND conname = 'bookings_payment_method_check'
                   AND pg_get_constraintdef(oid) LIKE '%package%') THEN
        ALTER TABLE bookings DROP CONSTRAINT IF EXISTS bookings_payment_method_check;
        ALTER TABLE bookings ADD CONSTRAINT bookings_payment_method_check CHECK (payment_method IN ('', 'qris', 'va', 'card', 'balance', 'package'));
    END IF;
END $$;

-- Kapan booking lunas dibatalkan; pajaknya keluar dari saldo pajak pada masa ini.
ALTER TABLE bookings ADD COLUMN IF NOT EXISTS cancelled_at timestamptz;
UPDATE bookings b SET cancelled_at = c.updated_at FROM booking_cancellations c
WHERE c.booking_id = b.id AND c.status = 'APPROVED' AND b.status = 'CANCELLED' AND b.cancelled_at IS NULL;

-- Setoran pajak LockinSpace ke pemerintah. Catatan yang salah tidak dihapus, hanya dibatalkan.
CREATE TABLE IF NOT EXISTS tax_remittances (
    id         uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    currency   text        NOT NULL,
    period     char(7)     NOT NULL,
    amount     bigint      NOT NULL CHECK (amount > 0),
    paid_on    date        NOT NULL,
    reference  varchar(80) NOT NULL,
    created_by uuid        NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    voided_at  timestamptz
);
CREATE UNIQUE INDEX IF NOT EXISTS tax_remittances_reference_idx ON tax_remittances (currency, reference) WHERE voided_at IS NULL;

-- Antrean jam yang sudah penuh. offered_at: kapan giliran diberikan; lewat dari masa tawarnya, giliran pindah.
CREATE TABLE IF NOT EXISTS waitlist (
    id         uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid        NOT NULL,
    space_id   uuid        NOT NULL,
    room_id    uuid        NOT NULL,
    title      text        NOT NULL,
    slug       text        NOT NULL,
    timezone   text        NOT NULL,
    start_time timestamptz NOT NULL,
    hours      int         NOT NULL CHECK (hours > 0),
    offered_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, room_id, start_time, hours)
);
CREATE INDEX IF NOT EXISTS waitlist_start_idx ON waitlist (start_time, created_at);

-- Kalender luar per ruangan. provider sekarang selalu 'ical'; 'google' disiapkan untuk sync dua arah nanti.
CREATE TABLE IF NOT EXISTS room_calendars (
    room_id        uuid        PRIMARY KEY,
    space_id       uuid        NOT NULL,
    provider       text        NOT NULL DEFAULT 'ical',
    url            text        NOT NULL,
    timezone       text        NOT NULL,
    last_synced_at timestamptz,
    failed         boolean     NOT NULL DEFAULT false,
    created_at     timestamptz NOT NULL DEFAULT now()
);
-- Blokir hasil impor diganti seluruhnya setiap sync. external_uid disimpan untuk mencocokkan jadwal saat sync dua arah.
ALTER TABLE room_blackouts
    ADD COLUMN IF NOT EXISTS source       text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS external_uid text NOT NULL DEFAULT '';

-- Pengaturan platform yang bisa diubah superadmin. Belum ada barisnya berarti mati (PPN: LockinSpace belum PKP).
CREATE TABLE IF NOT EXISTS platform_settings (
    key        text        PRIMARY KEY,
    enabled    boolean     NOT NULL,
    updated_by uuid        NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- Event dari space owner (perlu disetujui) atau admin (langsung tayang). Yang sudah tayang tidak bisa dibatalkan atau dipindah.
-- start_time dan end_time disimpan sebagai saat absolut; timezone untuk menampilkannya.
CREATE TABLE IF NOT EXISTS events (
    id             uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    slug           text         NOT NULL UNIQUE,
    organizer_id   uuid         NOT NULL,
    organizer_role text         NOT NULL,
    title          varchar(120) NOT NULL,
    description    text         NOT NULL,
    city           varchar(80)  NOT NULL,
    venue          varchar(200) NOT NULL,
    space_id       uuid,
    room_id        uuid,
    space_name     text         NOT NULL DEFAULT '',
    space_slug     text         NOT NULL DEFAULT '',
    timezone       text         NOT NULL,
    start_time     timestamptz  NOT NULL,
    end_time       timestamptz  NOT NULL,
    youtube        text         NOT NULL DEFAULT '',
    image          text         NOT NULL DEFAULT '',
    status         text         NOT NULL CHECK (status IN ('PENDING', 'PUBLISHED', 'REJECTED')),
    pinned         boolean      NOT NULL DEFAULT false,
    reject_note    text         NOT NULL DEFAULT '',
    reviewed_by    uuid,
    created_at     timestamptz  NOT NULL DEFAULT now(),
    CHECK (end_time > start_time)
);
CREATE INDEX IF NOT EXISTS events_public_idx ON events (status, end_time);
CREATE INDEX IF NOT EXISTS events_organizer_idx ON events (organizer_id, created_at DESC);

-- Tiket event. Harga dan kuota tidak diubah sesudah dibuat. sold termasuk yang masih menunggu pembayaran.
ALTER TABLE events ADD COLUMN IF NOT EXISTS currency text NOT NULL DEFAULT 'IDR';
CREATE TABLE IF NOT EXISTS ticket_types (
    id       uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id uuid        NOT NULL REFERENCES events (id) ON DELETE CASCADE,
    position int         NOT NULL,
    name     varchar(60) NOT NULL,
    price    bigint      NOT NULL CHECK (price >= 0),
    quota    int         NOT NULL CHECK (quota > 0),
    sold     int         NOT NULL DEFAULT 0 CHECK (sold >= 0 AND sold <= quota)
);
CREATE INDEX IF NOT EXISTS ticket_types_event_idx ON ticket_types (event_id, position);

CREATE TABLE IF NOT EXISTS ticket_orders (
    id              uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id        uuid        NOT NULL REFERENCES events (id),
    type_id         uuid        NOT NULL REFERENCES ticket_types (id),
    buyer_id        uuid        NOT NULL,
    quantity        int         NOT NULL CHECK (quantity > 0),
    total           bigint      NOT NULL CHECK (total >= 0),
    commission      bigint      NOT NULL, -- bagian LockinSpace
    organizer_net   bigint      NOT NULL,
    currency        text        NOT NULL,
    payment_method  text        NOT NULL DEFAULT '',
    payment_ref_id  text,
    payment_url     text        NOT NULL DEFAULT '',
    status          text        NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'PAID', 'CANCELLED', 'REFUNDED')),
    refund_credited_at timestamptz,
    voided_at       timestamptz,
    idempotency_key text,
    paid_at         timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (buyer_id, idempotency_key)
);
CREATE INDEX IF NOT EXISTS ticket_orders_buyer_idx ON ticket_orders (buyer_id, event_id);

-- Satu baris per orang yang masuk; code adalah isi QR-nya.
CREATE TABLE IF NOT EXISTS tickets (
    code          text        PRIMARY KEY DEFAULT replace(gen_random_uuid()::text, '-', ''),
    order_id      uuid        NOT NULL REFERENCES ticket_orders (id)
);
CREATE INDEX IF NOT EXISTS tickets_order_idx ON tickets (order_id);

-- Periode penjualan (kosong: sejak tayang sampai acara selesai) dan tiket untuk satu tanggal (kosong: semua hari).
ALTER TABLE events
    ADD COLUMN IF NOT EXISTS sales_start timestamptz,
    ADD COLUMN IF NOT EXISTS sales_end   timestamptz;
ALTER TABLE ticket_types ADD COLUMN IF NOT EXISTS day date;

-- Dokumen pendukung pengajuan event (privat, di penyimpanan bukti) dan bagi hasil tiket yang bisa diatur superadmin.
CREATE TABLE IF NOT EXISTS event_documents (
    event_id uuid         NOT NULL REFERENCES events (id) ON DELETE CASCADE,
    position int          NOT NULL,
    file     text         NOT NULL,
    name     varchar(150) NOT NULL,
    PRIMARY KEY (event_id, file)
);
ALTER TABLE events ADD COLUMN IF NOT EXISTS commission_pct int NOT NULL DEFAULT 20;
ALTER TABLE platform_settings ADD COLUMN IF NOT EXISTS value int NOT NULL DEFAULT 0;

-- Hari acara: satu tiket masuk sekali per hari. Event yang gagal diselenggarakan dibatalkan admin (CANCELLED).
CREATE TABLE IF NOT EXISTS ticket_checkins (
    code       text        NOT NULL REFERENCES tickets (code),
    day        date        NOT NULL,
    scanned_by uuid,
    at         timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (code, day)
);
ALTER TABLE tickets DROP COLUMN IF EXISTS checked_in_at;
ALTER TABLE events DROP CONSTRAINT IF EXISTS events_status_check;
ALTER TABLE events ADD CONSTRAINT events_status_check CHECK (status IN ('PENDING', 'PUBLISHED', 'REJECTED', 'CANCELLED'));

-- Sesi event: satu event bisa dibagi beberapa sesi, masing-masing dengan kuota peserta yang berlaku untuk semua jenis tiket.
-- Seperti harga dan kuota tiket, sesi tidak diubah sesudah dibuat. Jamnya jam setempat acara.
CREATE TABLE IF NOT EXISTS event_sessions (
    id         uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id   uuid        NOT NULL REFERENCES events (id) ON DELETE CASCADE,
    position   int         NOT NULL,
    name       varchar(60) NOT NULL,
    day        date        NOT NULL,
    start_time time        NOT NULL,
    end_time   time        NOT NULL,
    capacity   int         NOT NULL CHECK (capacity > 0),
    sold       int         NOT NULL DEFAULT 0 CHECK (sold >= 0 AND sold <= capacity),
    CHECK (end_time > start_time)
);
CREATE INDEX IF NOT EXISTS event_sessions_event_idx ON event_sessions (event_id, position);
ALTER TABLE ticket_orders ADD COLUMN IF NOT EXISTS session_id uuid REFERENCES event_sessions (id);

-- Experience / tour guide: kegiatan berulang yang dipandu host, dibooking per tanggal dan jam. Terpisah dari event bertiket.
-- host_id dan community_id milik auth_db, meeting_space_id milik space_db, jadi tanpa foreign key.
CREATE TABLE IF NOT EXISTS experiences (
    id                      uuid          PRIMARY KEY DEFAULT gen_random_uuid(),
    slug                    text          NOT NULL UNIQUE,
    title                   varchar(120)  NOT NULL,
    summary                 text          NOT NULL,
    description             text          NOT NULL,
    city                    varchar(80)   NOT NULL,
    category                varchar(20)   NOT NULL CHECK (category IN ('walking-tour', 'photo-walk', 'culinary', 'craft', 'culture', 'other')),
    duration_minutes        int           NOT NULL CHECK (duration_minutes BETWEEN 30 AND 720),
    meeting_point_text      text          NOT NULL,
    meeting_space_id        uuid,
    meeting_space_name      text          NOT NULL DEFAULT '',
    meeting_space_slug      text          NOT NULL DEFAULT '',
    host_id                 uuid          NOT NULL,
    host_role               text          NOT NULL,
    community_id            uuid,
    included_items          text[]        NOT NULL DEFAULT '{}',
    excluded_items          text[]        NOT NULL DEFAULT '{}',
    cover_image_url         text          NOT NULL DEFAULT '',
    gallery_urls            text[]        NOT NULL DEFAULT '{}',
    open_price_per_person   bigint        CHECK (open_price_per_person > 0),
    private_price_per_group bigint        CHECK (private_price_per_group > 0),
    max_group_size          int           NOT NULL CHECK (max_group_size BETWEEN 1 AND 50),
    currency                text          NOT NULL DEFAULT 'IDR',
    timezone                text          NOT NULL DEFAULT 'Asia/Jakarta',
    -- Disalin saat dibuat, supaya perubahan tarif tidak mengubah kesepakatan lama.
    commission_pct          int           NOT NULL DEFAULT 20 CHECK (commission_pct BETWEEN 0 AND 100),
    status                  varchar(20)   NOT NULL DEFAULT 'DRAFT' CHECK (status IN ('DRAFT', 'PENDING_APPROVAL', 'PUBLISHED', 'PAUSED')),
    review_note             text          NOT NULL DEFAULT '',
    reviewed_by             uuid,
    created_at              timestamptz   NOT NULL DEFAULT now(),
    updated_at              timestamptz   NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS experiences_host_idx ON experiences (host_id);

CREATE TABLE IF NOT EXISTS experience_itineraries (
    id            uuid          PRIMARY KEY DEFAULT gen_random_uuid(),
    experience_id uuid          NOT NULL REFERENCES experiences (id) ON DELETE CASCADE,
    step_order    int           NOT NULL,
    time_label    varchar(10)   NOT NULL,
    title         varchar(120)  NOT NULL,
    description   text          NOT NULL DEFAULT '',
    UNIQUE (experience_id, step_order)
);

CREATE TABLE IF NOT EXISTS experience_slots (
    id            uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    experience_id uuid        NOT NULL REFERENCES experiences (id) ON DELETE CASCADE,
    slot_date     date        NOT NULL,
    start_time    time        NOT NULL,
    end_time      time        NOT NULL,
    booking_mode  varchar(7)  NOT NULL CHECK (booking_mode IN ('OPEN', 'PRIVATE')),
    capacity      int         NOT NULL CHECK (capacity > 0),
    booked_count  int         NOT NULL DEFAULT 0 CHECK (booked_count >= 0 AND booked_count <= capacity),
    status        varchar(10) NOT NULL DEFAULT 'AVAILABLE' CHECK (status IN ('AVAILABLE', 'FULL', 'CANCELLED')),
    CHECK (end_time > start_time)
);
CREATE UNIQUE INDEX IF NOT EXISTS experience_slots_time_idx ON experience_slots (experience_id, slot_date, start_time) WHERE status <> 'CANCELLED';

CREATE TABLE IF NOT EXISTS experience_bookings (
    id                 uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    slot_id            uuid        NOT NULL REFERENCES experience_slots (id),
    user_id            uuid        NOT NULL,
    guests_count       int         NOT NULL CHECK (guests_count > 0),
    booking_mode       varchar(7)  NOT NULL CHECK (booking_mode IN ('OPEN', 'PRIVATE')),
    base_amount        bigint      NOT NULL CHECK (base_amount >= 0),
    addons_amount      bigint      NOT NULL DEFAULT 0 CHECK (addons_amount >= 0),
    platform_fee       bigint      NOT NULL CHECK (platform_fee >= 0),
    tax_amount         bigint      NOT NULL CHECK (tax_amount >= 0),
    owner_net_amount   bigint      NOT NULL CHECK (owner_net_amount >= 0),
    total_amount       bigint      NOT NULL CHECK (total_amount >= 0),
    currency           text        NOT NULL,
    payment_method     text        NOT NULL DEFAULT '',
    payment_ref_id     text,
    payment_url        text        NOT NULL DEFAULT '',
    status             varchar(15) NOT NULL DEFAULT 'PENDING_PAYMENT' CHECK (status IN ('PENDING_PAYMENT', 'PAID', 'CANCELLED', 'COMPLETED')),
    idempotency_key    text,
    paid_at            timestamptz,
    cancelled_at       timestamptz,
    refund_credited_at timestamptz,
    voided_at          timestamptz,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, idempotency_key)
);
CREATE INDEX IF NOT EXISTS experience_bookings_slot_idx ON experience_bookings (slot_id);
CREATE INDEX IF NOT EXISTS experience_bookings_user_idx ON experience_bookings (user_id);

-- Titik kumpul bebas (stasiun, taman, kafe): alamat teks ditambah koordinat opsional. Event juga bisa atas nama komunitas.
ALTER TABLE events ADD COLUMN IF NOT EXISTS community_id uuid;
-- Akun penyelenggara nonaktif atau terhapus: acaranya tetap ada untuk pembeli, tiket barunya tidak dijual.
ALTER TABLE events ADD COLUMN IF NOT EXISTS sales_paused boolean NOT NULL DEFAULT false;
ALTER TABLE events ADD COLUMN IF NOT EXISTS latitude  double precision CHECK (latitude BETWEEN -90 AND 90);
ALTER TABLE events ADD COLUMN IF NOT EXISTS longitude double precision CHECK (longitude BETWEEN -180 AND 180);
ALTER TABLE experiences ADD COLUMN IF NOT EXISTS latitude  double precision CHECK (latitude BETWEEN -90 AND 90);
ALTER TABLE experiences ADD COLUMN IF NOT EXISTS longitude double precision CHECK (longitude BETWEEN -180 AND 180);

ALTER TABLE experiences ADD COLUMN IF NOT EXISTS transport      text NOT NULL DEFAULT 'walk';
ALTER TABLE experiences ADD COLUMN IF NOT EXISTS activity_level text NOT NULL DEFAULT 'light';
ALTER TABLE experience_itineraries ADD COLUMN IF NOT EXISTS stay_minutes int NOT NULL DEFAULT 0;

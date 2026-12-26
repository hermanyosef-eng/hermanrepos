-- Pertanyaan di /info/faqs, dikelola di /admin/pages. Seluruh blok ini hanya berjalan sekali, saat tabelnya belum ada,
-- supaya pertanyaan yang dihapus admin tidak muncul lagi. Baris 'faqs' di site_pages dibiarkan sebagai arsip.
DO $$
BEGIN
    IF to_regclass('faq_items') IS NOT NULL THEN
        RETURN;
    END IF;

    CREATE TABLE faq_items (
        id            uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
        locale        varchar(8)  NOT NULL DEFAULT 'id',
        category      varchar(64) NOT NULL DEFAULT 'General',
        question      text        NOT NULL,
        answer        text        NOT NULL, -- Markdown
        image_url     text,
        display_order int         NOT NULL DEFAULT 0,
        is_active     boolean     NOT NULL DEFAULT true,
        updated_by    uuid,                 -- user di auth_db, jadi tanpa foreign key; NULL berarti masih isi bawaan
        created_at    timestamptz NOT NULL DEFAULT now(),
        updated_at    timestamptz NOT NULL DEFAULT now()
    );
    CREATE INDEX faq_items_locale_idx ON faq_items (locale, display_order, created_at);

    -- Setiap "## Judul" di FAQ lama menjadi satu pertanyaan. Kalimat pembuka hanya dibawa kalau ditulis admin.
    -- Judul tanpa isi disimpan nonaktif, supaya admin bisa melengkapinya.
    INSERT INTO faq_items (locale, category, question, answer, display_order, is_active, updated_by, updated_at)
    SELECT p.locale,
        CASE WHEN p.updated_by IS NULL
            THEN COALESCE((ARRAY['Payment', 'Booking', 'Booking', 'Cancellation & Refund', 'Booking', 'Space Owner', 'Space Owner', 'Account & KYC'])[s.n - 1], 'General')
            ELSE 'General' END,
        x.question, x.answer, row_number() OVER (PARTITION BY p.locale ORDER BY s.n) - 1, x.answer <> '', p.updated_by, p.updated_at
    FROM site_pages p
    CROSS JOIN LATERAL regexp_split_to_table(E'\n' || replace(p.content, E'\r', ''), E'\n##[ \t]+') WITH ORDINALITY AS s (part, n)
    CROSS JOIN LATERAL (SELECT
        CASE WHEN s.n = 1 THEN p.title ELSE btrim(split_part(s.part, E'\n', 1), E' \t#') END AS question,
        btrim(CASE WHEN s.n = 1 THEN s.part ELSE substr(s.part, length(split_part(s.part, E'\n', 1)) + 1) END, E' \t\n') AS answer) x
    WHERE p.slug = 'faqs' AND x.question <> '' AND (s.n > 1 OR (p.updated_by IS NOT NULL AND x.answer <> ''));
END
$$;

-- Pembatalan tidak lagi menunggu persetujuan pemilik space. Jawaban yang sudah diedit admin dibiarkan.
UPDATE faq_items f SET answer = v.new, updated_at = now() FROM (VALUES
    ('en', 'Yes. Open My bookings, then choose Request cancellation. The booking is cancelled once the space owner approves. Unpaid bookings expire on their own.',
     'Yes. Open My bookings, then choose Cancel booking. Each space sets its own free cancellation deadline. After that, a penalty is taken from the rent and goes to the space owner. The admin fee and tax are not refunded. You see the exact refund before you confirm. Unpaid bookings expire on their own.'),
    ('id', 'Bisa. Buka Booking saya, lalu pilih Ajukan pembatalan. Booking batal setelah pemilik space menyetujui. Booking yang belum dibayar akan batal sendiri.',
     'Bisa. Buka Booking saya, lalu pilih Batalkan booking. Tiap space punya batas bebas dendanya sendiri. Setelah batas itu, denda dipotong dari harga sewa dan masuk ke pemilik space. Biaya admin dan pajak tidak dikembalikan. Rincian refund tampil sebelum kamu menyetujui. Booking yang belum dibayar akan batal sendiri.'),
    ('ja', 'はい。「予約一覧」で「キャンセルを依頼」を選んでください。オーナーが承認すると成立します。未払いの予約は自動的に取り消されます。',
     'はい。「予約一覧」で「予約をキャンセル」を選んでください。無料でキャンセルできる期限はスペースごとに異なります。期限を過ぎると、利用料金からキャンセル料が引かれ、オーナーに支払われます。事務手数料と税金は返金されません。確定する前に返金額を確認できます。未払いの予約は自動的に取り消されます。'),
    ('zh', '可以。打开“我的预订”，选择“申请取消”。场地主同意后预订即取消。未付款的预订会自动取消。',
     '可以。打开“我的预订”，选择“取消预订”。每个空间自行设定免费取消期限。超过期限后，会从租金中扣除违约金并付给场地主。管理费和税费不予退还。确认前会显示准确的退款金额。未付款的预订会自动取消。'),
    ('fr', 'Oui. Ouvre Mes réservations, puis choisis Demander l’annulation. Elle est effective une fois acceptée par le propriétaire. Les réservations non payées expirent d’elles-mêmes.',
     'Oui. Ouvre Mes réservations, puis choisis Annuler la réservation. Chaque espace fixe sa propre date limite d’annulation gratuite. Ensuite, une pénalité est retenue sur le loyer et versée au propriétaire. Les frais de gestion et la taxe ne sont pas remboursés. Le montant exact du remboursement s’affiche avant de confirmer. Les réservations non payées expirent d’elles-mêmes.'),
    ('de', 'Ja. Öffne Meine Buchungen und wähl Stornierung anfragen. Storniert ist, sobald der Anbieter zustimmt. Unbezahlte Buchungen verfallen von selbst.',
     'Ja. Öffne Meine Buchungen und wähl Buchung stornieren. Jeder Raum legt seine eigene Frist für kostenlose Stornierungen fest. Danach wird eine Gebühr von der Miete abgezogen, die der Anbieter erhält. Servicegebühr und Steuer werden nicht erstattet. Den genauen Betrag siehst du vor dem Bestätigen. Unbezahlte Buchungen verfallen von selbst.'),
    ('ar', 'نعم. افتح حجوزاتي واختر «طلب الإلغاء». يُلغى الحجز بعد موافقة المالك. الحجوزات غير المدفوعة تُلغى تلقائيًا.',
     'نعم. افتح حجوزاتي واختر «إلغاء الحجز». تحدد كل مساحة موعدها النهائي للإلغاء المجاني. بعد ذلك تُخصم غرامة من الإيجار وتذهب إلى مالك المساحة. لا تُسترد الرسوم الإدارية والضريبة. يظهر المبلغ المسترد بالضبط قبل أن تؤكد. الحجوزات غير المدفوعة تُلغى تلقائيًا.')
) AS v (locale, old, new)
WHERE f.locale = v.locale AND f.answer = v.old AND f.updated_by IS NULL;

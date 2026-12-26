-- Kebijakan reschedule dan pembatalan per space, denda untuk Space Owner, dan feed kalender per room.
BEGIN;

ALTER TABLE spaces
    ADD COLUMN reschedule_deadline_days    int           NOT NULL DEFAULT 1 CHECK (reschedule_deadline_days >= 1),
    ADD COLUMN cancel_free_days_before     int           NOT NULL DEFAULT 3 CHECK (cancel_free_days_before >= 0),
    ADD COLUMN late_cancel_penalty_percent numeric(5, 2) NOT NULL DEFAULT 50.00
        CHECK (late_cancel_penalty_percent >= 0 AND late_cancel_penalty_percent <= 100);

ALTER TABLE rooms ADD COLUMN ical_feed_token varchar(64) UNIQUE;

-- Kebijakan disalin ke booking saat dibuat. Booking yang sudah ada dibuat tanpa aturan denda, jadi dendanya 0%.
ALTER TABLE bookings
    ADD COLUMN reschedule_deadline_days    int           NOT NULL DEFAULT 1,
    ADD COLUMN cancel_free_days_before     int           NOT NULL DEFAULT 3,
    ADD COLUMN late_cancel_penalty_percent numeric(5, 2) NOT NULL DEFAULT 0
        CHECK (late_cancel_penalty_percent >= 0 AND late_cancel_penalty_percent <= 100),
    ADD COLUMN reschedule_count            int           NOT NULL DEFAULT 0,
    ADD COLUMN reschedule_requested_start  timestamptz,
    ADD COLUMN reschedule_requested_end    timestamptz,
    ADD COLUMN cancel_penalty_amount       bigint        NOT NULL DEFAULT 0 CHECK (cancel_penalty_amount >= 0),
    ADD COLUMN refund_amount               bigint        NOT NULL DEFAULT 0 CHECK (refund_amount >= 0);

-- Pembatalan sebelum aturan ini mengembalikan seluruh pembayaran.
UPDATE bookings SET refund_amount = total_paid_amount, commission_amount = 0, owner_net_amount = 0
WHERE status = 'CANCELLED' AND paid_at IS NOT NULL;

-- Jawaban FAQ bawaan tentang pembatalan. Yang sudah diedit admin dibiarkan.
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

COMMIT;

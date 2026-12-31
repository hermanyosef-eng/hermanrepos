-- Komplain booking: paragraf Privacy dan satu pertanyaan FAQ. Halaman yang sudah diedit admin dibiarkan.
UPDATE site_pages p SET content = p.content || E'\n\n## ' || v.heading || E'\n\n' || v.body
FROM (VALUES
    ('id', 'Komplain booking', 'Foto dan video yang kamu kirim sebagai bukti komplain disimpan terpisah dari file publik. Hanya kamu, spaceowner booking itu, dan admin yang bisa membukanya.'),
    ('en', 'Booking complaints', 'Photos and videos you send as complaint evidence are stored apart from public files. Only you, the space owner of that booking and admins can open them.'),
    ('ms', 'Aduan tempahan', 'Foto dan video yang anda hantar sebagai bukti aduan disimpan berasingan daripada fail awam. Hanya anda, pemilik ruang tempahan itu dan admin boleh membukanya.'),
    ('ja', '予約の苦情', '苦情の証拠として送った写真と動画は、公開ファイルとは分けて保管します。開けるのはご本人、その予約のオーナー、管理者だけです。'),
    ('zh', '订单投诉', '您作为投诉证据发送的照片和视频与公开文件分开保存，只有您、该订单的场地主和管理员可以打开。'),
    ('zh-TW', '訂單申訴', '您作為申訴證據傳送的照片和影片與公開檔案分開保存，只有您、該訂單的場地主和管理員可以開啟。'),
    ('fr', 'Réclamations de réservation', 'Les photos et vidéos envoyées comme preuves sont conservées à part des fichiers publics. Seuls vous, le propriétaire de l’espace concerné et les administrateurs peuvent les ouvrir.'),
    ('de', 'Beschwerden zu Buchungen', 'Fotos und Videos, die du als Nachweis sendest, werden getrennt von öffentlichen Dateien gespeichert. Nur du, der Anbieter der Buchung und Admins können sie öffnen.'),
    ('ar', 'شكاوى الحجز', 'تُحفظ الصور ومقاطع الفيديو التي ترسلها دليلًا على الشكوى بعيدًا عن الملفات العامة. لا يفتحها إلا أنت ومالك المساحة لذلك الحجز والمشرفون.')
) AS v (locale, heading, body)
WHERE p.slug = 'privacy' AND p.locale = v.locale AND p.updated_by IS NULL AND strpos(p.content, '## ' || v.heading) = 0;

-- Hanya sekali; content_seeds dibuat di talent_pages.sql.
WITH mark AS (
    INSERT INTO content_seeds (name) VALUES ('faq-complaint') ON CONFLICT DO NOTHING RETURNING name
)
INSERT INTO faq_items (locale, category, question, answer, display_order)
SELECT v.locale, 'Cancellation & Refund', v.question, v.answer, COALESCE((SELECT max(display_order) FROM faq_items f WHERE f.locale = v.locale), -1) + 1
FROM mark, (VALUES
        ('id', 'Bagaimana cara komplain dan kapan dana cair ke spaceowner?', 'Ajukan komplain dari **Booking saya**, sejak check-in sampai 3 hari sesudahnya, dengan foto dan video sebagai bukti. Nominal pengembalian ditawar antara kamu dan spaceowner, lalu disetujui admin; kalau 3 hari tidak sepakat, admin yang memutuskan. Tanpa komplain, dana sewa otomatis masuk saldo pendapatan spaceowner 3 hari setelah check-in (atau setelah sesi selesai kalau tidak check-in).'),
        ('en', 'How do I complain, and when is the space owner paid?', 'File a complaint from **My bookings**, from check-in until 3 days after it, with a photo and a video as evidence. You and the space owner agree on the amount returned and an admin approves it; without agreement in 3 days, an admin decides. Without a complaint, the rent moves to the owner''s earnings balance 3 days after check-in (or after the session if you did not check in).'),
        ('ms', 'Bagaimana membuat aduan dan bila pemilik ruang dibayar?', 'Buat aduan daripada tempahan anda, dari daftar masuk hingga 3 hari selepasnya, dengan foto dan video sebagai bukti. Anda dan pemilik ruang bersetuju jumlah pulangan dan admin meluluskannya; jika tiada persetujuan dalam 3 hari, admin memutuskan. Tanpa aduan, sewa masuk ke baki pendapatan pemilik 3 hari selepas daftar masuk.'),
        ('ja', '苦情の出し方と、オーナーへの支払い時期は？', 'チェックインから3日後まで、写真と動画を添えて予約一覧から苦情を出せます。返金額はオーナーと合意し、管理者が承認します。3日で合意できない場合は管理者が決定します。苦情がなければ、利用料はチェックインの3日後にオーナーの売上残高に入ります。'),
        ('zh', '如何投诉？场地主何时收款？', '从签到起 3 天内，在“我的预订”中提交投诉，并附上照片和视频作为证据。退款金额由您与场地主协商，再由管理员批准；3 天内未达成一致则由管理员决定。没有投诉时，租金在签到 3 天后进入场地主的收入余额。'),
        ('zh-TW', '如何申訴？場地主何時收款？', '自簽到起 3 天內，在「我的預訂」提出申訴，並附上照片和影片作為證據。退款金額由您與場地主協商，再由管理員核准；3 天內未達成共識則由管理員決定。沒有申訴時，租金在簽到 3 天後進入場地主的收入餘額。'),
        ('fr', 'Comment réclamer, et quand le propriétaire est-il payé ?', 'Déposez une réclamation depuis vos réservations, de l’arrivée jusqu’à 3 jours après, avec une photo et une vidéo. Vous convenez du montant remboursé avec le propriétaire, puis un administrateur l’approuve ; sans accord sous 3 jours, il décide. Sans réclamation, le loyer rejoint le solde du propriétaire 3 jours après l’arrivée.'),
        ('de', 'Wie beschwere ich mich, und wann wird der Anbieter bezahlt?', 'Reiche die Beschwerde unter deinen Buchungen ein, vom Check-in bis 3 Tage danach, mit Foto und Video als Nachweis. Ihr einigt euch auf den Erstattungsbetrag, ein Admin genehmigt ihn; ohne Einigung in 3 Tagen entscheidet der Admin. Ohne Beschwerde geht die Miete 3 Tage nach dem Check-in ins Guthaben des Anbieters.'),
        ('ar', 'كيف أقدّم شكوى ومتى يُدفع لمالك المساحة؟', 'قدّم الشكوى من حجوزاتك من تسجيل الوصول حتى 3 أيام بعده مع صورة وفيديو دليلًا. تتفق مع المالك على المبلغ المُعاد ثم يوافق المشرف، وإن لم تتفقا خلال 3 أيام يقرر المشرف. دون شكوى يدخل الإيجار رصيد أرباح المالك بعد 3 أيام من تسجيل الوصول.')
) AS v (locale, question, answer);

-- Data perusahaan di kwitansi dan catatan akses: paragraf Privacy. Halaman yang sudah diedit admin dibiarkan.
UPDATE site_pages p SET content = p.content || E'\n\n## ' || v.heading || E'\n\n' || v.body
FROM (VALUES
    ('id', 'Kwitansi dan akses', 'Nama perusahaan, NPWP, dan alamat yang kamu isi hanya dicantumkan di kwitansimu. Catatan akses dari spaceowner hanya terlihat setelah kamu membayar, selama booking masih berjalan.'),
    ('en', 'Receipts and access', 'The company name, tax ID and address you enter appear only on your receipt. The space owner’s access note is visible only after you pay, while the booking is active.'),
    ('ms', 'Resit dan akses', 'Nama syarikat, nombor cukai dan alamat yang anda isi hanya dipaparkan pada resit anda. Nota akses pemilik ruang hanya kelihatan selepas anda membayar, semasa tempahan aktif.'),
    ('ja', '領収書と入室案内', '入力した会社名、登録番号、住所は領収書にのみ記載されます。オーナーの入室案内は支払い後、予約が有効な間だけ表示されます。'),
    ('zh', '收据与门禁', '您填写的公司名称、税号和地址仅显示在您的收据上。场地主的门禁说明仅在您付款后、预订有效期间可见。'),
    ('zh-TW', '收據與門禁', '您填寫的公司名稱、統一編號和地址僅顯示在您的收據上。場地主的門禁說明僅在您付款後、預訂有效期間可見。'),
    ('fr', 'Reçus et accès', 'Le nom, le numéro fiscal et l’adresse de l’entreprise figurent uniquement sur votre reçu. La note d’accès n’est visible qu’après paiement, tant que la réservation est active.'),
    ('de', 'Belege und Zugang', 'Firmenname, Steuernummer und Anschrift stehen nur auf deinem Beleg. Der Zugangshinweis des Anbieters ist erst nach der Zahlung und nur während der aktiven Buchung sichtbar.'),
    ('ar', 'الإيصالات والدخول', 'اسم الشركة ورقمها الضريبي وعنوانها تظهر في إيصالك فقط. تعليمات الدخول لا تظهر إلا بعد الدفع وأثناء سريان الحجز.')
) AS v (locale, heading, body)
WHERE p.slug = 'privacy' AND p.locale = v.locale AND p.updated_by IS NULL AND strpos(p.content, '## ' || v.heading) = 0;

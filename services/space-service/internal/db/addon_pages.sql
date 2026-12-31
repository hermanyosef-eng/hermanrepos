-- Add-on: dua pertanyaan FAQ. Hanya sekali; content_seeds dibuat di talent_pages.sql.
WITH mark AS (
    INSERT INTO content_seeds (name) VALUES ('faq-addons') ON CONFLICT DO NOTHING RETURNING name
)
INSERT INTO faq_items (locale, category, question, answer, display_order)
SELECT v.locale, 'Payment', v.question, v.answer, COALESCE((SELECT max(display_order) FROM faq_items f WHERE f.locale = v.locale), -1) + v.n
FROM mark, (VALUES
        ('id', 1, 'Bisakah saya memesan makanan atau alat tambahan?', 'Bisa, kalau space-nya menyediakan. Pilih di bagian **Tambahan** saat booking; dibayar bersama booking. Voucher hanya memotong harga sewa. Kalau booking dibatalkan terlambat, add-on ikut kena denda. Item bertanda **dibayar di lokasi** hanya daftar menu: pesan dan bayar langsung ke pengelola.'),
        ('id', 2, 'Bagaimana cara spaceowner menjual add-on?', 'Buka **Add-on** di dashboard, buat item, lalu tautkan ke space dengan harga dan stoknya. Uang add-on masuk bersama uang booking dan dihitung untuk tier komisi. Item bayar di lokasi tidak diproses LockinSpace.'),
        ('en', 1, 'Can I order food or extra gear?', 'Yes, if the space offers it. Pick it under **Extras** while booking; it is paid with the booking. Vouchers only discount the rent. A late cancellation penalty also applies to add-ons. Items marked **pay at the venue** are a menu only: order and pay the host directly.'),
        ('en', 2, 'How do space owners sell add-ons?', 'Open **Add-ons** in your dashboard, create items, then link them to a space with price and stock. Add-on money is paid out with the booking and counts toward your commission tier. Pay-at-venue items are not processed by LockinSpace.'),
        ('ms', 1, 'Bolehkah saya memesan makanan atau peralatan tambahan?', 'Boleh, jika ruang menyediakannya. Pilih di bahagian **Tambahan** semasa menempah; dibayar bersama tempahan. Baucar hanya memotong sewa. Denda batal lewat juga dikenakan pada tambahan. Item **bayar di lokasi** hanyalah menu: pesan dan bayar terus kepada pengurus.'),
        ('ms', 2, 'Bagaimana pemilik ruang menjual tambahan?', 'Buka **Tambahan** di papan pemuka, buat item, kemudian pautkan ke ruang dengan harga dan stok. Wang tambahan dibayar bersama wang tempahan dan dikira untuk tahap komisen. Item bayar di lokasi tidak diproses LockinSpace.'),
        ('de', 1, 'Kann ich Essen oder zusätzliches Equipment bestellen?', 'Ja, wenn der Space es anbietet. Wähle es beim Buchen unter **Extras**; bezahlt wird mit der Buchung. Gutscheine mindern nur die Miete. Eine Gebühr für späte Stornierung gilt auch für Extras. Artikel mit **Zahlung vor Ort** sind nur eine Karte: direkt beim Anbieter bestellen und zahlen.'),
        ('de', 2, 'Wie verkaufen Anbieter Extras?', 'Öffne im Dashboard **Extras**, lege Einträge an und verknüpfe sie mit Preis und Bestand mit einem Space. Das Geld wird mit der Buchung ausgezahlt und zählt zur Provisionsstufe. Vor-Ort-Artikel verarbeitet LockinSpace nicht.'),
        ('fr', 1, 'Puis-je commander à manger ou du matériel en plus ?', 'Oui, si l’espace le propose. Choisissez-le sous **Suppléments** à la réservation ; le paiement est joint. Les bons ne réduisent que la location. La pénalité d’annulation tardive s’applique aussi aux suppléments. Les articles **à payer sur place** ne sont qu’un menu.'),
        ('fr', 2, 'Comment un propriétaire vend-il des suppléments ?', 'Ouvrez **Suppléments** dans le tableau de bord, créez des articles puis liez-les à un espace avec prix et stock. L’argent est versé avec la réservation et compte pour le palier de commission. Les articles payés sur place ne sont pas traités par LockinSpace.'),
        ('ja', 1, '食べ物や追加の機材は注文できますか？', 'スペースが提供していれば可能です。予約時に**追加アイテム**から選び、予約と一緒に支払います。クーポンの割引は利用料のみです。直前キャンセルの違約金は追加アイテムにもかかります。**現地払い**の表示があるものはメニューのみで、直接ご注文ください。'),
        ('ja', 2, 'オーナーはどうやって追加アイテムを販売しますか？', 'ダッシュボードの**追加アイテム**で登録し、価格と在庫を指定してスペースに紐づけます。代金は予約代金と一緒に支払われ、手数料ランクにも含まれます。現地払いのものはLockinSpaceでは処理しません。'),
        ('ar', 1, 'هل يمكنني طلب طعام أو معدات إضافية؟', 'نعم إذا وفّرتها المساحة. اخترها من **الإضافات** أثناء الحجز وتُدفع معه. القسيمة تخصم الإيجار فقط. غرامة الإلغاء المتأخر تشمل الإضافات أيضًا. العناصر التي **تُدفع في المكان** قائمة للعرض فقط.'),
        ('ar', 2, 'كيف يبيع مالك المساحة الإضافات؟', 'افتح **الإضافات** في لوحة التحكم وأنشئ العناصر ثم اربطها بمساحة مع السعر والمخزون. يُصرف المبلغ مع مبلغ الحجز ويُحتسب ضمن فئة العمولة. عناصر الدفع في المكان لا تعالجها LockinSpace.'),
        ('zh', 1, '可以另外点餐或租器材吗？', '场地提供的话可以。预订时在**附加项目**中选择，随订单一起支付。优惠券只抵扣场地费。临期取消的违约金同样适用于附加项目。标注**到场付款**的项目仅为菜单，请直接向场地点单付款。'),
        ('zh', 2, '场地主如何出售附加项目？', '在后台打开**附加项目**，创建项目后设定价格和库存并关联到场地。款项随订单款一起结算，并计入佣金等级。到场付款的项目不经 LockinSpace 处理。'),
        ('zh-TW', 1, '可以另外點餐或租器材嗎？', '場地有提供就可以。預訂時在**附加項目**中選擇，隨訂單一起付款。優惠券只折抵場地費。臨期取消的違約金同樣適用於附加項目。標示**到場付款**的項目僅為菜單，請直接向場地點單付款。'),
        ('zh-TW', 2, '場地主如何販售附加項目？', '在後台開啟**附加項目**，建立項目後設定價格和庫存並關聯到場地。款項隨訂單款一起撥付，並計入佣金級距。到場付款的項目不經 LockinSpace 處理。')
) AS v (locale, n, question, answer);

-- Pesan menyusul ditambahkan ke jawaban yang belum diubah admin.
UPDATE faq_items f SET answer = f.answer || E'\n\n' || v.extra, updated_at = now() FROM (VALUES
    ('id', 'Bisakah saya memesan makanan atau alat tambahan?', 'Sesudah membayar, kamu masih bisa memesan lewat **Booking saya** sampai 30 menit sebelum sesi berakhir. Pesanan yang tidak bisa dipenuhi dikembalikan penuh.'),
    ('en', 'Can I order food or extra gear?', 'After paying you can still order from **My bookings** until 30 minutes before your session ends. Orders the host cannot fulfil are refunded in full.'),
    ('ms', 'Bolehkah saya memesan makanan atau peralatan tambahan?', 'Selepas membayar, anda masih boleh memesan melalui tempahan anda hingga 30 minit sebelum sesi tamat. Pesanan yang tidak dapat dipenuhi dipulangkan penuh.'),
    ('de', 'Kann ich Essen oder zusätzliches Equipment bestellen?', 'Auch nach dem Bezahlen kannst du unter deinen Buchungen bis 30 Minuten vor Ende bestellen. Nicht erfüllbare Bestellungen werden voll erstattet.'),
    ('fr', 'Puis-je commander à manger ou du matériel en plus ?', 'Après paiement, vous pouvez encore commander depuis vos réservations jusqu’à 30 minutes avant la fin. Une commande impossible est remboursée intégralement.'),
    ('ja', '食べ物や追加の機材は注文できますか？', '支払い後も、予約一覧から終了30分前まで注文できます。提供できない注文は全額返金されます。'),
    ('ar', 'هل يمكنني طلب طعام أو معدات إضافية؟', 'بعد الدفع يمكنك الطلب من حجوزاتك حتى 30 دقيقة قبل نهاية الجلسة. الطلبات التي يتعذر تنفيذها تُرد كاملة.'),
    ('zh', '可以另外点餐或租器材吗？', '付款后仍可在“我的预订”中加点，场次结束前 30 分钟截止。无法提供的订单全额退款。'),
    ('zh-TW', '可以另外點餐或租器材嗎？', '付款後仍可在「我的預訂」中加點，場次結束前 30 分鐘截止。無法提供的訂單全額退款。')
) AS v (locale, question, extra)
WHERE f.locale = v.locale AND f.question = v.question AND f.updated_by IS NULL AND strpos(f.answer, v.extra) = 0;

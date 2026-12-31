-- Harga dinamis ditambahkan ke jawaban yang belum diubah admin.
UPDATE faq_items f SET answer = f.answer || E'\n\n' || v.extra, updated_at = now() FROM (VALUES
    ('id', 'Apakah ada biaya tambahan?', 'Harga per jam bisa berbeda menurut hari dan jam, dan sebagian ruangan memberi diskon last-minute untuk sesi besok (tidak digabung dengan voucher). Pindah jadwal ke jam yang lebih mahal membayar selisihnya; ke jam yang lebih murah tidak ada pengembalian.'),
    ('en', 'Are there extra fees?', 'Hourly prices may differ by day and time, and some rooms offer a last-minute discount for tomorrow’s sessions (not combined with vouchers). Rescheduling to a pricier time means paying the difference; a cheaper time is not refunded.'),
    ('ms', 'Adakah terdapat yuran tambahan?', 'Harga sejam boleh berbeza mengikut hari dan masa, dan sesetengah bilik memberi diskaun saat akhir untuk sesi esok (tidak digabung dengan baucar). Menukar ke masa lebih mahal perlu membayar beza; masa lebih murah tidak dipulangkan.'),
    ('de', 'Gibt es zusätzliche Gebühren?', 'Stundenpreise können je nach Tag und Uhrzeit abweichen; manche Räume bieten einen Last-Minute-Rabatt für morgen (nicht mit Gutscheinen kombinierbar). Beim Verschieben auf teurere Zeiten zahlst du die Differenz, günstigere werden nicht erstattet.'),
    ('fr', 'Y a-t-il des frais en plus ?', 'Le prix horaire peut varier selon le jour et l’heure, et certaines salles offrent une remise de dernière minute pour le lendemain (non cumulable avec un bon). Déplacer vers un créneau plus cher se paie ; un créneau moins cher n’est pas remboursé.'),
    ('ja', '追加の手数料はありますか？', '時間料金は曜日や時間帯で異なる場合があり、翌日の利用に直前割引がある部屋もあります（クーポン併用不可）。高い時間帯への変更は差額を支払い、安い時間帯でも返金はありません。'),
    ('ar', 'هل توجد رسوم إضافية؟', 'قد يختلف سعر الساعة حسب اليوم والوقت، وتمنح بعض الغرف خصم اللحظة الأخيرة لجلسات الغد (لا يجتمع مع القسائم). تغيير الموعد إلى وقت أغلى يتطلب دفع الفرق، ولا يُرد شيء للوقت الأرخص.'),
    ('zh', '有额外费用吗？', '每小时价格可能因日期和时段而不同，部分房间对明天的场次提供临期折扣（不与优惠券叠加）。改到更贵的时段需补差价，更便宜不退款。'),
    ('zh-TW', '有額外費用嗎？', '每小時價格可能因日期和時段而不同，部分房間對明天的場次提供臨期折扣（不與優惠券疊加）。改到更貴的時段需補差額，較便宜不退款。')
) AS v (locale, question, extra)
WHERE f.locale = v.locale AND f.question = v.question AND f.updated_by IS NULL AND strpos(f.answer, v.extra) = 0;

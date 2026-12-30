-- Halaman privacy menjadi Privacy & Legal, dan FAQ pembayaran ditambahkan. Dijalankan setiap start, tetapi halaman yang sudah diedit
-- admin tidak pernah ditimpa, dan FAQ hanya disisipkan sekali supaya pertanyaan yang dihapus admin tidak muncul lagi.

UPDATE site_pages SET title = 'Privacy & Legal', content = replace(content, 'Data yang kami simpan dan alasan kami menyimpannya.', 'Data yang kami simpan, serta aturan pembayaran, saldo, dan pembatalan.') || '

## Verifikasi identitas

Untuk menarik saldo atau menerima pencairan, kami meminta dokumen identitas, foto, dan rekening bank. Berkasnya disimpan terpisah dari file publik dan hanya dipakai untuk verifikasi.

## Pembayaran

Biaya admin, pajak, dan biaya tambahan tampil sebelum kamu membayar. Pembayaran kartu kredit dikenai biaya 2% yang tidak dikembalikan. Kami tidak menyimpan nomor kartu.

## Saldo LockinSpace

Saldo dipakai untuk membayar booking dan bisa ditarik ke rekening atas namamu. Batas saldo Rp2.000.000 (A$200 atau ¥20.000) sebelum identitas terverifikasi dan Rp20.000.000 (A$2.000 atau ¥200.000) sesudahnya. Refund tetap masuk walau melewati batas. Penarikan butuh identitas terverifikasi dan PIN, minimal Rp50.000 (A$10 atau ¥1.000). Saldo tidak berbunga.

## Pembatalan dan refund

Tiap space menentukan batas pembatalan tanpa denda. Setelah batas itu, denda dipotong dari harga sewa. Biaya admin dan biaya kartu tidak dikembalikan; pajak dikembalikan. Refund masuk ke saldo, kecuali pembayaran kartu kredit yang dikembalikan ke kartu.

## Hak kamu dan kontak

Kamu bisa meminta salinan, koreksi, atau penghapusan datamu sesuai hukum pelindungan data yang berlaku, termasuk UU No. 27 Tahun 2022 di Indonesia. Catatan transaksi bisa tetap disimpan bila diwajibkan hukum. Pertanyaan bisa dikirim lewat halaman Bantuan.', updated_at = now()
WHERE slug = 'privacy' AND locale = 'id' AND updated_by IS NULL AND title <> 'Privacy & Legal';

UPDATE site_pages SET title = 'Privacy & Legal', content = replace(content, 'The data we keep and why we keep it.', 'The data we keep, and the rules for payments, balance and cancellations.') || '

## Identity verification

To withdraw your balance or receive payouts, we ask for an identity document, photos and a bank account. These files are stored apart from public files and used only for verification.

## Payments

Admin fees, taxes and surcharges are shown before you pay. Credit card payments carry a 2% fee that is not refunded. We do not store card numbers.

## LockinSpace balance

Your balance pays for bookings and can be withdrawn to a bank account in your name. The balance limit is Rp2,000,000 (A$200 or ¥20,000) before identity verification and Rp20,000,000 (A$2,000 or ¥200,000) after. Refunds are credited even above the limit. Withdrawals need a verified identity and your PIN, with a minimum of Rp50,000 (A$10 or ¥1,000). The balance earns no interest.

## Cancellations and refunds

Each space sets its own free cancellation deadline. After it, a penalty is taken from the rent. Admin and card fees are not refunded; tax is refunded. Refunds go to your balance, except credit card payments, which go back to the card.

## Your rights and contact

You can ask for a copy, correction or deletion of your data under the data protection law that applies to you, including Law No. 27 of 2022 in Indonesia. Transaction records may be kept where the law requires it. Send questions through the Help page.', updated_at = now()
WHERE slug = 'privacy' AND locale = 'en' AND updated_by IS NULL AND title <> 'Privacy & Legal';

UPDATE site_pages SET title = 'プライバシーと法的事項', content = replace(content, '保存するデータと、その理由について。', '保存するデータと、支払い・残高・キャンセルのルールです。') || '

## 本人確認

残高の出金や売上の受け取りには、本人確認書類、写真、銀行口座が必要です。これらのファイルは公開ファイルと分けて保管し、確認にのみ使います。

## お支払い

事務手数料、税金、追加手数料は支払い前に表示されます。クレジットカード払いには返金されない2%の手数料がかかります。カード番号は保存しません。

## LockinSpace残高

残高は予約の支払いに使え、ご本人名義の銀行口座に出金できます。残高の上限は本人確認前が¥20,000（Rp2,000,000、A$200）、確認後が¥200,000（Rp20,000,000、A$2,000）です。返金は上限を超えても反映されます。出金には本人確認とPINが必要で、最低額は¥1,000（Rp50,000、A$10）です。残高に利息は付きません。

## キャンセルと返金

無料キャンセルの期限はスペースごとに異なります。期限後は利用料金からキャンセル料が引かれます。事務手数料とカード手数料は返金されず、税金は返金されます。返金は残高に入ります。クレジットカード払いはカードに返金します。

## お客様の権利とお問い合わせ

適用されるデータ保護法（インドネシアでは2022年法律第27号を含む）に基づき、データの写し、訂正、削除を請求できます。法律で必要な取引記録は保存される場合があります。ご質問はヘルプページから送ってください。', updated_at = now()
WHERE slug = 'privacy' AND locale = 'ja' AND updated_by IS NULL AND title <> 'プライバシーと法的事項';

UPDATE site_pages SET title = '隐私与法律条款', content = replace(content, '我们保存哪些数据以及原因。', '我们保存的数据，以及付款、余额和取消的规则。') || '

## 身份验证

提现余额或接收结算款时，我们需要身份证件、照片和银行账户。这些文件与公开文件分开保存，仅用于验证。

## 付款

管理费、税费和附加费会在付款前显示。信用卡付款收取 2% 手续费，且不予退还。我们不保存卡号。

## LockinSpace 余额

余额可用于支付预订，也可提现到本人名下的银行账户。身份验证前余额上限为 Rp2,000,000（A$200 或 ¥20,000），验证后为 Rp20,000,000（A$2,000 或 ¥200,000）。退款即使超过上限也会入账。提现需要完成身份验证并输入 PIN，最低 Rp50,000（A$10 或 ¥1,000）。余额不计利息。

## 取消与退款

每个空间自行设定免费取消期限。超过期限后，从租金中扣除违约金。管理费和刷卡手续费不退，税费退还。退款进入余额；信用卡付款退回原卡。

## 你的权利与联系方式

根据适用的数据保护法律（包括印度尼西亚 2022 年第 27 号法律），你可以要求获取、更正或删除你的数据。法律要求的交易记录可能继续保留。如有问题请通过帮助页面提交。', updated_at = now()
WHERE slug = 'privacy' AND locale = 'zh' AND updated_by IS NULL AND title <> '隐私与法律条款';

UPDATE site_pages SET title = 'Confidentialité et mentions légales', content = content || '

## Vérification d’identité

Pour retirer ton solde ou recevoir des versements, nous demandons une pièce d’identité, des photos et un compte bancaire. Ces fichiers sont conservés à part des fichiers publics et servent uniquement à la vérification.

## Paiements

Les frais, taxes et suppléments s’affichent avant le paiement. La carte de crédit entraîne des frais de 2 % non remboursés. Nous ne conservons pas les numéros de carte.

## Solde LockinSpace

Le solde paie les réservations et peut être retiré vers un compte à ton nom. Plafond : Rp2 000 000 (A$200 ou ¥20 000) avant vérification d’identité, Rp20 000 000 (A$2 000 ou ¥200 000) après. Les remboursements sont crédités même au-delà. Un retrait exige une identité vérifiée et ton PIN, à partir de Rp50 000 (A$10 ou ¥1 000). Le solde ne produit pas d’intérêts.

## Annulations et remboursements

Chaque espace fixe sa date limite d’annulation gratuite. Ensuite, une pénalité est retenue sur le loyer. Les frais de gestion et de carte ne sont pas remboursés ; la taxe l’est. Le remboursement va sur ton solde, sauf pour un paiement par carte, reversé sur la carte.

## Tes droits et contact

Tu peux demander une copie, une correction ou la suppression de tes données selon la loi applicable, dont la loi indonésienne n° 27 de 2022. Les traces de transaction peuvent être conservées si la loi l’exige. Écris-nous depuis la page Aide.', updated_at = now()
WHERE slug = 'privacy' AND locale = 'fr' AND updated_by IS NULL AND title <> 'Confidentialité et mentions légales';

UPDATE site_pages SET title = 'Datenschutz und Rechtliches', content = content || '

## Identitätsprüfung

Für Auszahlungen verlangen wir einen Ausweis, Fotos und ein Bankkonto. Diese Dateien liegen getrennt von öffentlichen Dateien und werden nur zur Prüfung genutzt.

## Zahlungen

Gebühren, Steuern und Zuschläge werden vor dem Bezahlen angezeigt. Bei Kreditkarte fallen 2 % Gebühr an, die nicht erstattet werden. Kartennummern speichern wir nicht.

## LockinSpace-Guthaben

Mit dem Guthaben bezahlst du Buchungen oder zahlst es auf ein Konto auf deinen Namen aus. Höchstbetrag: Rp2.000.000 (A$200 oder ¥20.000) ohne Identitätsprüfung, danach Rp20.000.000 (A$2.000 oder ¥200.000). Erstattungen werden auch darüber hinaus gutgeschrieben. Auszahlungen brauchen eine geprüfte Identität und deine PIN, ab Rp50.000 (A$10 oder ¥1.000). Das Guthaben wird nicht verzinst.

## Stornierungen und Erstattungen

Jeder Raum legt seine Frist für kostenlose Stornierungen fest. Danach wird eine Gebühr von der Miete abgezogen. Service- und Kartengebühr werden nicht erstattet, die Steuer schon. Erstattungen gehen auf dein Guthaben, Kartenzahlungen zurück auf die Karte.

## Deine Rechte und Kontakt

Du kannst nach dem für dich geltenden Datenschutzrecht, auch dem indonesischen Gesetz Nr. 27 von 2022, Kopie, Berichtigung oder Löschung deiner Daten verlangen. Gesetzlich vorgeschriebene Transaktionsnachweise können gespeichert bleiben. Fragen stellst du über die Hilfeseite.', updated_at = now()
WHERE slug = 'privacy' AND locale = 'de' AND updated_by IS NULL AND title <> 'Datenschutz und Rechtliches';

UPDATE site_pages SET title = 'الخصوصية والشروط القانونية', content = content || '

## التحقق من الهوية

لسحب الرصيد أو استلام المستحقات نطلب وثيقة هوية وصوراً وحساباً بنكياً. تُحفظ هذه الملفات منفصلة عن الملفات العامة وتُستخدم للتحقق فقط.

## المدفوعات

تظهر الرسوم الإدارية والضرائب والرسوم الإضافية قبل الدفع. الدفع ببطاقة الائتمان عليه رسوم 2% غير مستردة. لا نحفظ أرقام البطاقات.

## رصيد LockinSpace

يُستخدم الرصيد لدفع الحجوزات ويمكن سحبه إلى حساب بنكي باسمك. حد الرصيد قبل التحقق من الهوية Rp2,000,000 (A$200 أو ¥20,000) وبعده Rp20,000,000 (A$2,000 أو ¥200,000). تُضاف المبالغ المستردة حتى فوق الحد. يتطلب السحب هوية موثقة ورمز PIN، بحد أدنى Rp50,000 (A$10 أو ¥1,000). لا يدر الرصيد أي فائدة.

## الإلغاء والاسترداد

تحدد كل مساحة موعد الإلغاء المجاني. بعده تُخصم غرامة من الإيجار. لا تُسترد الرسوم الإدارية ورسوم البطاقة، وتُسترد الضريبة. يعود المبلغ إلى رصيدك، ومدفوعات البطاقة تعود إلى البطاقة.

## حقوقك والتواصل

يمكنك طلب نسخة من بياناتك أو تصحيحها أو حذفها وفق قانون حماية البيانات المطبق، بما فيه القانون الإندونيسي رقم 27 لعام 2022. قد تُحفظ سجلات المعاملات إذا ألزم القانون. أرسل أسئلتك عبر صفحة المساعدة.', updated_at = now()
WHERE slug = 'privacy' AND locale = 'ar' AND updated_by IS NULL AND title <> 'الخصوصية والشروط القانونية';

CREATE TABLE IF NOT EXISTS content_seeds (name text PRIMARY KEY);
DO $$
BEGIN
    INSERT INTO content_seeds (name) VALUES ('faq-payment') ON CONFLICT DO NOTHING;
    IF NOT FOUND THEN
        RETURN;
    END IF;
    INSERT INTO faq_items (locale, category, question, answer, display_order) VALUES
('id', 'Payment', 'Bagaimana cara membayar booking?', 'Pilih cara bayar yang tampil sebelum kamu menyelesaikan booking, misalnya QRIS, Virtual Account, kartu kredit, atau saldo LockinSpace. Bayar pakai saldo butuh PIN.', 8),
('id', 'Payment', 'Apakah ada biaya tambahan?', 'Biaya admin dan pajak tampil di rincian harga. Kartu kredit dikenai biaya tambahan 2% yang tidak dikembalikan.', 9),
('id', 'Payment', 'Berapa lama batas waktu bayar?', 'Booking biasanya harus dibayar dalam 15 menit; batas pastinya tampil di halaman pembayaran. Pembayaran yang lewat batas tidak mengaktifkan booking. Tagihan isi saldo lewat Virtual Account berlaku 24 jam.', 10),
('id', 'Payment', 'Bagaimana cara mengisi saldo?', 'Buka Saldo saya, pilih isi saldo, lalu bayar lewat Virtual Account. Saldo maksimal Rp2.000.000 sebelum verifikasi identitas dan Rp20.000.000 sesudahnya.', 11),
('id', 'Payment', 'Bagaimana cara menarik saldo?', 'Verifikasi identitas, tambahkan rekening bank, lalu ajukan penarikan di Saldo saya dengan PIN. Minimal Rp50.000, tanpa biaya admin. Admin mentransfernya secara manual dan statusnya tampil di halaman yang sama.', 12),
('id', 'Cancellation & Refund', 'Ke mana uang refund dikembalikan?', 'Ke saldo LockinSpace. Booking yang dibayar dengan kartu kredit dikembalikan ke kartu, tanpa perlu verifikasi identitas. Biaya admin dan biaya kartu tidak dikembalikan.', 13),
('en', 'Payment', 'How do I pay for a booking?', 'Pick one of the payment methods shown before you finish booking, such as QRIS, virtual account, credit card or your LockinSpace balance. Paying by balance needs your PIN.', 8),
('en', 'Payment', 'Are there extra fees?', 'Admin fee and tax are listed in the price breakdown. Credit cards carry an extra 2% fee that is not refunded.', 9),
('en', 'Payment', 'How long do I have to pay?', 'A booking usually has to be paid within 15 minutes; the exact deadline is shown on the payment page. A late payment does not activate the booking. Virtual account bills for adding funds last 24 hours.', 10),
('en', 'Payment', 'How do I add funds?', 'Open My balance, choose to add funds and pay by virtual account. The maximum balance is Rp2,000,000 before identity verification and Rp20,000,000 after.', 11),
('en', 'Payment', 'How do I withdraw my balance?', 'Verify your identity, add a bank account, then request a withdrawal on My balance with your PIN. The minimum is Rp50,000 (A$10 or ¥1,000), with no admin fee. An admin transfers it manually and the status shows on the same page.', 12),
('en', 'Cancellation & Refund', 'Where does my refund go?', 'To your LockinSpace balance. Bookings paid by credit card are refunded to the card, with no identity verification needed. Admin and card fees are not refunded.', 13),
('ja', 'Payment', '予約の支払い方法は？', '予約を完了する前に表示される方法（QRIS、バーチャルアカウント、クレジットカード、LockinSpace残高など）から選びます。残高払いにはPINが必要です。', 8),
('ja', 'Payment', '追加の手数料はありますか？', '事務手数料と税金は料金の内訳に表示されます。クレジットカードには返金されない2%の手数料がかかります。', 9),
('ja', 'Payment', '支払い期限はどのくらいですか？', '予約は通常15分以内に支払う必要があります。正確な期限は支払いページに表示されます。期限後の支払いでは予約は有効になりません。残高チャージのバーチャルアカウント請求は24時間有効です。', 10),
('ja', 'Payment', '残高をチャージするには？', '「残高」を開いてチャージを選び、バーチャルアカウントで支払います。上限は本人確認前が¥20,000、確認後が¥200,000です。', 11),
('ja', 'Payment', '残高を出金するには？', '本人確認をして銀行口座を追加し、「残高」でPINを入力して出金を申請します。最低額は¥1,000（Rp50,000、A$10）で手数料はかかりません。管理者が手動で送金し、状況は同じページに表示されます。', 12),
('ja', 'Cancellation & Refund', '返金はどこに戻りますか？', 'LockinSpace残高に戻ります。クレジットカードで支払った予約はカードに返金され、本人確認は不要です。事務手数料とカード手数料は返金されません。', 13),
('zh', 'Payment', '如何支付预订？', '在完成预订前选择显示的付款方式，例如 QRIS、虚拟账户、信用卡或 LockinSpace 余额。用余额付款需要 PIN。', 8),
('zh', 'Payment', '有额外费用吗？', '管理费和税费列在价格明细中。信用卡另收 2% 手续费，且不予退还。', 9),
('zh', 'Payment', '付款期限是多久？', '预订通常需在 15 分钟内付款，具体期限以付款页面为准。逾期付款不会使预订生效。充值用的虚拟账户账单有效期为 24 小时。', 10),
('zh', 'Payment', '如何充值？', '打开“余额”，选择充值并通过虚拟账户付款。身份验证前余额上限为 Rp2,000,000，验证后为 Rp20,000,000。', 11),
('zh', 'Payment', '如何提现？', '完成身份验证并添加银行账户，然后在“余额”中输入 PIN 申请提现。最低 Rp50,000（A$10 或 ¥1,000），免手续费。管理员人工转账，状态显示在同一页面。', 12),
('zh', 'Cancellation & Refund', '退款退到哪里？', '退到你的 LockinSpace 余额。信用卡支付的预订退回原卡，无需身份验证。管理费和刷卡手续费不退。', 13),
('fr', 'Payment', 'Comment payer une réservation ?', 'Choisis un moyen de paiement proposé avant de terminer la réservation, par exemple QRIS, compte virtuel, carte de crédit ou solde LockinSpace. Le paiement par solde demande ton PIN.', 8),
('fr', 'Payment', 'Y a-t-il des frais en plus ?', 'Les frais de gestion et la taxe figurent dans le détail du prix. La carte de crédit ajoute 2 % non remboursés.', 9),
('fr', 'Payment', 'Quel est le délai de paiement ?', 'Une réservation se paie en général sous 15 minutes ; le délai exact s’affiche sur la page de paiement. Un paiement tardif n’active pas la réservation. Les factures de compte virtuel pour alimenter le solde durent 24 heures.', 10),
('fr', 'Payment', 'Comment alimenter mon solde ?', 'Ouvre Mon solde, choisis d’alimenter puis paie par compte virtuel. Plafond : Rp2 000 000 avant vérification d’identité, Rp20 000 000 après.', 11),
('fr', 'Payment', 'Comment retirer mon solde ?', 'Vérifie ton identité, ajoute un compte bancaire, puis demande le retrait dans Mon solde avec ton PIN. Minimum Rp50 000 (A$10 ou ¥1 000), sans frais. Un administrateur fait le virement et le statut s’affiche sur la même page.', 12),
('fr', 'Cancellation & Refund', 'Où va mon remboursement ?', 'Sur ton solde LockinSpace. Une réservation payée par carte est remboursée sur la carte, sans vérification d’identité. Les frais de gestion et de carte ne sont pas remboursés.', 13),
('de', 'Payment', 'Wie bezahle ich eine Buchung?', 'Wähl vor dem Abschluss eine angezeigte Zahlungsart, etwa QRIS, virtuelles Konto, Kreditkarte oder LockinSpace-Guthaben. Für Guthaben brauchst du deine PIN.', 8),
('de', 'Payment', 'Gibt es zusätzliche Gebühren?', 'Servicegebühr und Steuer stehen in der Preisübersicht. Bei Kreditkarte kommen 2 % hinzu, die nicht erstattet werden.', 9),
('de', 'Payment', 'Wie lange habe ich zum Bezahlen?', 'Eine Buchung ist meist innerhalb von 15 Minuten zu bezahlen; die genaue Frist steht auf der Zahlungsseite. Verspätete Zahlungen aktivieren die Buchung nicht. Rechnungen zum Aufladen per virtuellem Konto gelten 24 Stunden.', 10),
('de', 'Payment', 'Wie lade ich Guthaben auf?', 'Öffne Mein Guthaben, wähl Aufladen und bezahl per virtuellem Konto. Höchstbetrag: Rp2.000.000 ohne Identitätsprüfung, danach Rp20.000.000.', 11),
('de', 'Payment', 'Wie zahle ich Guthaben aus?', 'Bestätige deine Identität, füg ein Bankkonto hinzu und beantrage unter Mein Guthaben mit PIN die Auszahlung. Mindestens Rp50.000 (A$10 oder ¥1.000), ohne Gebühr. Ein Admin überweist manuell; den Status siehst du auf derselben Seite.', 12),
('de', 'Cancellation & Refund', 'Wohin geht meine Erstattung?', 'Auf dein LockinSpace-Guthaben. Mit Kreditkarte bezahlte Buchungen werden auf die Karte erstattet, ohne Identitätsprüfung. Service- und Kartengebühr werden nicht erstattet.', 13),
('ar', 'Payment', 'كيف أدفع ثمن الحجز؟', 'اختر إحدى طرق الدفع المعروضة قبل إتمام الحجز، مثل QRIS أو الحساب الافتراضي أو بطاقة الائتمان أو رصيد LockinSpace. الدفع من الرصيد يتطلب رمز PIN.', 8),
('ar', 'Payment', 'هل توجد رسوم إضافية؟', 'تظهر الرسوم الإدارية والضريبة في تفاصيل السعر. تضاف على بطاقة الائتمان رسوم 2% غير مستردة.', 9),
('ar', 'Payment', 'ما مهلة الدفع؟', 'يجب عادةً دفع الحجز خلال 15 دقيقة، وتظهر المهلة الدقيقة في صفحة الدفع. الدفع المتأخر لا يفعّل الحجز. فواتير شحن الرصيد عبر الحساب الافتراضي صالحة 24 ساعة.', 10),
('ar', 'Payment', 'كيف أشحن رصيدي؟', 'افتح «رصيدي» واختر الشحن وادفع عبر حساب افتراضي. الحد الأقصى Rp2,000,000 قبل التحقق من الهوية وRp20,000,000 بعده.', 11),
('ar', 'Payment', 'كيف أسحب رصيدي؟', 'تحقق من هويتك وأضف حساباً بنكياً ثم اطلب السحب من «رصيدي» برمز PIN. الحد الأدنى Rp50,000 (A$10 أو ¥1,000) بدون رسوم. يحوّل المسؤول المبلغ يدوياً وتظهر الحالة في الصفحة نفسها.', 12),
('ar', 'Cancellation & Refund', 'إلى أين يعود المبلغ المسترد؟', 'إلى رصيدك في LockinSpace. الحجوزات المدفوعة ببطاقة الائتمان تُرد إلى البطاقة دون تحقق من الهوية. لا تُسترد الرسوم الإدارية ورسوم البطاقة.', 13);
END
$$;

-- Pajak ikut dikembalikan saat batal (lihat booking-service models.Settle); jawaban bawaan lama menyebut sebaliknya.
UPDATE faq_items f SET answer = replace(f.answer, v.old, v.new), updated_at = now() FROM (VALUES
    ('id', 'Biaya admin dan pajak tidak dikembalikan.', 'Biaya admin tidak dikembalikan; pajak dikembalikan.'),
    ('en', 'The admin fee and tax are not refunded.', 'The admin fee is not refunded; tax is.'),
    ('ja', '事務手数料と税金は返金されません。', '事務手数料は返金されず、税金は返金されます。'),
    ('zh', '管理费和税费不予退还。', '管理费不予退还，税费会退还。'),
    ('fr', 'Les frais de gestion et la taxe ne sont pas remboursés.', 'Les frais de gestion ne sont pas remboursés ; la taxe l’est.'),
    ('de', 'Servicegebühr und Steuer werden nicht erstattet.', 'Die Servicegebühr wird nicht erstattet, die Steuer schon.'),
    ('ar', 'لا تُسترد الرسوم الإدارية والضريبة.', 'لا تُسترد الرسوم الإدارية، وتُسترد الضريبة.')
) AS v (locale, old, new)
WHERE f.locale = v.locale AND f.updated_by IS NULL AND strpos(f.answer, v.old) > 0;

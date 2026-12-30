-- Halaman /info yang diedit di /admin/pages. updated_by adalah ID user di auth_db; NULL berarti masih isi bawaan.
CREATE TABLE IF NOT EXISTS site_pages (
    id         uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    slug       varchar(64)  NOT NULL CHECK (slug IN ('faqs', 'about-us', 'privacy', 'contact')),
    locale     varchar(8)   NOT NULL DEFAULT 'id',
    title      varchar(200) NOT NULL,
    content    text         NOT NULL, -- Markdown
    updated_by uuid,
    updated_at timestamptz  NOT NULL DEFAULT now(),
    UNIQUE (slug, locale)
);

-- Help pernah menjadi halaman sendiri. Isinya dipindah ke bawah FAQ; hasil edit admin ikut terbawa utuh dengan judulnya.
UPDATE site_pages h SET slug = 'faqs' WHERE slug = 'help'
    AND NOT EXISTS (SELECT 1 FROM site_pages f WHERE f.slug = 'faqs' AND f.locale = h.locale);
UPDATE site_pages f SET
    content = f.content || E'\n\n' || CASE WHEN h.updated_by IS NULL THEN substr(h.content, greatest(strpos(h.content, '## '), 1))
                                         ELSE '## ' || h.title || E'\n\n' || h.content END,
    title = CASE WHEN f.updated_by IS NOT NULL THEN f.title ELSE CASE f.locale
        WHEN 'ja' THEN 'よくある質問とヘルプ'
        WHEN 'zh' THEN '常见问题与帮助'
        WHEN 'fr' THEN 'FAQ et aide'
        WHEN 'de' THEN 'FAQ & Hilfe'
        WHEN 'ar' THEN 'الأسئلة الشائعة والمساعدة'
        ELSE 'FAQ & Help' END END,
    updated_at = greatest(f.updated_at, h.updated_at),
    updated_by = COALESCE(f.updated_by, h.updated_by)
FROM site_pages h WHERE f.slug = 'faqs' AND h.slug = 'help' AND h.locale = f.locale;
DELETE FROM site_pages WHERE slug = 'help';
ALTER TABLE site_pages DROP CONSTRAINT IF EXISTS site_pages_slug_check;
ALTER TABLE site_pages ADD CONSTRAINT site_pages_slug_check CHECK (slug IN ('faqs', 'about-us', 'privacy', 'contact'));

-- Isi bawaan. Halaman yang sudah ada, termasuk yang sudah diedit admin, tidak pernah ditimpa.
INSERT INTO site_pages (slug, locale, title, content) VALUES
('faqs', 'en', 'FAQ & Help', 'Answers to the things people ask most.

## How long is a slot held before payment?

The slot is held for a limited time after you book. If the payment deadline passes, it opens up again for others.

## Why are some times crossed out?

That time has passed, is already booked, or your duration runs past closing time. Try a shorter duration or another date.

## How long can a booking be?

The minimum differs per space and is shown in the duration options. The maximum is 72 hours per booking.

## Can I cancel a booking?

Yes. Open My bookings, then choose Request cancellation. The booking is cancelled once the space owner approves. Unpaid bookings expire on their own.

## Booking a space

Find a space in Explore, open it, then choose a date, duration and an available start time. Once the payment goes through, the booking appears in My bookings.

## Renting out a space

Create a host account, then add the details, opening hours, one video and at least five photos. The space goes live once an admin approves it.

## Changing opening hours

Open the Owner dashboard, go to the My spaces tab, then choose Change opening hours on the space you want to edit.

## Can’t sign in

Check that your username or email and your password are typed correctly. Either the username or the email works.'),
('faqs', 'id', 'FAQ & Help', 'Jawaban untuk hal yang sering membingungkan.

## Berapa lama slot ditahan sebelum dibayar?

Slot ditahan sementara setelah kamu booking. Kalau batas waktu bayarnya lewat, slot otomatis terbuka lagi untuk orang lain.

## Kenapa ada jam yang dicoret?

Jam itu sudah lewat, sudah dibooking, atau durasi pilihanmu melebihi jam tutup. Coba durasi yang lebih pendek atau tanggal lain.

## Berapa lama durasi booking?

Durasi minimal berbeda di setiap ruang dan tertera di pilihan durasi. Maksimal 72 jam per booking.

## Apakah booking bisa dibatalkan?

Bisa. Buka Booking saya, lalu pilih Ajukan pembatalan. Booking batal setelah pemilik space menyetujui. Booking yang belum dibayar akan batal sendiri.

## Booking ruang

Cari ruang di halaman Explore, buka detailnya, lalu pilih tanggal, durasi, dan jam mulai yang masih tersedia. Setelah pembayaran berhasil, booking muncul di halaman Booking saya.

## Menyewakan ruang

Buat akun sebagai penyedia tempat, lalu isi data ruang, jam buka, satu video, dan minimal lima foto. Ruang tayang setelah disetujui admin.

## Mengubah jam buka

Buka Dashboard owner, masuk ke tab Spaces saya, lalu pilih Ubah jam buka di ruang yang ingin diatur.

## Tidak bisa masuk

Pastikan username atau email dan password ditulis dengan benar. Kamu bisa memakai salah satu dari username atau email.'),
('faqs', 'ja', 'よくある質問とヘルプ', 'よく寄せられる質問にお答えします。

## 支払い前の枠はどのくらい確保されますか？

予約後、一定時間だけ確保されます。支払い期限を過ぎると、自動的に他の方が予約できるようになります。

## 取り消し線の付いた時刻は何ですか？

過ぎた時刻、予約済み、または選んだ利用時間が閉店時刻を超える枠です。短い利用時間か別の日付をお試しください。

## どのくらいの時間予約できますか？

最短時間はスペースごとに異なり、利用時間の選択肢に表示されます。1回の予約は最長72時間です。

## 予約をキャンセルできますか？

はい。「予約一覧」で「キャンセルを依頼」を選んでください。オーナーが承認すると成立します。未払いの予約は自動的に取り消されます。

## スペースを予約する

「スペースを探す」から詳細を開き、日付、利用時間、空いている開始時刻を選んでください。支払いが完了すると「予約一覧」に表示されます。

## スペースを貸し出す

オーナーとして登録し、スペースの情報、営業時間、動画1本、写真5枚以上を入力してください。管理者の承認後に公開されます。

## 営業時間を変更する

オーナーダッシュボードの「マイスペース」タブで、対象スペースの「営業時間を変更」を選んでください。

## ログインできない

ユーザー名またはメールアドレスと、パスワードが正しいかご確認ください。どちらでもログインできます。'),
('faqs', 'zh', '常见问题与帮助', '常见疑问的解答。

## 付款前时段会保留多久？

预订后时段会暂时保留。超过付款时限后，会自动重新开放给其他人。

## 为什么有些时间被划掉？

该时间已过、已被预订，或所选时长超出关门时间。请尝试更短的时长或其他日期。

## 可以预订多长时间？

各空间最短时长不同，会显示在时长选项中。每次预订最长 72 小时。

## 可以取消预订吗？

可以。打开“我的预订”，选择“申请取消”。场地主同意后预订即取消。未付款的预订会自动取消。

## 预订空间

在“探索”中找到空间并打开详情，选择日期、时长和可用的开始时间。付款成功后，预订会显示在“我的预订”中。

## 出租空间

注册场地主账号，填写空间信息和营业时间，上传一段视频和至少五张照片。管理员批准后空间即上线。

## 修改营业时间

打开场地主后台，进入“我的空间”标签页，在要调整的空间上选择“修改营业时间”。

## 无法登录

请确认用户名或邮箱以及密码输入正确。用户名和邮箱都可以用来登录。'),
('faqs', 'fr', 'FAQ et aide', 'Les réponses aux questions les plus fréquentes.

## Combien de temps un créneau est-il gardé avant paiement ?

Le créneau est gardé un moment après ta réservation. Si le délai de paiement passe, il redevient disponible.

## Pourquoi certaines heures sont-elles barrées ?

L’heure est passée, déjà réservée, ou ta durée dépasse la fermeture. Essaie une durée plus courte ou une autre date.

## Combien de temps peut durer une réservation ?

La durée minimale varie selon l’espace et figure dans les options. Le maximum est de 72 heures par réservation.

## Puis-je annuler une réservation ?

Oui. Ouvre Mes réservations, puis choisis Demander l’annulation. Elle est effective une fois acceptée par le propriétaire. Les réservations non payées expirent d’elles-mêmes.

## Réserver un espace

Trouve un espace dans Explorer, ouvre sa page, puis choisis une date, une durée et une heure disponible. Une fois le paiement accepté, la réservation apparaît dans Mes réservations.

## Louer ton espace

Crée un compte hôte, puis ajoute les informations, les horaires, une vidéo et au moins cinq photos. L’espace est en ligne après validation par un admin.

## Modifier les horaires

Ouvre le tableau de bord, va dans l’onglet Mes espaces, puis choisis Modifier les horaires sur l’espace concerné.

## Impossible de se connecter

Vérifie ton nom d’utilisateur ou ton e-mail, ainsi que ton mot de passe. Les deux identifiants fonctionnent.'),
('faqs', 'de', 'FAQ & Hilfe', 'Antworten auf das, was oft gefragt wird.

## Wie lange wird ein Termin vor der Zahlung gehalten?

Der Termin wird nach der Buchung für begrenzte Zeit gehalten. Läuft die Zahlungsfrist ab, wird er wieder frei.

## Warum sind manche Zeiten durchgestrichen?

Die Zeit ist vorbei, schon gebucht, oder deine Dauer geht über die Schließzeit hinaus. Probier eine kürzere Dauer oder ein anderes Datum.

## Wie lang kann eine Buchung sein?

Das Minimum ist je Raum verschieden und steht bei der Dauer. Maximal sind 72 Stunden pro Buchung möglich.

## Kann ich eine Buchung stornieren?

Ja. Öffne Meine Buchungen und wähl Stornierung anfragen. Storniert ist, sobald der Anbieter zustimmt. Unbezahlte Buchungen verfallen von selbst.

## Einen Raum buchen

Such unter Entdecken einen Raum, öffne ihn und wähl Datum, Dauer und eine freie Startzeit. Nach der Zahlung erscheint die Buchung unter Meine Buchungen.

## Einen Raum vermieten

Erstell ein Anbieterkonto und trag Daten, Öffnungszeiten, ein Video und mindestens fünf Fotos ein. Der Raum geht online, sobald ein Admin ihn freigibt.

## Öffnungszeiten ändern

Öffne das Anbieter-Dashboard, geh zum Tab Meine Räume und wähl beim gewünschten Raum Öffnungszeiten ändern.

## Anmeldung klappt nicht

Prüf, ob Benutzername oder E-Mail und das Passwort richtig geschrieben sind. Beides funktioniert zum Anmelden.'),
('faqs', 'ar', 'الأسئلة الشائعة والمساعدة', 'إجابات عن أكثر الأسئلة تكرارًا.

## كم يبقى الموعد محجوزًا قبل الدفع؟

يُحجز الموعد لفترة محدودة بعد الحجز. إذا انتهت مهلة الدفع يُتاح تلقائيًا للآخرين.

## لماذا تظهر بعض الأوقات مشطوبة؟

انتهى ذلك الوقت، أو تم حجزه، أو تتجاوز مدتك وقت الإغلاق. جرّب مدة أقصر أو تاريخًا آخر.

## ما مدة الحجز الممكنة؟

تختلف أقل مدة من مساحة لأخرى وتظهر في خيارات المدة. الحد الأقصى 72 ساعة لكل حجز.

## هل يمكن إلغاء الحجز؟

نعم. افتح حجوزاتي واختر «طلب الإلغاء». يُلغى الحجز بعد موافقة المالك. الحجوزات غير المدفوعة تُلغى تلقائيًا.

## حجز مساحة

ابحث عن مساحة في صفحة الاستكشاف وافتحها، ثم اختر التاريخ والمدة ووقت بدء متاحًا. بعد نجاح الدفع يظهر الحجز في صفحة حجوزاتي.

## تأجير مساحة

أنشئ حساب مالك مساحة، ثم أدخل البيانات وساعات العمل وفيديو واحدًا وخمس صور على الأقل. تُعرض المساحة بعد موافقة المشرف.

## تغيير ساعات العمل

افتح لوحة المالك وانتقل إلى تبويب «مساحاتي»، ثم اختر «تغيير ساعات العمل» في المساحة المطلوبة.

## تعذّر تسجيل الدخول

تأكد من كتابة اسم المستخدم أو البريد وكلمة المرور بشكل صحيح. يمكنك استخدام أي منهما.'),
('about-us', 'en', 'About Us', 'LockinSpace connects people who need a creative space with people who have one.

## What kinds of spaces

Music studios, photo studios, meeting rooms, podcast rooms, performance stages and other creative spaces. We don’t rent out hotels or apartments.

## Paid by the hour

You choose the date, duration and start time. The total price is shown before you book.

## See the room first

Every space must have at least one video and five photos, so you know what it looks like before you arrive.'),
('about-us', 'id', 'About Us', 'LockinSpace mempertemukan orang yang butuh ruang kreatif dengan orang yang punya ruangnya.

## Ruang apa saja

Studio musik, studio foto, ruang meeting, ruang podcast, panggung pertunjukan, dan ruang kreatif lain. Kami tidak menyewakan hotel atau apartemen.

## Dibayar per jam

Kamu memilih tanggal, durasi, dan jam mulai. Harga total sudah terlihat sebelum kamu booking.

## Lihat dulu ruangannya

Setiap ruang wajib punya minimal satu video dan lima foto, jadi kamu tahu kondisinya sebelum datang.'),
('about-us', 'ja', '私たちについて', 'LockinSpaceは、クリエイティブな場所を探す人と、場所を持つ人をつなぎます。

## 取り扱うスペース

音楽スタジオ、撮影スタジオ、会議室、ポッドキャストルーム、ステージなど。ホテルやアパートは扱っていません。

## 時間単位の料金

日付、利用時間、開始時刻を選ぶと、予約前に合計金額が表示されます。

## 事前に部屋を確認

すべてのスペースに動画1本と写真5枚以上の掲載を必須としているので、行く前に様子がわかります。'),
('about-us', 'zh', '关于我们', 'LockinSpace 让需要创意空间的人找到拥有空间的人。

## 有哪些空间

音乐工作室、摄影棚、会议室、播客室、演出舞台以及其他创意空间。我们不出租酒店或公寓。

## 按小时付费

选择日期、时长和开始时间，预订前就能看到总价。

## 先看看空间

每个空间必须至少有一段视频和五张照片，让你到场前就了解实际情况。'),
('about-us', 'fr', 'À propos', 'LockinSpace met en relation ceux qui cherchent un espace créatif et ceux qui en ont un.

## Quels espaces

Studios de musique, studios photo, salles de réunion, studios de podcast, scènes et autres espaces créatifs. Nous ne louons ni hôtels ni appartements.

## Payé à l’heure

Tu choisis la date, la durée et l’heure de début. Le prix total s’affiche avant de réserver.

## Voir la salle avant

Chaque espace doit avoir au moins une vidéo et cinq photos, pour savoir à quoi t’attendre.'),
('about-us', 'de', 'Über uns', 'LockinSpace bringt Menschen, die einen kreativen Raum brauchen, mit denen zusammen, die einen haben.

## Welche Räume

Musikstudios, Fotostudios, Meetingräume, Podcast-Räume, Bühnen und andere kreative Räume. Hotels oder Wohnungen vermieten wir nicht.

## Bezahlt wird pro Stunde

Du wählst Datum, Dauer und Startzeit. Den Gesamtpreis siehst du vor der Buchung.

## Erst den Raum ansehen

Jeder Raum braucht mindestens ein Video und fünf Fotos. So weißt du vorher, was dich erwartet.'),
('about-us', 'ar', 'من نحن', 'يصل LockinSpace بين من يحتاج إلى مساحة إبداعية ومن يملكها.

## أنواع المساحات

استوديوهات موسيقى وتصوير وقاعات اجتماعات وغرف بودكاست ومسارح ومساحات إبداعية أخرى. لا نؤجر فنادق أو شققًا.

## الدفع بالساعة

تختار التاريخ والمدة ووقت البدء، ويظهر السعر الإجمالي قبل الحجز.

## شاهد المكان أولًا

يجب أن تتضمن كل مساحة فيديو واحدًا وخمس صور على الأقل، لتعرف حالتها قبل الحضور.'),
('privacy', 'en', 'Privacy', 'The data we keep and why we keep it.

## Account data

Your name, email and username (if you set one) are used to sign in and to send emails about your account and bookings. Passwords are stored as hashes, so we can’t read them.

## Booking data

We store the space, schedule, total price and payment status so times don’t clash and you can look back at your history.

## Data in your browser

Your sign-in session, language and light or dark mode are stored in your browser. The session is removed when you sign out.'),
('privacy', 'id', 'Privacy', 'Data yang kami simpan dan alasan kami menyimpannya.

## Data akun

Nama, email, dan username (jika diisi) dipakai untuk masuk dan mengirim email tentang akun serta booking. Password disimpan dalam bentuk hash, jadi kami tidak bisa membacanya.

## Data booking

Kami menyimpan ruang, jadwal, total harga, dan status pembayaran supaya jadwal tidak bentrok dan kamu bisa melihat riwayatnya.

## Data di browser

Sesi login, bahasa, dan pilihan mode terang atau gelap disimpan di browser kamu. Sesi login terhapus saat kamu keluar.'),
('privacy', 'ja', 'プライバシー', '保存するデータと、その理由について。

## アカウント情報

名前、メールアドレス、ユーザー名（設定した場合）は、ログインとアカウントや予約に関するメールの送信に使います。パスワードはハッシュ化して保存するため、私たちも読めません。

## 予約情報

予約の重複を防ぎ、履歴を確認できるように、スペース、日時、合計金額、支払い状況を保存します。

## ブラウザに保存する情報

ログイン情報、言語、ライト・ダークモードの設定はブラウザに保存されます。ログイン情報はログアウト時に削除されます。'),
('privacy', 'zh', '隐私', '我们保存哪些数据以及原因。

## 账号数据

姓名、邮箱和用户名（如填写）用于登录以及发送与账号、预订有关的邮件。密码以哈希形式保存，我们无法读取。

## 预订数据

我们保存空间、时间、总价和付款状态，以避免时间冲突，并方便你查看历史记录。

## 浏览器中的数据

登录会话、语言以及浅色或深色模式保存在你的浏览器中。退出登录时会话会被删除。'),
('privacy', 'fr', 'Confidentialité', 'Les données que nous conservons, et pourquoi.

## Données du compte

Ton nom, ton e-mail et ton nom d’utilisateur (si tu en as un) servent à te connecter et à envoyer les e-mails liés au compte et aux réservations. Les mots de passe sont hachés, nous ne pouvons pas les lire.

## Données de réservation

Nous gardons l’espace, l’horaire, le prix total et l’état du paiement pour éviter les conflits et te donner accès à ton historique.

## Données du navigateur

Ta session, ta langue et le mode clair ou sombre sont enregistrés dans ton navigateur. La session est effacée à la déconnexion.'),
('privacy', 'de', 'Datenschutz', 'Welche Daten wir speichern und warum.

## Kontodaten

Name, E-Mail und Benutzername (falls angegeben) nutzen wir für die Anmeldung und für E-Mails zu Konto und Buchungen. Passwörter speichern wir als Hash und können sie nicht lesen.

## Buchungsdaten

Wir speichern Raum, Termin, Gesamtpreis und Zahlungsstatus, damit sich nichts überschneidet und du deinen Verlauf sehen kannst.

## Daten im Browser

Anmeldung, Sprache und heller oder dunkler Modus werden in deinem Browser gespeichert. Die Anmeldung wird beim Abmelden gelöscht.'),
('privacy', 'ar', 'الخصوصية', 'البيانات التي نحتفظ بها وسبب ذلك.

## بيانات الحساب

يُستخدم اسمك وبريدك واسم المستخدم (إن وُجد) لتسجيل الدخول وإرسال رسائل عن الحساب والحجوزات. تُحفظ كلمات المرور مجزأة، فلا يمكننا قراءتها.

## بيانات الحجز

نحفظ المساحة والموعد والسعر الإجمالي وحالة الدفع حتى لا تتعارض المواعيد ولتتمكن من مراجعة سجلك.

## البيانات في متصفحك

تُحفظ جلسة الدخول واللغة والوضع الفاتح أو الداكن في متصفحك. تُحذف الجلسة عند تسجيل الخروج.')
ON CONFLICT (slug, locale) DO NOTHING;

-- Contact Us. Bahasa lain memakai isi Inggris sampai admin menulisnya di /admin/pages.
INSERT INTO site_pages (slug, locale, title, content) VALUES
('contact', 'en', 'Contact Us', 'Questions about a booking or your account? Send them through the [Help Center](/help).

## Listing a public event

Space owners can have a public event shown on the [Events](/events) page. Send us the date, time, location, details and poster through the Help Center.'),
('contact', 'id', 'Contact Us', 'Ada pertanyaan soal booking atau akun? Kirim lewat [Pusat Bantuan](/help).

## Memasang acara publik

Space owner bisa menampilkan acara publiknya di halaman [Event](/events). Kirim tanggal, jam, lokasi, detail, dan posternya lewat Pusat Bantuan.')
ON CONFLICT (slug, locale) DO NOTHING;

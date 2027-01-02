# LockinSpace — System Architecture & Scaffolding Blueprint

> **Tagline:** *Lock your vibe. Book your space.*  
> **Concept:** Platform booking khusus *event & creative spaces* (Studio Musik, Studio Foto, Ruang Meeting, Ruang Pertunjukan, Podcast Room, Workshop Space, dll.) — **bukan** hotel, villa, atau apartemen.

---

## 1. Brand Identity & Design System (Gen Z x Metro UI)

### A. Logo Direction
* **Vibe:** Terinspirasi dari estetika monogram mewah dan simetris ala *Rolls-Royce* (double-letter interlocking, tajam, *timeless*), namun dimodifikasi menjadi lebih modern, geometris, dan *streetwear-friendly* untuk audiens Gen Z.
* **Konsep:** Monogram huruf **`L` dan `S`** yang saling mengunci (*interlocking*) di dalam bingkai persegi panjang vertikal bersudut tajam (`border-radius: 0px` atau minimal), menciptakan ilusi kunci/ruang.
* **Penggunaan:** Ditempatkan sebagai SVG inline yang otomatis beradaptasi dengan mode **Light** (hitam pekat `#09090B`) dan **Dark** (putih bersih `#FAFAFA` atau aksen *electric lime* `#CCFF00`).

### B. UI/UX Direction (Metro UI + Gen Z Aesthetic)
* **Landing Page (Metro UI Grid):** Menggunakan tata letak *tile/bento grid* yang dinamis dan asimetris (terinspirasi Metro UI modern). Setiap *tile* berisi foto/video *hover-to-play* dari ruangan asli, badge kategori, harga per jam, dan kapasitas.
* **Tone & Feel:** Interaktif, tidak kaku, tipografi bold (*Space Grotesk* / *Syne* untuk heading, *Inter* / *Plus Jakarta Sans* untuk body), transisi halus menggunakan Framer Motion, dan *micro-interactions* (misal: tombol *magnetic*, efek *tilt* halus pada card).
* **Theme Support:** Wajib mendukung **Light Mode** & **Dark Mode** secara seamless (menggunakan `next-themes` + CSS variables / Tailwind `dark:` class).
  * *Light Mode:* Off-white `#F8F9FA`, border tegas `#18181B`, aksen `#6D28D9` (Electric Violet) atau `#CCFF00` (Acid Lime).
  * *Dark Mode:* Deep Zinc `#09090B`, card `#18181B`, border `#27272A`, aksen `#CCFF00` (Acid Lime).
* **Home / Explore Menu:** Search bar interaktif (bukan dropdown kaku), dilengkapi filter *chip* kategori horizontal yang bisa di-scroll (Music Studio, Photo Studio, Meeting Room, Stage/Performance, Podcast, Dance Studio, Rooftop, dll.), slider durasi jam, dan kapasitas orang.

---

## 2. Core Business Logic & User Roles

1. **Public / Guest:**
   * Bisa menjelajahi Landing Page (Metro UI) dan halaman Explore/Search.
   * **Wajib Register/Login terlebih dahulu** sebelum melakukan proses booking atau menghubungi penyedia tempat.
2. **Customer (Renter):**
   * Register memilih role sebagai **Penyewa (`RENTER`)**.
   * Bisa mencari tempat, menonton video ruangan, melihat galeri foto, memilih tanggal & **durasi per jam/sesi**, lalu membayar via gateway pihak ketiga.
3. **Space Provider (Host):**
   * Register memilih role sebagai **Penyedia Tempat (`PROVIDER`)**.
   * Bisa mendaftarkan *space* baru dengan **validasi ketat**:
     * **Video:** Minimal **1 video** (tour singkat / preview ruangan).
     * **Foto:** Minimal **5 foto** berkualitas tinggi.
     * **Luas Ruangan:** Angka dalam satuan $m^2$.
     * **Kategori:** Multi/Single select dari daftar kategori.
     * **Kapasitas:** Jumlah maksimal orang (`max_capacity`).
     * **Aturan Durasi Booking:** Penyedia menentukan minimal jam per sesi (misal: min. 2 jam) dan kelipatan jam yang bisa dibooking (misal: per 1 jam atau paket 3 jam).
4. **Admin (`superadmin` dan `co_admin`):**
   * Masuk melalui halaman khusus tersembunyi/terproteksi (`/admin/login`, tidak ditautkan di navbar atau footer), lalu bekerja di `/admin`. Area ini punya kerangka sendiri: sidebar di sisi awal (kanan pada bahasa Arab), top bar berisi judul halaman dan notifikasi, tanpa navbar dan footer publik. `/admin-portal` lama dialihkan ke `/admin`.
   * `superadmin` dibuat dari `.env`. `co_admin` hanya bisa dibuat lewat undangan email dari `superadmin`, dan tidak bisa mengelola akun admin lain.
   * `superadmin` mengurus user dan sistem: akun, verifikasi identitas, undangan admin, log, dan metrik. `co_admin` mengurus customer dan space owner, termasuk space dan keuangannya. Halaman bagian `co_admin` tetap bisa dibuka `superadmin` dari grup Operasional di sidebar. Tier komisi hanya bisa diubah `superadmin`. Tidak ada admin yang bisa memutuskan penarikannya sendiri (`403 PAYOUT_OWN`).
   * Sesi semua akun, termasuk `superadmin`, habis setelah `JWT_EXPIRES_IN`. Username `superadmin` permanen setelah terisi (`403 USERNAME_LOCKED`), karena akun ini adalah jalan masuk darurat.
   * Menonaktifkan dan mengaktifkan user di `/admin/users`. Space milik akun nonaktif tersembunyi dari Explore dan tidak bisa dibooking.
   * Memutuskan refund di `/admin/cancellations` jika salah satu pihak nonaktif.
   * Boleh memiliki space sendiri di `/owner/dashboard`; space milik admin langsung tayang.
   * Di `/admin/categories`: mengatur **kategori space** (nama, ikon, urutan, highlight, aktif). Halaman utama menampilkan kategori yang di-highlight; filter Explore serta formulir space dan room menampilkan semua yang aktif. Kategori yang masih dipakai hanya bisa dinonaktifkan, dan space yang sudah memakainya tetap bisa diedit.
   * Di `/admin/highlights`: mengatur **Landing Page Tiles** (memilih *space* atau foto mana yang tampil di grid Metro UI depan).
   * Di `/admin/highlights`: melihat aturan **Highlight**: 3 space dengan rating tertinggi di negara pengunjung, otomatis dari ulasan.
   * Di `/admin/banners`: mengatur **Header Banner** di atas halaman utama (maksimal 5 aktif, bisa dijadwalkan, link opsional).
   * Di `/admin/careers`: mengatur **lowongan kerja** di `/careers`. Lowongan yang kedaluwarsa tayang lagi setelah `expires_at` diganti ke tanggal mendatang.
   * Di `/admin/spaces`: moderasi/approval *space* baru sebelum tayang.
   * Di `/admin/vouchers`: membuat voucher platform dan mengatur tier komisi (10–25%).
   * Di `/admin/analytics`: GMV, jumlah booking, subsidi, dan konversi voucher.
   * Di `/admin/payouts`: antrean penarikan saldo space owner.
   * Di `/admin/reports`: laporan keuangan dan pajak semua space, dengan unduhan CSV dan PDF.

**Check-in dan ulasan:**

* **Status booking:** `PENDING_PAYMENT`, `CONFIRMED` (sudah dibayar), `CHECKED_IN`, `COMPLETED`, `CANCELLED`. `booking-service` mengubah booking yang waktunya habis menjadi `COMPLETED` setiap menit, termasuk yang tidak pernah di-scan, kecuali masih ada pembatalan yang menunggu keputusan.
* **Tiket:** `checkin_token` (16 byte dari `crypto/rand`, 32 karakter hex) dibuat saat pembayaran masuk. Booking lama mendapatkannya saat QR pertama kali dibuka. Token hanya keluar lewat `GET /bookings/:id/checkin-qr`.
* **Scan:** hanya pemilik space. Scan ulang menampilkan waktu check-in pertama tanpa menimpanya. Check-in sebelum hari booking tidak dicegah; jadwalnya tampil di hasil scan.
* **QR di lokasi** (`/checkin/{checkin_code}`): poster per space dari `/owner/spaces/:id/checkin`. Customer yang login check-in sendiri untuk booking `CONFIRMED` miliknya di space itu, mulai 60 menit sebelum jadwal sampai sesinya selesai. `checkin_code` bukan rahasia; tanpa booking di jam itu kodenya tidak berguna.
* **Portal staf** (`/staff/checkin/{staff_code}`): kodenya acak dan berbeda dari kode di poster, supaya pengunjung tidak bisa mengunci PIN staf. Tanpa akun, cukup PIN 6 digit dari owner. PIN disimpan sebagai hash bcrypt di `space_db`; angka kembar atau berurutan ditolak. Sesi staf adalah JWT 8 jam yang hanya berlaku untuk satu `space_id`, dengan kunci turunan dari `JWT_SECRET` sehingga tidak pernah diterima sebagai token login. Token memuat versi PIN dan dicocokkan di setiap request, jadi mengganti atau mematikan PIN langsung memutus semua sesi staf.
* **Batas tebakan PIN:** 10 percobaan per 15 menit per space (dicatat atomik di database sebelum PIN diperiksa) dan 10 per menit per IP di gateway. Setelah batas per space habis, PIN yang benar pun ditolak sampai 15 menit lewat atau owner mengganti PIN.
* **Yang dilihat staf:** booking lunas hari ini menurut zona waktu space, dengan nama alias customer. Harga, komisi, kontak, dan data space lain tidak dikirim.
* **Ulasan:** satu per booking `COMPLETED`. `space-service` menanyakan booking-nya ke `booking-service` (`GET /internal/bookings/:id`), lalu menyimpan ulasannya. Trigger `space_reviews_rating` menghitung ulang `avg_rating` dan `review_count` di transaksi yang sama setiap kali ulasan ditambah, diubah ratingnya, atau dihapus. Nama lengkap penulisnya tampil untuk umum.

**Jadwal, reschedule, dan pembatalan** (aturannya di `booking-service/internal/models/policy.go`):

* **Paling cepat H+1.** Booking untuk hari ini atau masa lalu dijawab `400 BOOKING_TOO_SOON`. "Hari ini" dihitung di zona waktu kota space; `APP_TIMEZONE` dipakai untuk space tanpa zona waktu dan untuk "bulan ini" di laporan.
* **Kebijakan per space:** `reschedule_deadline_days` (default 1), `cancel_free_days_before` (default 3), `late_cancel_penalty_percent` (default 50). Nilainya disalin ke booking saat dibuat, jadi perubahan owner hanya berlaku untuk booking berikutnya. Booking dari sebelum fitur ini tidak kena denda.
* **Reschedule** berlaku seketika kalau slotnya kosong, di room yang sama dengan durasi dan harga yang sama. Room dikunci selama pengecekan; bentrok dijawab `409 SLOT_TAKEN`. Status tetap `CONFIRMED`, dan UI menampilkan "Jadwal diubah" kalau `reschedule_count` lebih dari 0. Satu booking hanya bisa dipindah satu kali (`400 RESCHEDULE_LIMIT`).
* **Pembatalan oleh customer** berlaku seketika. Selisih hari dihitung dari tanggal kalender, bukan jam, sampai yang lebih awal antara `original_start_at` dan `start_time`. Jadi memindahkan booking ke tanggal jauh tidak menghapus dendanya.

| Angka saat customer membatalkan | Rumus |
| --- | --- |
| `cancel_penalty_amount` | 0 sampai batas bebas denda, setelahnya (subtotal − diskon) × persen denda. Seluruhnya milik owner, tanpa komisi |
| `refund_amount` | (subtotal − diskon) − denda + pajak, masuk ke saldo customer |
| Tidak dikembalikan | Biaya admin |

* **Pembatalan dengan persetujuan** (`cancel-request`) dipakai owner. Customer menyetujui atau menolak; kalau pihak lawan nonaktif, admin yang memutuskan (`PENDING_ADMIN`). Tidak ada denda, dan yang tidak dikembalikan hanya biaya admin.
* **Kalender:** feed per room berisi jadwal terisi tanpa nama customer. Kuncinya (`rooms.ical_feed_token`, 64 karakter acak) dibuat saat owner pertama kali menyalin URL-nya dan bisa diganti kapan saja. Google Calendar hanya bisa membaca URL yang terbuka dari internet, jadi `localhost` tidak bisa disinkronkan.

**Harga booking:** dihitung `booking-service` dan disimpan sebagai snapshot di `bookings`, jadi laporan lama tidak berubah saat tarif diganti.

| Angka | Rumus |
| --- | --- |
| Total bayar customer | (subtotal − diskon) + biaya admin + pajak |
| Pajak | (subtotal − diskon) × tarif negara. Biaya admin tidak dikenai pajak |
| Komisi, voucher platform atau tanpa voucher | subtotal × tarif komisi |
| Komisi, voucher owner | (subtotal − diskon) × tarif komisi |
| Pendapatan bersih owner | dasar komisi − komisi |

* Semua angka dalam satuan utuh mata uang space, dibulatkan ke yang terdekat. `total_price` selalu sama dengan `total_paid_amount`.
* **Tarif komisi** dipilih dari `commission_tiers` menurut pendapatan owner 30 hari terakhir (setelah diskon owner, sebelum komisi, tanpa booking yang di-refund), per mata uang.
* **Voucher platform** ditanggung LockinSpace dan hanya berlaku di space yang pemiliknya mengaktifkannya. **Voucher owner** memotong pendapatan owner dan hanya berlaku di space miliknya.
* **Kuota voucher** dikunci dengan `SELECT ... FOR UPDATE` di transaksi pembuatan booking. Booking yang batal atau tidak dibayar mengembalikan kuotanya.
* **Invoice** (`INV-ID-202612-0001`) diberi nomor saat pembayaran diterima, urut per negara dan bulan menurut zona waktu space.

**Nama role:** akun disimpan sebagai `superadmin`, `co_admin`, atau `customer`. Space owner adalah `customer` dengan `is_spaceowner = true`, jadi satu akun bisa menyewa dan menyewakan. Endpoint registrasi menerima `RENTER` dan `PROVIDER`; `PROVIDER` wajib mengirim `full_name` (nama asli) dan `owner_display_name` (nama toko), dan langsung mendapat `is_spaceowner = true`. Di `PATCH /admin/users/:id` dan filter daftar user, `spaceowner` berarti customer dengan mode itu aktif, dan mengirim `customer` mencabutnya. Akun lama ber-role `spaceowner` diubah otomatis saat auth-service mulai.

**Mode space owner:** customer bisa menyewakan space tanpa membuat akun baru. `POST /users/me/become-spaceowner` mengisi `users.is_spaceowner = true` dan mengembalikan JWT dengan claim `is_spaceowner: true`, sedangkan `role` tetap `customer` supaya booking tetap jalan. Endpoint `/owner/*`, `/provider/*`, dan `POST /spaces` menerima claim itu atau role `spaceowner`, `co_admin`, `superadmin`. Membooking space sendiri ditolak dengan `OWN_SPACE`.

**Space dan room:** satu space owner bisa punya banyak space, dan satu space punya 1 sampai 50 room. Yang dibooking adalah room: bentrok jadwal dihitung per room, jadi dua room di space yang sama bisa dibooking di jam yang sama. Alamat, jam operasional, zona waktu, dan mata uang mengikuti space. Harga, kapasitas, dan durasi minimal di `spaces` adalah ringkasan room aktifnya (termurah, terbesar, tersingkat), dipakai kartu dan filter.

**Nama asli dan nama publik:** `users.full_name` adalah nama asli. Yang boleh melihatnya hanya pemilik akun, admin, dan space owner untuk booking di space miliknya; KYC, invoice, pajak, dan payout juga memakainya. Setelah KYC `VERIFIED`, hanya admin yang bisa mengubahnya. User lain melihat nama publik, yang dihitung di `auth-service/internal/models/alias.go`:

* **Host** (halaman space dan chat): `spaces.host_display_name`, lalu `users.owner_display_name`, lalu `Host LockinSpace`. Untuk akun admin urutannya sama, tetapi nama bawaannya `LockinSpace Official` dan fotonya tidak ditampilkan. Balasan ulasan memakai nama yang sama.
* **Kontak host:** `owner_contact_phone`, `owner_contact_email`, dan `spaces.contact_phone` tidak pernah ada di endpoint publik, supaya transaksi tidak pindah ke luar LockinSpace. `booking-service` mengirimnya sebagai `host_contact` `{phone, email}` (nomor lokasi, lalu nomor brand) hanya ke penyewa yang booking-nya lunas dan berstatus `CONFIRMED` atau `CHECKED_IN`, di `/bookings`, `/bookings/:id`, dan E-Receipt. Sebelum membayar, customer memakai chat. Kontak yang ditulis di chat, judul, atau deskripsi space ditolak (`models.HasContact`). `users.phone` dan `users.email` tidak pernah dikirim ke service lain.
* **Alias pribadi** (ulasan, chat, notifikasi pesan, dan balasan tiket dari admin): `users.display_name`, sama untuk customer dan admin. Kalau kosong: nama asli yang disingkat (`Andi Saputra` menjadi `Andi S.`, nama satu kata menjadi `S***`), atau `LockinSpace Official` untuk admin.

Nama asli dan alias hanya diubah di `/profile`, untuk semua role; `/admin/profile` mengalihkan ke sana. Nama toko hanya diubah di `/owner/profile`. Admin yang turun menjadi user biasa kehilangan alias dan nama tokonya.

Alias tidak boleh berisi `<` atau `>`, dan hanya admin yang boleh memakai nama LockinSpace. Antar service, `GET /internal/users` mengirim `name` (asli) terpisah dari `public_name` dan `host_name`; endpoint publik hanya meneruskan dua yang terakhir.

**Negara akun:** `users.registered_country` (`ID`, `AU`, `JP`) mengunci nomor telepon, dokumen KYC, dan negara space. Bisa diganti sampai KYC dikirim atau mode space owner aktif; setelah itu, negara lain butuh akun baru. Akun `PROVIDER` yang mendaftar tanpa memilih negara dianggap `ID`.

---

## 3. Arsitektur Microservices

Backend menggunakan **Golang** (dipilih karena performa tinggi, konkurensi ringan untuk *booking lock*, dan ekosistem yang rapi). Setiap microservice berjalan di container terpisah dan berkomunikasi via REST/HTTP untuk permintaan yang butuh jawaban langsung, dan via **RabbitMQ** untuk event.

| Service Name | Tech Stack | Port | Tanggung Jawab Utama |
| :--- | :--- | :--- | :--- |
| **`api-gateway`** | Golang (Chi / Reverse Proxy) | `:8000` | *Single entry point*, routing ke tiap microservice, CORS, Rate Limiting, validasi awal JWT. |
| **`auth-service`** | Golang (Fiber/Gin) + PostgreSQL | `:8001` | Register (Renter/Provider), Login, JWT Access & Refresh Token, RBAC Admin, **Email Verification / Notifikasi** (SMTP). |
| **`space-service`** | Golang (Fiber/Gin) + PostgreSQL | `:8002` | CRUD Space, validasi min. 1 video & 5 foto, manajemen kategori, pencarian/filter interaktif, serta CMS untuk Admin (Landing Page Metro Tiles & Highlight). |
| **`booking-service`** | Golang (Fiber/Gin) + PostgreSQL | `:8003` | Logika ketersediaan slot jam, *locking* jadwal agar tidak *double-booking*, kalkulasi harga berdasarkan durasi jam yang dipilih customer, dan status pesanan. |
| **`inbox-service`** | Golang (Gin) + PostgreSQL (`inbox_db`) | `:8005` | Notifikasi di aplikasi, chat, dan tiket bantuan. Data akun diambil dari `auth-service` lewat `/internal/*` (token internal); `inbox_db` tidak punya tabel user. |
| **`payment-mock-service`** | Golang + HTML/Tailwind (Standalone) | `:8004` | **Simulasi Website Pembayaran Pihak Ke-3 (Dummy Gateway)**. Menyediakan UI halaman bayar eksternal (simulasi QRIS / Virtual Account / E-Wallet) dan mengirim **Webhook callback** ke `booking-service` saat user klik "Bayar Sekarang". |
| **`frontend`** | Next.js (App Router) + Tailwind CSS | `:3000` | Aplikasi web utama (Landing Metro UI, Explore, Space Detail, Auth, Dashboard Provider, Admin Portal). |
| **`cms`** | Payload CMS (Next.js), database `cms_db` | `:8086` | Blog dan event, opsional (`CMS_PROVIDER=payload`). Website hanya membaca `/api/public/*`; admin pertama dari env. |
| **`rabbitmq`** | RabbitMQ 3 + Management UI | `:5672`, `:15672` | Message broker antar service. |

**Event RabbitMQ** (exchange topic `lockinspace.events`, helper di `internal/events/rabbitmq.go`):

| Event | Pengirim | Penerima |
| :--- | :--- | :--- |
| `booking.created` | `booking-service` | `inbox-service`, menyimpan notifikasi untuk customer dan pemilik space |
| `payment.succeeded` | `booking-service`, setelah webhook pembayaran tervalidasi | Belum ada |
| `notification.send` | `booking-service` | `auth-service`, mengirim email ke user |
| `otp.email.send` | `auth-service` | `auth-service`, mengirim kode OTP lewat email |
| `otp.whatsapp.send` | `auth-service` | `auth-service`, mengirim kode ke nomor telepon lewat `OTP_PROVIDER` |
| `kyc.submitted` | `auth-service` | `inbox-service`, menyimpan notifikasi untuk admin yang boleh memeriksa |
| `space.taken_down` | `inbox-service`, setelah `space-service` memanggil `POST /internal/space-takedowns` | `inbox-service`, menyimpan notifikasi untuk pemilik space |
| `kyc.reviewed` | `auth-service` | `inbox-service`, menyimpan notifikasi untuk pengirim KYC |
| `cancellation.requires_admin` | `booking-service` | `auth-service` mengirim email, `inbox-service` menyimpan notifikasi untuk semua admin aktif |
| `message.received` | `inbox-service` | `inbox-service`, menyimpan notifikasi untuk penerima pesan |
| `ticket.created` | `inbox-service`, saat tiket baru masuk | `inbox-service`, menyimpan notifikasi untuk semua admin aktif |
| `ticket.replied` | `inbox-service`, saat admin membalas | `inbox-service`, menyimpan notifikasi untuk pembuat tiket |
| `notification.inapp` | `auth-service` (talent dan komunitas) | `inbox-service`, menyimpan notifikasi yang teksnya sudah jadi |

Email memakai queue `auth-service.notifications`, notifikasi navbar memakai `inbox-service.events`. Event yang terkirim dua kali hanya menghasilkan satu notifikasi.

Pesan yang dua kali gagal diproses pindah ke queue `<nama-queue>.failed`. Jika RabbitMQ mati, booking dan chat tetap berjalan tetapi event selama itu hilang.

**Negara pengunjung (Geo-IP), hanya untuk `APP_DEPLOYMENT_MODE=global`:** halaman publik hanya menampilkan space di negara asal pengunjung. `internal/geoip` di `space-service` menentukannya dengan urutan:

1. Header `CF-IPCountry`, `X-Vercel-IP-Country`, lalu `X-Geo-Country`, hanya kalau `TRUST_PROXY_HEADERS=true`. Tanpa itu `api-gateway` membuang ketiga header.
2. Database MaxMind GeoLite2 di `GEOIP_DB_PATH`, kalau diisi. IP-nya dari `X-Forwarded-For` yang ditulis ulang `api-gateway`.
3. `DEV_DEFAULT_COUNTRY` (bawaan `APP_COUNTRY`), hanya untuk localhost dan jaringan lokal.

Kalau negaranya tidak diketahui atau bukan `ID`, `AU`, `JP`, daftar space kosong dan detail space `404`.

| Endpoint | Perilaku |
| :--- | :--- |
| `GET /config/public` | Publik, tidak tergantung pengunjung: negara, mata uang, awalan telepon, bahasa, mode, serta format alamat, dokumen KYC, zona waktu, dan panjang rekening tiap negara yang dilayani |
| `GET /geo/me` | `{country, supported, currency}`. `country` kosong kalau tidak diketahui |
| `GET /spaces`, `/cities`, `/landing/tiles` | Hanya negara pengunjung. Parameter `?country=` diabaikan |
| `GET /spaces/:slug`, `GET /spaces/:id/rooms` | `404` untuk space di negara lain, juga bagi pemilik dan admin |
| `/admin/*`, `/provider/*`, `/bookings/*` | Tidak disaring |
| `GET /highlights` | 3 space dengan rating tertinggi di negara pengunjung |
| `GET /banners/active` | Sama untuk semua negara |

`TRUST_PROXY_HEADERS=true` wajib untuk mode global di production, karena halaman yang dirender server memanggil API dari container `frontend`; tanpa itu semua orang dianggap berada di `DEV_DEFAULT_COUNTRY`. Syaratnya: port `frontend` dan `api-gateway` tertutup dari internet, dan proxy menimpa atau menghapus ketiga header di atas dari request pengunjung.

**Pencarian space** (publik, awalan `/api/v1`):

* `GET /cities`: daftar kota (`name`, `country`) yang punya space tayang di negara pengunjung.
* `/sitemap.xml` dan `/robots.txt` dibuat Next.js saat diminta. Daftar di sitemap disimpan di memori server selama satu jam. Sitemap berisi space di negara bawaan server, artikel, dan halaman publik. Alamat admin sengaja tidak disebut di keduanya.
* `GET /spaces`: semua parameter opsional, 24 hasil per `page`. Jumlah semua hasil ada di header `X-Total-Count`.

| Parameter | Arti |
| :--- | :--- |
| `q` | Dicari di nama, deskripsi, kota, alamat, dan kategori |
| `category`, `city` | Slug kategori, nama kota (huruf besar-kecil diabaikan) |
| `min_price`, `max_price` | Rentang harga per jam, termasuk batasnya |
| `min_duration` | Customer menyewa minimal N jam; space dengan sewa minimum di atas N disaring |
| `min_capacity` | Space muat minimal N orang |
| `min_rating` | Rating minimal, 0 sampai 5. Tidak ditawarkan di halaman Explore, supaya space baru tetap terlihat. Space tanpa ulasan bernilai 0. Memakai rating yang sudah dibulatkan satu desimal, sama dengan `avg_rating` di jawaban |
| `hours`, `date` | Dipakai pencarian Home: durasi tepat N jam, dan masih ada slot kosong di tanggal itu |
| `sort` | `newest` (default), `price_asc`, `price_desc`, `capacity_asc`, `capacity_desc`, `rating_desc` (rating sama: ulasan terbanyak dulu). Nilai lain dijawab `400` |

**Endpoint notifikasi, chat, tiket, blog, dan lokasi** (awalan `/api/v1`):

| Endpoint | Akses |
| :--- | :--- |
| `GET /notifications`, `PATCH /notifications/:id/read`, `PATCH /notifications/read-all` | Semua akun, hanya miliknya |
| `POST /conversations` `{space_id}` | Customer |
| `GET /conversations`, `GET` dan `POST /conversations/:id/messages` | Peserta percakapan. Pesan lama: `?before=<id pesan>`. Nomor telepon, email, dan link chat ditolak `422 CONTACT_BLOCKED` sampai ada booking lunas yang masih berjalan |
| `POST /tickets` | Publik, 10 per menit per IP. Dengan token: `user_id` dari token. Tanpa token: `guest_name`, `guest_email`, `guest_phone` wajib (400 jika salah). Admin 403. |
| `GET /tickets/me` | Customer dan pemilik space |
| `GET /tickets/:id`, `POST /tickets/:id/messages` | Pembuat tiket dan admin. Tiket tamu hanya admin. |
| `GET /admin/tickets?status=&category=`, `PATCH /admin/tickets/:id/status` | Admin |
| `GET /blog/posts?category=`, `GET /blog/posts/:slug` | Publik, hanya artikel terbit |
| `GET` dan `POST /admin/blog/posts`, `GET`, `PUT`, dan `DELETE /admin/blog/posts/:id`, `POST /admin/blog/preview` | Admin. `content` berupa HTML dan disanitasi backend. |
| `GET /categories`, `GET /categories?highlighted=true` | Publik. Hanya kategori aktif, urut `display_order` lalu nama, dengan `other` paling akhir. |
| `GET` dan `POST /admin/categories`, `PATCH` (hanya kolom yang dikirim, slug tidak bisa diubah) dan `DELETE /admin/categories/:id` | `superadmin` dan `co_admin`; selain itu `404`. `DELETE` menjawab `409` kalau kategorinya masih dipakai atau `other`. |
| `GET /faqs?locale=&q=&category=` | Publik. Pertanyaan aktif, urut `display_order` lalu yang terlama. `q` mencari setiap kata di pertanyaan dan jawaban. Bahasa yang belum punya pertanyaan memakai `en`, lalu `id`. |
| `GET /admin/faqs?locale=` (termasuk yang nonaktif) dan `POST /admin/faqs`, `PATCH` (hanya kolom yang dikirim) dan `DELETE /admin/faqs/:id` | `superadmin` dan `co_admin`; selain itu `404` |
| `POST /admin/faqs/image` (multipart `file`) | Sama. JPG/PNG/WebP, maksimal 10 MB. `image_url` di `POST` dan `PATCH` harus hasil upload ini. |
| `GET /careers?q=&department=` | Publik. Lowongan aktif yang belum lewat `expires_at`, yang paling dekat batasnya lebih dulu. Setiap kata di `q` harus ada di judul, requirements, atau lokasi. |
| `GET /admin/careers?status=all\|active\|expired\|inactive` dan `POST /admin/careers`, `PATCH` (hanya kolom yang dikirim) dan `DELETE /admin/careers/:id` | `superadmin` dan `co_admin`; selain itu `404`. Lowongan nonaktif selalu berstatus `inactive`, walau tanggalnya juga sudah lewat. |
| `GET /pages/:slug?locale=` | Publik. Slug: `about-us`, `privacy`. Bahasa yang belum ada memakai `en`, lalu `id`. |
| `GET /admin/pages`, `PUT /admin/pages/:slug` | `superadmin` dan `co_admin` |
| `GET /banners/active` | Publik. Maksimal 5 banner aktif yang sedang dalam jadwal tayang, urut `display_order` lalu yang terbaru. |
| `GET` dan `POST /admin/banners`, `PATCH` (hanya kolom yang dikirim) dan `DELETE /admin/banners/:id` | `superadmin` dan `co_admin`; selain itu `404`. Banner aktif keenam dijawab `409`; yang sudah kedaluwarsa (`ends_at` lewat) tidak dihitung. `ends_at` yang tidak setelah `starts_at` dijawab `400`. |
| `POST /admin/banners/image` (multipart `file`) | Sama. JPG/PNG/WebP, minimal 1200 x 400 px (`400` jika kurang), maksimal 10 MB. `image_url` di `POST` dan `PATCH` harus hasil upload ini; ukurannya diukur ulang server. |
| `PUT /provider/spaces/:id` (mengganti seluruh isi; aturannya sama dengan pendaftaran, status persetujuan dan slug tetap) | Pemilik space |
| `GET /spaces/:id/rooms` | Publik, hanya room aktif |
| `POST /spaces/:id/rooms` `{name, category, capacity, price_per_hour}`, opsional `description`, `area_sqm`, `min_duration_hours`, `duration_step_hours`, `buffer_minutes` | Pemilik space, admin |
| `GET /provider/spaces/:id/rooms` (termasuk yang nonaktif) | Pemilik space, admin |
| `PATCH /rooms/:id` (hanya kolom yang dikirim; `is_active: true` mengaktifkan lagi), `DELETE /rooms/:id` (menonaktifkan, datanya tetap ada untuk booking lama). Room aktif terakhir dijawab `409 LAST_ROOM`. | Pemilik space, admin |
| `POST /spaces` dengan `rooms` (opsional, maksimal 20). Tanpa itu satu room default dibuat dari isian space. Space di luar negara akun dijawab `403 COUNTRY_LOCKED`, juga di `PATCH` dan `PUT`. | Pemilik space |
| `GET /spaces/:id/availability?room_id=&date=&duration=`, `POST /bookings` `{space_id, room_id, start_time, end_time}`. `room_id` wajib kalau room aktifnya lebih dari satu (`422 ROOM_REQUIRED`). Header opsional `Idempotency-Key` (16 sampai 64 huruf, angka, atau tanda hubung): permintaan yang sama dijawab dengan booking pertamanya. Paling banyak 3 booking yang belum dibayar per customer (`409 TOO_MANY_UNPAID`). | Publik; customer |
| `PATCH /spaces/:id` (hanya kolom yang dikirim; `media` dan `operating_hours` diganti utuh) | Pemilik space |
| `PUT /provider/spaces/:id/pause` `{is_paused}` | Pemilik space. Berhenti menerima booking baru, terpisah dari persetujuan admin. Booking yang sudah ada tetap berjalan |
| `GET /admin/spaces?q=&status=&page=` | Admin. 20 per halaman, jumlahnya di `X-Total-Count`. `status`: `pending`, `live`, `paused`, `hidden` (pemilik nonaktif), `down` (diturunkan) |
| `PATCH /admin/spaces/:id` `{is_active, reason}` | Admin. `reason` (5 sampai 500 karakter) wajib saat menurunkan space, lalu dikirim ke pemiliknya |
| `PUT /provider/spaces/:id/location`, `PUT /admin/spaces/:id/location` | Pemilik space, admin |
| `PUT /provider/spaces/:id/media`, `PUT /admin/spaces/:id/media` (mengganti seluruh media; minimal 1 video dan 5 foto) | Pemilik space, admin |
| `POST /auth/logout` (mencabut access token, dan refresh token jika dikirim) | Semua user login |
| `GET /users/me/balance` (saldo customer dan 100 mutasi terbaru) | Semua user login |

**Endpoint profil** (awalan `/api/v1`):

| Endpoint | Akses |
| :--- | :--- |
| `PATCH /profile` (sama dengan `PATCH /users/me`) `{name, display_name, owner_display_name, email, phone, location}` | Semua akun. String kosong menghapus alias. `403 NAME_LOCKED` kalau `name` diganti setelah KYC `VERIFIED` |
| `PATCH /owner/profile` `{owner_display_name, owner_contact_phone, owner_contact_email}` | Space owner dan admin, selain itu `403`. Kolom kosong dihapus, kolom lain diabaikan. `400` kalau format telepon atau email salah |
| `POST /users/me/become-spaceowner` `{owner_display_name, location, phone}` | Customer aktif. `location` dan `phone` boleh kosong kalau sudah ada di profil |
| `POST /users/me/avatar` (multipart, field `file`) | Semua akun. JPG, PNG, atau WebP, maksimal 5 MB, diperiksa dari ekstensi dan isinya |
| `DELETE /users/me/avatar` | Semua akun |

**Endpoint identitas, rekening, dan OAuth** (awalan `/api/v1`):

| Endpoint | Akses |
| :--- | :--- |
| `POST /auth/otp/send` `{channel}`, `POST /auth/otp/verify` `{channel, code}` | Semua user login. `channel`: `email` atau `whatsapp`. Kode 6 digit berlaku 5 menit, jeda kirim ulang 60 detik, 5 kode per jam, 5 kali salah |
| `POST /kyc/files` (multipart, field `file`) | Semua user login. JPG, PNG, atau WebP, maksimal 10 MB. Membalas `{name}` |
| `GET /kyc/files/:name` | Pemilik foto dan admin yang boleh memeriksanya |
| `POST /kyc/submit` `{country, document_type, id_number, id_document, selfie_with_id, photo_360: [depan, kiri, kanan]}`. Data yang tidak sesuai dijawab `400`, `GET /kyc/me`. `country` harus sama dengan negara akun; `phone` wajib kalau akun belum punya nomor. Nomor harus `+62` (`ID`), `+61` (`AU`), atau `+81` (`JP`) | Semua user login kecuali `superadmin` |
| `GET /admin/kyc?status=`, `PATCH /admin/kyc/:id/review` `{status, reason}` | Admin. KYC milik `co_admin` hanya untuk `superadmin` |
| `GET /banks?country=` | Publik. Tanpa `country` memakai `APP_COUNTRY` |
| `POST /bank-accounts/link` `{bank_code, account_number}`, `GET /bank-accounts/me`, `DELETE /bank-accounts/:id` | Pemilik rekening. Bank harus dari negara akun. Pengecekannya mengikuti `PAYMENT_PROVIDER` |
| `POST /auth/password/forgot`, `POST /auth/admin/password/forgot` `{email}` | Publik. Jawabannya selalu sama, ada atau tidak akunnya. Link berlaku 1 jam, paling banyak 3 beruntun per email |
| `POST /auth/password/reset` `{token, password}` | Publik, token dari email dan sekali pakai (`410 RESET_EXPIRED`). Semua sesi lama gugur |
| `GET /auth/oauth/:provider?challenge=`, `GET` atau `POST /auth/oauth/:provider/callback`, `POST /auth/oauth/exchange` `{code, verifier}` | Publik. `provider`: `google` atau `apple` |
| `POST /users/me/complete-profile` `{username, phone, location}` | Akun baru dari Google atau Apple |

| `POST /bookings/calculate` `{space_id, room_id, start_time, end_time, voucher_code}` | Publik. Rincian harga tanpa membuat booking |
| `POST /vouchers/validate` `{code, space_id, subtotal_amount}` | Customer. Kode error: `VOUCHER_INVALID`, `VOUCHER_EXPIRED`, `VOUCHER_USED_UP`, `VOUCHER_MINIMUM`, `VOUCHER_ZERO` |
| `POST /bookings/:id/reschedule` `{start_time}` | Penyewa booking. Tetap bisa saat space-nya dijeda pemiliknya. `400 RESCHEDULE_TOO_LATE`, `400 RESCHEDULE_LIMIT`, `409 SLOT_TAKEN` |
| `POST /bookings/:id/cancel` `{reason, refund_amount}` (opsional). `refund_amount` adalah angka yang disetujui customer; kalau sudah berbeda dijawab `409 BOOKING_CHANGED` | Penyewa booking |
| `GET /bookings` (sama dengan `/bookings/me`), `GET /bookings/:id` | Penyewa booking; selain itu `404`. `host_contact` terisi hanya kalau lunas dan belum selesai |
| `GET /bookings/:id/payment` | Penyewa booking; selain itu `404`. Alamat pembayaran yang sama seperti saat booking dibuat. `409 PAYMENT_CLOSED` kalau sudah dibayar, batal, atau lewat batas waktu |
| `GET /bookings/:id/checkin-qr` | Penyewa booking; selain itu `404`. `400` kalau belum dibayar, dibatalkan, atau sudah selesai |
| `POST /owner/checkin/verify` `{token}` | Pemilik space; token milik owner lain dijawab `404`. `already_checked_in: true` untuk scan ulang |
| `GET /owner/spaces/:id/checkin-settings` | Pemilik space (`space-service`); selain itu `404`. `checkin_code`, `staff_pin_set`, `customer_url`, `staff_url` |
| `POST /owner/spaces/:id/staff-pin` `{pin}` atau `{disable: true}` | Pemilik space. PIN yang tidak sah dijawab `422` |
| `GET /checkin/:code`, `POST /checkin/:code` | Customer yang login. GET menampilkan booking yang bisa check-in sekarang atau jadwal berikutnya; POST mencatat kedatangan. `404 CHECKIN_NO_BOOKING` atau `CHECKIN_CODE_UNKNOWN` |
| `POST /staff/checkin/:code/verify` `{pin}` | Publik. Token staf 8 jam; `401 STAFF_PIN_WRONG`, `403 STAFF_PORTAL_OFF`, `429 STAFF_PIN_LOCKED` |
| `GET /staff/checkin/:code/bookings`, `POST /staff/checkin/:code/bookings/:id` | Token staf untuk space itu; selain itu `401 STAFF_SESSION`. Booking di luar daftar hari ini dijawab `404` |
| `POST /spaces/:id/reviews` `{booking_id, rating, comment, photo_urls}` | Penyewa booking di space itu (`space-service`). `rating` wajib, bilangan bulat 1 sampai 5; isian yang salah dijawab `400 VALIDATION`. `400 BOOKING_NOT_COMPLETED`, `404` untuk booking orang lain atau di space lain, `409 REVIEW_EXISTS` |
| `POST /bookings/:id/review/photos` (multipart `file`) | Penyewa booking, sebelum ulasannya dikirim. Satu foto per request. JPG/PNG/WebP, maksimal 10 MB |
| `GET /spaces/:id/reviews?page=` | Publik, 10 per halaman, terbaru di atas |
| `GET /owner/reviews?page=`, `POST /owner/reviews/:id/reply` `{reply}` | Pemilik space; ulasan di space orang lain dijawab `404` |
| `GET /bookings/:id/calendar.ics` | Penyewa booking, pemilik space, admin; selain itu `404` |
| `POST /rooms/:id/calendar-token` `{rotate}` | Pemilik space. `rotate: true` membatalkan URL lama |
| `GET /rooms/:id/calendar.ics?token=` | Publik dengan token; token salah dijawab `404` |
| `GET /bookings/:id/receipt?lang=` | PDF. Penyewa booking itu dan admin; selain itu `404`. Belum dibayar: `409` |
| `GET`, `POST /admin/vouchers`, `PATCH`, `DELETE /admin/vouchers/:id` | Admin |
| `GET`, `PUT /admin/commission-tiers` `{currency, tiers: [{min_monthly_revenue, commission_rate}]}` | Admin membaca, hanya `superadmin` yang mengubah (`403`). Mengganti semua tier satu mata uang |
| `GET /admin/reports/finance?month=&year=&format=&lang=` | Admin. `format`: kosong (JSON), `csv`, atau `pdf` |
| `GET`, `POST /owner/vouchers`, `PATCH`, `DELETE /owner/vouchers/:id` | Space owner, hanya voucher miliknya |
| `GET /owner/vouchers/platform`, `PUT`, `DELETE /owner/vouchers/platform/:id` | Space owner. Mengaktifkan atau mematikan voucher platform di space-nya |
| `GET /owner/reports/finance?month=&year=&format=&lang=` | Space owner, hanya transaksinya sendiri |

| `GET`, `POST /owner/payouts` `{amount, currency}` | Space owner. `400 PAYOUT_BALANCE`, `400 PAYOUT_BANK_MISSING`, `403 PAYOUT_KYC` |
| `POST /cancellations/:id/respond` `{action, reason}`. `action`: `approve` atau `reject`; `reason` (5 sampai 500 karakter) wajib saat menolak, tersimpan di `response_note` dan dikirim ke pihak lain | Pihak yang gilirannya menjawab: penyewa, pemilik saat booking dibuat, atau admin |
| `GET /admin/payouts?status=`, `PATCH /admin/payouts/:id` `{status, admin_note}` | Admin, selain itu `404`. `REJECTED` wajib bercatatan; status akhir dijawab `409 PAYOUT_FINAL` |
| `GET /owner/analytics`, `GET /admin/analytics` | Space owner (miliknya sendiri); admin, selain itu `404` |
| `GET /admin/logs?service=&level=&q=&date=&limit=` | Admin, selain itu `404`. `service`: `all` (bawaan), `api-gateway`, `auth-service`, `space-service`, `booking-service`, `inbox-service`; `level`: `ERROR` (bawaan), `WARN`, `INFO`, `ALL`; `limit` bawaan 100, maksimal 500. Method lain dijawab `405` |
| `GET /admin/metrics` | Admin, selain itu `404`. Dijawab gateway: ringkasan HTTP, runtime, pool database, endpoint teratas, dan 60 titik grafik |
| `GET /admin/metrics/prometheus` | Format teks Prometheus. Admin, atau `Authorization: Bearer <METRICS_TOKEN>` |
| `POST /profile/delete-account` `{current_password, confirm}` | Pemilik akun. `confirm`: `DELETE` atau `HAPUS`. `422 WRONG_PASSWORD`, `409 ACTIVE_BOOKINGS`, `409 OPEN_PAYOUT`, `403 REAUTH_REQUIRED` |

* **Naik jadi space owner:** `become-spaceowner` menolak selama email (`EMAIL_UNVERIFIED`), nomor WhatsApp (`PHONE_UNVERIFIED`), atau KYC (`KYC_NOT_SUBMITTED`) belum lengkap. Wizard-nya di `/become-spaceowner`; yang sudah menjadi space owner dialihkan ke `/owner/spaces` dan mengurus verifikasi serta rekeningnya di `/owner/onboarding`. `/register?intent=spaceowner` membuka formulir daftar dengan pilihan space owner.
* **Waktu:** semua waktu disimpan dan dikirim API dalam UTC (`timestamptz`, sesi database UTC). Frontend menampilkan jadwal dalam zona waktu kota space, bukan zona browser. Jam operasional adalah jam dinding setempat, jadi tetap `time` tanpa zona dan dibaca bersama `spaces.timezone`.
* **Mata uang:** mengikuti negara space (`ID` IDR, `AU` AUD, `JP` JPY) dan tidak pernah dikonversi. Tagihan, webhook, refund, saldo customer, dan finance owner dipisah per mata uang. Nilainya satuan utuh, tanpa sen. Di `GET /spaces`, `min_price`/`max_price` dibaca dalam mata uang negara pengunjung.
* **Payout:** `/owner/finance` menahan semua payout sampai KYC berstatus `VERIFIED`, termasuk untuk akun yang mendaftar langsung sebagai space owner. Saldo yang bisa ditarik adalah pendapatan bersih dari booking yang sudah selesai dikurangi `owner_wallets.withdrawn`. Baris `owner_wallets` dikunci `FOR UPDATE` selama penarikan, jadi dua permintaan bersamaan tidak bisa memakai saldo yang sama. Alur status: `PENDING` → `PROCESSING` → `PAID`, atau `REJECTED` dari keduanya (saldo kembali dalam transaksi yang sama). Rekening disalin saat pengajuan. Transfernya dilakukan admin di luar aplikasi.
* **Titik lokasi space:** owner memilihnya di peta (`components/LocationMapPicker.tsx`), dan alamatnya diisi dari hasil geocoding (`lib/geocode.ts`) dalam bahasa negara space. Dengan `NEXT_PUBLIC_GOOGLE_MAPS_API_KEY` dipakai Google Maps; tanpa key, atau kalau key-nya ditolak, dipakai Leaflet dan Nominatim. Aturan Nominatim: maksimal satu request per detik dan tanpa saran sambil mengetik, jadi pencariannya jalan saat Enter atau tombol cari ditekan. Untuk produksi dengan banyak owner, pakai key Google. Backend hanya menerima `https://www.google.com/maps...` dan `https://maps.app.goo.gl/...` di `google_maps_url`.
* **Hapus akun:** `auth-service` bertanya ke `booking-service` (`GET /internal/users/:id/obligations`) dan menolak selama ada booking aktif, termasuk di space miliknya, atau payout `PENDING`/`PROCESSING`. Barisnya di `users` tetap ada tanpa data pribadi (`Deleted User`, `deleted_<uuid>@invalid.local`, `deleted_at`); rekening, KYC beserta fotonya, OTP, dan notifikasi (di `inbox-service`) dihapus; space-nya disembunyikan; semua token ditolak. Akun tanpa password (Google, Apple) harus login dalam 10 menit terakhir. Admin tidak bisa menghapus akunnya sendiri.
* **Data simulasi:** `server seed` di auth, space, lalu booking-service (`make seed`) membaca `docs/seed/simulation.json`. Username dan password akunnya sama dengan `ADMIN_*`, `SPACEOWNER_*`, dan `CUSTOMER_*` di `.env.example`; daftarnya di README. Data antar service ditautkan lewat email dan slug: `POST /internal/user-ids` (token internal) mengubah email menjadi ID akun. Booking disimpan lewat jalur yang sama dengan transaksi biasa tanpa mengirim event, dan dikenali dari `payment_ref_id` berawalan `sim_`.
* **Analitik:** per mata uang, tidak pernah dijumlahkan. Okupansi dan jam terbooking dihitung untuk bulan berjalan di zona waktu space, termasuk booking mendatang. GMV adalah `total_paid_amount` tanpa booking yang batal. Konversi voucher adalah booking bervoucher yang dibayar dan tidak batal dibagi semua checkout bervoucher yang sudah tidak menunggu pembayaran.
* **Log sistem:** setiap service menulis JSON ke stdout dan ke `LOG_DIR/<service>.log` (volume `logs`; tanpa `LOG_DIR`, folder `logs/` di tempat service dijalankan). Filenya dipisah karena dua proses tidak bisa merotasi file yang sama. Rotasi 10 MB, 7 arsip terakhir, dikompres. Package `internal/logger` sama persis di semua service.
  * Satu request dicatat sekali: yang gagal oleh service yang menolaknya, yang berhasil (`INFO`) atau ditolak sebelum diteruskan oleh gateway. `request_id` dibuat gateway, diteruskan ke service, dan dikirim ke klien di header `X-Request-Id`.
  * Path dicatat tanpa query. Password, token, cookie, header `Authorization`, email, dan nomor telepon disensor sebelum ditulis, di stdout maupun di file. Kode OTP development hanya dicetak ke stdout.
  * `auth-service` membaca file `api-gateway`, `auth-service`, `space-service`, `booking-service`, dan `inbox-service` untuk `/admin/logs`; log `payment-mock-service` hanya ada di volume dan stdout. `date` memakai `APP_TIMEZONE`. Tanpa `date`, yang dibaca hanya file aktif dan satu arsip terakhir per service. Tidak ada endpoint untuk mengubah atau menghapus log.
* **Metrik sistem:** disimpan di memori `api-gateway` (`internal/metrics`), jadi mulai dari nol saat gateway di-restart dan hanya benar untuk satu instance gateway.
  * Metrik HTTP dihitung di gateway, yang dilewati semua traffic. RPS, persentase error, dan persentil memakai 5 menit terakhir, maksimal 8.192 request; health check, `OPTIONS`, dan `/admin/metrics` tidak dihitung.
  * Endpoint dikelompokkan menurut pola rute, yang dikirim service lewat header `X-Route` dan dibuang gateway. Request yang ditolak gateway tercatat dengan pola rute gateway, misalnya `/api/v1/*`.
  * Setiap 15 detik, dan setiap halaman dibuka, gateway menanyai `GET /internal/metrics` di `auth-service`, `space-service`, `booking-service`, dan `inbox-service` (token internal) untuk memori, goroutine, dan pool database. `payment-mock-service` tidak ikut karena hanya simulasi.
* **Cookie:** pilihan di banner disimpan di `localStorage` (`lockinspace_cookie_consent`: `all` atau `essential`). Saat ini hanya ada cookie esensial. Skrip opsional yang ditambahkan nanti harus memeriksa `readConsent()` di `frontend/src/lib/cookieConsent.ts`.
* **`co_admin`:** wajib ganti password saat pertama masuk dan setiap 30 hari (`PASSWORD_CHANGE_REQUIRED`), lalu mengirim KYC (`KYC_REQUIRED`). Sebelum itu semua `/api/v1/admin/*` dijawab `403`, dan `/admin` mengalihkan ke `/admin/force-password-change` atau `/admin/verify-identity`. `superadmin` dikecualikan.
* **Dokumen KYC per negara:** `ID` menerima KTP (16 digit) dan paspor; `AU` SIM, Photo ID (6–12 huruf atau angka), dan paspor; `JP` My Number Card dan SIM (12 digit), kartu residen (12 huruf atau angka), dan paspor. Nomor paspor 6–9 huruf atau angka. Aturannya di `models/identity.go` dan `lib/identityDocs.ts`.
* **Foto KYC** ada di `KYC_DIR` (volume `kyc`, hanya terpasang di `auth-service`), terpisah dari `UPLOAD_DIR` yang publik.
* **OAuth:** auth-service mengembalikan kode sekali pakai setelah tanda `#`. Kode hanya bisa ditukar dengan `verifier` yang disimpan browser pemulai login. Tanpa `GOOGLE_CLIENT_ID` atau `APPLE_CLIENT_ID`, development memakai halaman simulasi.

Foto profil ditulis `auth-service` ke `UPLOAD_DIR` (volume `uploads`, dipakai bersama `space-service`) dan disajikan lewat `GET /media/:name`. Nama dan foto pemilik di `GET /spaces/:slug` diambil `space-service` dari `auth-service`; kalau tidak terjawab, `owner` tidak dikirim.

Percakapan atau tiket milik orang lain dijawab `404`. Balasan admin mengubah tiket `OPEN` menjadi `IN_PROGRESS`, balasan pembuat tiket membuka lagi tiket `RESOLVED`, dan tiket `CLOSED` tidak bisa dibalas. Balasan untuk tiket tamu dikirim ke emailnya lewat event `notification.send`.

---

## 4. Struktur Direktori (Monorepo)

```text
lockinspace/
├── docker-compose.yml
├── .env.example                     # Sama dengan .env.example.id; ada juga .au dan .jp
├── Makefile
├── database/migrations/             # Skema database `lockinspace`, jalan otomatis di volume kosong
├── services/
│   ├── api-gateway/
│   │   ├── Dockerfile
│   │   ├── go.mod
│   │   └── main.go
│   ├── auth-service/
│   │   ├── Dockerfile
│   │   ├── go.mod
│   │   ├── cmd/main.go
│   │   └── internal/ (handlers, models, mail, db, events)
│   ├── space-service/
│   │   ├── Dockerfile
│   │   ├── go.mod
│   │   ├── cmd/main.go
│   │   └── internal/ (handlers, models, db)
│   ├── booking-service/
│   ├── inbox-service/
│   │   ├── Dockerfile
│   │   ├── go.mod
│   │   ├── cmd/main.go
│   │   └── internal/ (handlers, models, db, events)
│   └── payment-mock-service/
│       ├── Dockerfile
│       ├── go.mod
│       ├── main.go
│       └── templates/checkout.html
└── frontend/
    ├── Dockerfile
    ├── package.json
    ├── next.config.ts
    ├── messages/                    # Teks UI: en (default), id, ja, zh, fr, de, ar
    └── src/
        ├── i18n/                    # next-intl dan bahasa per negara (regions.ts); pilihan disimpan di cookie NEXT_LOCALE, tanpa prefix URL
        ├── app/
        │   │                            # Halaman publik dan user ada di route group (site)/ (navbar + footer), termasuk admin/login dan admin/invite
        │   │                            # Halaman private memanggil requireAccess() dari lib/guard.ts: token di cookie diperiksa ke auth-service (AUTH_SERVICE_URL), yang tidak berhak mendapat 404 di area admin dan 403 di halaman customer & space owner
        │   ├── not-found.tsx            # 404 yang sama untuk alamat salah dan halaman admin
        │   ├── forbidden.tsx            # 403 (ForbiddenState): guest diminta login, customer ditawari mode space owner
        │   ├── page.tsx                 # Landing Page (Metro UI)
        │   ├── explore/page.tsx         # Interactive Search & Filter
        │   ├── spaces/[slug]/page.tsx   # Detail + Video + Booking Picker
        │   ├── auth/                    # Login & Register (Renter/Provider)
        │   ├── owner/                   # Layout sidebar kiri, aksen teal/emerald (menu di lib/ownerNav.ts); dashboard/: traffic, booking, finance; spaces/: daftar space; spaces/new & spaces/[id]/edit: formulir space; spaces/[id]/rooms: kelola room
        │   ├── my-bookings/             # Booking customer & pengajuan refund
        │   ├── my-balance/              # Saldo customer dan riwayat mutasi
        │   ├── admin/                   # Ringkasan + layout sidebar kiri, aksen indigo/amber (menu di lib/adminNav.ts)
        │   ├── admin/highlights/        # Highlight & tile landing page
        │   ├── admin/banners/           # Header banner halaman utama
        │   ├── admin/careers/           # Lowongan kerja
        │   ├── admin/spaces/            # Persetujuan & lokasi space
        │   ├── admin/invitations/       # Mengundang co-admin
        │   ├── admin/cancellations/     # Keputusan refund
        │   ├── admin/login/             # Login admin (hanya lewat URL)
        │   ├── admin/users/             # Daftar user (admin)
        │   ├── admin/tickets/           # Tiket masuk (admin)
        │   ├── admin/blog/              # Daftar artikel; new/ dan [id]/edit/ berisi editor TipTap (admin)
        │   ├── admin/pages/             # Daftar pertanyaan FAQ & Help, editor About Us dan Privacy, dalam 7 bahasa (admin)
        │   ├── messages/                # Chat customer dan pemilik space
        │   ├── help/                    # Kirim tiket (publik); tickets/ berisi percakapan tiket milik user
        │   ├── admin/invite/            # Menerima undangan co-admin
        │   ├── profile/                 # Edit profil & ganti password
        │   ├── info/faqs/               # FAQ & Help: pencarian, kategori, accordion (faq_items + artikel FAQ/Help)
        │   ├── info/[slug]/             # About, Privacy (site_pages + editor blog)
        │   ├── careers/                 # Lowongan kerja (career_jobs); /info/career dialihkan ke sini
        │   └── blog/                    # Artikel & pemberitahuan, hanya dari blog_posts
        ├── components/
        │   ├── LogoLockinSpace.tsx      # SVG Monogram Rolls-Royce inspired
        │   ├── ProfileDropdown.tsx      # Satu-satunya dropdown profil, di navbar publik, admin, dan space owner
        │   ├── OwnerCta.tsx             # Ajakan menyewakan space di landing page, sesuai status login
        │   ├── DashboardShell.tsx       # Kerangka sidebar kiri (start) untuk admin dan space owner; warna per mode lewat data-mode di globals.css
        │   ├── ThemeToggle.tsx          # Light / Dark Mode Switch
        │   ├── HomeBannerCarousel.tsx   # Banner di atas halaman utama
        │   └── MetroGrid.tsx
        └── lib/                         # api.ts, guard.ts (akses halaman), logout.ts, upload.ts + useUploads.ts (upload XHR dengan progress)
```

---

## 5. Rancangan Skema Database (PostgreSQL)

Setiap service idealnya memiliki schema/database terpisah di dalam instance PostgreSQL (atau multi-database dalam satu container saat development).

* **`auth_db`**:
  * `users` (`id`, `full_name`, `username` [unik, opsional], `email`, `password_hash`, `role` [`superadmin`, `co_admin`, `spaceowner`, `customer`], `is_verified`, `phone`, `location`, `password_changed_at`, `created_at`, `is_active`, `is_spaceowner`, `display_name`, `owner_display_name`, `owner_contact_phone`, `owner_contact_email` [kontak brand untuk customer yang sudah membayar], `avatar_url`, `oauth_provider`, `oauth_id`, `email_verified_at`, `phone_verified_at`, `profile_completed`, `must_change_password`, `password_expires_at`)
  * `kyc_verifications` (`id`, `user_id`, `country` [`ID`, `AU`, `JP`], `document_type`, `id_number`, `id_document_url`, `selfie_with_id_url`, `photo_360_url`, `status` [`PENDING`, `VERIFIED`, `REJECTED`], `rejection_reason`, waktu): satu yang aktif per user
  * `users.registered_country`: `ID`, `AU`, `JP`, atau NULL kalau belum dipilih
  * `otp_verifications`: kode hanya disimpan sebagai HMAC-SHA256
  * `banks` (`code`, `name`, `country`) dan `user_bank_accounts`: satu rekening utama per user
  * `revoked_tokens` (`token_hash` [SHA-256], `expires_at`): token yang sudah logout
  * `customer_balances` (`user_id`, `currency`, `balance`) dan `balance_transactions` (`user_id`, `type`, `amount`, `currency`, `booking_id`, `description`, `balance_after`); kolom lama `users.customer_balance` tidak dipakai lagi: saldo customer dari refund, terpisah dari finance space owner yang dihitung dari `bookings`
  * Refund: pembatalan `APPROVED` di `booking_db` memanggil `POST /internal/refunds` di auth-service (HMAC `JWT_SECRET`, satu kali per booking), lalu mengisi `booking_cancellations.refund_credited_at` dan mengirim event `refund.credited`. Yang belum masuk diulang tiap menit.
  * `password_resets` (`user_id` [PK], `token_hash` [SHA-256], `email`, `expires_at`, `created_at`)
  * `admin_invitations` (`id`, `email`, `invited_by`, `token` [hash SHA-256], `expires_at`, `accepted_at`, `created_at`)
  * `notifications` (`id`, `event_id`, `user_id`, `type`, `title`, `body`, `link_url`, `is_read`, `created_at`), unik per (`event_id`, `user_id`)
  * `conversations` (`id`, `space_id`, `space_title`, `space_slug`, `host_display_name` [salinan dari `spaces`], `customer_id`, `owner_id`, waktu), unik per (`space_id`, `customer_id`, `owner_id`). `space_id` tanpa foreign key karena space ada di `space_db`.
  * `messages` (`id`, `conversation_id`, `sender_id`, `body`, `is_read`, `created_at`)
  * `support_tickets` (`id`, `user_id` [NULL untuk tamu], `is_guest`, `guest_name`, `guest_email`, `guest_phone`, `subject`, `category` [`booking`, `payment`, `refund`, `account`, `other`], `status` [`OPEN`, `IN_PROGRESS`, `RESOLVED`, `CLOSED`], waktu)
  * `ticket_messages` (`id`, `ticket_id`, `sender_id` [NULL untuk tamu], `sender_role`, `body`, `created_at`)
* **`space_db`**:
  * `space_categories` (`id`, `slug`, `name`, `icon`, `is_highlighted`, `is_active`, `display_order`, `created_at`, `updated_at`): sumber tunggal kategori. `rooms.category` merujuk `slug`, jadi slug tidak pernah berubah. `other` (Lainnya) selalu aktif dan selalu terakhir
  * `space_moderations` (`space_id`, `admin_id`, `is_active`, `reason`, `created_at`): riwayat persetujuan dan penurunan space oleh admin.
  * `spaces` (`id`, `provider_id`, `host_display_name` [opsional], `contact_phone` [opsional], `category_id`, `title`, `slug`, `description`, `area_sqm`, `max_capacity`, `price_per_hour`, `min_duration_hours`, `buffer_minutes` (jeda antar booking, 0-240), `reschedule_deadline_days`, `cancel_free_days_before`, `late_cancel_penalty_percent`, `location_city` (nama kota untuk kartu dan filter, diturunkan dari `regency_district`), `address` (jalan dan nomor), `country` (`ID`, `AU`, `JP`), `province_state`, `regency_district`, `subdistrict` (kecamatan, hanya `ID`), `postal_code`, `po_box`, `timezone` (harus sesuai negaranya), `latitude`, `longitude`, `google_maps_url`, `avg_rating` dan `review_count` (salinan ringkas dari `space_reviews`), `checkin_code` [UNIQUE], `staff_pin_hash` [bcrypt, NULL = portal staf nonaktif], `staff_pin_updated_at`, `staff_pin_attempts` dan `staff_pin_window_at` [batas tebakan], `is_active`, `created_at`)
  * `space_reviews` (`id`, `booking_id` [UNIQUE, ID di `booking_db`], `space_id`, `room_id`, `user_id`, `rating` [smallint, 1 sampai 5], `comment`, `photo_urls` [maksimal 3], `owner_reply`, `owner_replied_at`, `created_at`, `updated_at`)
  * `rooms` (`id`, `space_id`, `name`, `category` [slug kategori], `description`, `area_sqm`, `capacity`, `price_per_hour`, `min_duration_hours`, `duration_step_hours`, `buffer_minutes`, `ical_feed_token` [UNIQUE], `is_active`, waktu). Room default memakai ID yang sama dengan space-nya.
  * `space_media` (`id`, `space_id`, `media_type` [`VIDEO`, `IMAGE`], `url`, `sort_order`) — *Validated at service layer: $\ge 1$ VIDEO, $\ge 5$ IMAGE.*
  * `landing_tiles` (`id`, `space_id`, `title_override`, `col_span`, `row_span`, `order_index`, `is_visible`) — *Diatur Admin.*
  * `space_views` (`id`, `space_id`, `viewer_id` [NULL jika belum login], `ip_hash`, `viewed_at`)
  * `blog_posts` (`id`, `title`, `slug`, `category` [`help`, `faq`, `privacy`, `pemberitahuan`, `artikel`], `content`, `content_format` [`HTML`; `MARKDOWN` hanya artikel lama], `cover_url`, `status` [`DRAFT`, `PUBLISHED`], `author_id`, `published_at`, `created_at`, `updated_at`). *Artikel dari /admin/blog; `CMS_PROVIDER=payload` menambahkan artikel dari service `cms`.*
  * `home_banners` (`id`, `title`, `category` [`seasonal`, `promo`, `announcement`, `other`], `image_url`, `image_width`, `image_height`, `link_url` [NULL berarti tidak bisa diklik], `open_in_new_tab`, `display_order`, `is_active`, `starts_at`, `ends_at`, `created_by` [ID user di `auth_db`], `created_at`, `updated_at`) — *Diatur Admin.*
  * `career_jobs` (`id`, `title`, `department`, `location`, `employment_type` [`FULL_TIME`, `PART_TIME`, `CONTRACT`, `INTERNSHIP`], `description`, `requirements` [satu poin per baris], `apply_url` [`https://`, `http://`, `mailto:`], `expires_at` [NULL berarti tanpa batas], `is_active`, `created_by` [ID user di `auth_db`], `created_at`, `updated_at`) — *Teks biasa; tag HTML dibuang saat disimpan.*
  * `faq_items` (`id`, `locale`, `category` [`Booking`, `Payment`, `Cancellation & Refund`, `Space Owner`, `Account & KYC`, `General`], `question`, `answer` [Markdown], `image_url`, `display_order`, `is_active`, `updated_by` [ID user di `auth_db`], `created_at`, `updated_at`) — *Diisi sekali dari baris `faqs` di `site_pages` saat tabelnya dibuat.*
  * `site_pages` (`id`, `slug` [`about-us`, `privacy`; `faqs` hanya arsip], `locale`, `title`, `content` [Markdown], `updated_by` [ID user di `auth_db`, NULL berarti masih isi bawaan], `updated_at`, unik per `slug` + `locale`) — *Sumber utama halaman `/info`. Isi bawaannya ada di `internal/db/site_pages.sql` dan tidak pernah menimpa hasil edit admin.*
  * `inactive_users` (`user_id`) — *Salinan status akun dari `auth-service`, dikirim saat admin mengubah status.*
* **`booking_db`**:
  * `bookings` (`id`, `space_id`, `room_id` [tanpa foreign key karena room ada di `space_db`; diperiksa lewat `space-service`], `renter_id`, `start_time`, `end_time`, `original_start_at` [jadwal saat dibuat], `duration_hours`, `total_price`, `currency`, `timezone` (dua terakhir disalin dari space saat dibooking), `status` [`PENDING_PAYMENT`, `CONFIRMED`, `CHECKED_IN`, `CANCELLED`, `COMPLETED`], `checkin_token` [UNIQUE], `checked_in_at`, `checked_in_by`, `payment_ref_id`, `created_at`, dan snapshot uang: `owner_id`, `voucher_id`, `voucher_code`, `voucher_funded_by`, `subtotal_amount`, `discount_amount`, `admin_fee_amount`, `tax_rate`, `tax_amount`, `total_paid_amount`, `commission_rate`, `commission_amount`, `owner_net_amount`, `invoice_number` [UNIQUE], `paid_at`; lalu salinan kebijakan space, `reschedule_count`, `reschedule_requested_start`, `reschedule_requested_end`, `cancel_penalty_amount`, `refund_amount`)
  * `vouchers` (`id`, `code` [UNIQUE], `name`, `created_by_role`, `created_by_user_id`, `discount_percent`, `max_discount_amount`, `min_transaction`, `currency`, `usage_limit`, `used_count`, `space_id`, `starts_at`, `ends_at`, `is_active`, `created_at`), `voucher_activations` (`voucher_id`, `owner_id`)
  * `commission_tiers` (`id`, `currency`, `min_monthly_revenue`, `max_monthly_revenue`, `commission_rate`, `updated_at`), `invoice_counters`
  * `owner_wallets` (`owner_id`, `currency`, `withdrawn`) dan `payout_requests` (`id`, `owner_id`, `bank_name`, `account_number`, `account_holder`, `currency`, `amount`, `status` [`PENDING`, `PROCESSING`, `PAID`, `REJECTED`], `admin_note`, `processed_by`, `processed_at`, `created_at`). ID user tanpa foreign key karena tabelnya di `auth_db`.
  * `booking_cancellations` (`id`, `booking_id`, `requested_by`, `requester_role`, `reason`, `status` [`PENDING_OWNER`, `PENDING_CUSTOMER`, `PENDING_ADMIN`, `APPROVED`, `REJECTED`], `owner_approved`, `customer_approved`, `admin_resolved_by`, `created_at`, `updated_at`)

Setiap service membaca koneksinya dari `DATABASE_URL`. Di Docker Compose nilainya diisi dari `AUTH_DB_URL`, `SPACE_DB_URL`, dan `BOOKING_DB_URL`; di cloud, isi `DATABASE_URL` langsung per service. Database `lockinspace` (dari `database/migrations`) belum dipakai service mana pun.

---

## Keamanan

| Area | Aturan | Lokasi |
| --- | --- | --- |
| Sesi | JWT ada di cookie `lockinspace.token` (`HttpOnly`, `SameSite=Lax`, `Secure` saat production). Request browser (ada header `Origin`) tidak pernah menerima token di body; klien lain tetap menerimanya dan memakai `Authorization: Bearer`. | `auth-service/internal/handlers/auth.go`, `api-gateway/main.go` |
| CSRF | Request yang mengubah data ditolak (403) kalau `Origin` tidak ada di `ALLOWED_ORIGINS`, atau kalau hanya membawa cookie tanpa `Origin`. Pengecualian: callback OAuth, yang dijaga `state` bertanda tangan. | `api-gateway/security.go` |
| Rate limit per IP pengunjung (dari proxy kalau `TRUST_PROXY_HEADERS=true`). GET dari server Next.js dibebaskan lewat `SSR_TOKEN` | Login dan register 10/menit, OTP 10/menit, tiket 10/menit, foto profil dan KYC 30/menit, media 60/menit, cek voucher 20/menit, hitung harga 60/menit, endpoint auth lain 20/menit, sisanya `RATE_LIMIT_PER_MINUTE`. | `api-gateway/main.go` |
| Rate limit per akun | 10 login gagal, lalu satu percobaan per menit. OTP: jeda 60 detik, 5 kode per jam, 5 percobaan per kode. | `auth-service/internal/services/{throttle,otp}.go` |
| HTML | Dibersihkan bluemonday saat disimpan, lalu DOMPurify di `SafeHtml`, satu-satunya komponen yang boleh memakai `dangerouslySetInnerHTML`. | `space-service/internal/models/sanitize.go`, `frontend/src/components/SafeHtml.tsx` |
| CSP | Skrip hanya jalan dengan nonce yang berbeda di setiap halaman. Sumber baru (iframe, API) ditambahkan di sini. | `frontend/src/lib/csp.ts`, `frontend/src/proxy.ts` |
| Upload | Tipe ditentukan dari isi file, nama diganti menjadi UUID, SVG ditolak. File KYC ada di `KYC_DIR` dan hanya dibuka lewat endpoint yang memeriksa pemilik. | `uploads.go`, `avatars.go`, `kyc.go` |
| `/internal/*` | Tidak diteruskan gateway, dan mewajibkan `X-Internal-Token` (turunan `JWT_SECRET`) atau tanda tangan HMAC. | `internal/middleware/security.go` |
| Production | Service tidak mau start kalau secret masih contoh atau pendek, `SEED_DEMO_DATA=true`, atau origin bukan https. `PAYMENT_PROVIDER=dummy` ditolak; `payment-mock-service` hanya menjawab `/health`. | `internal/config/production.go` |

Batas rate limit disimpan di memori tiap proses. Kalau gateway atau auth-service dijalankan lebih dari satu, pindahkan ke Redis. Kalau gateway berada di belakang load balancer, IP klien harus dibaca dari header tepercaya milik load balancer itu.

## 6. Environment Variables

Daftar lengkap beserta penjelasannya ada di `.env.example.id`, `.env.example.au`, dan `.env.example.jp`; salin satu menjadi `.env`. `.env.example` sama dengan versi Indonesia. Test di `auth-service/internal/config/envfile_test.go` menjaga isi keempatnya tetap sejalan.

### Wilayah

| Variabel | Nilai | Bawaan |
| :--- | :--- | :--- |
| `APP_COUNTRY` | `ID`, `AU`, `JP` | `ID` |
| `APP_CURRENCY` | `IDR`, `AUD`, `JPY` | Mengikuti negara |
| `APP_PHONE_PREFIX` | `+62`, `+61`, `+81` | Mengikuti negara |
| `APP_DEFAULT_LOCALE` | Bahasa yang tersedia di negara itu (`frontend/src/i18n/regions.ts`); selain itu dipakai bahasa bawaan negaranya | Mengikuti negara (`id`, `en`, `ja`) |
| `APP_DEPLOYMENT_MODE` | `regional`, `global` | `regional` |

| `CUSTOMER_ADMIN_FEE_ID`, `_AU`, `_JP` | Satuan utuh mata uang negaranya | `5000`, `2`, `200` |
| `TAX_RATE_ID`, `_AU`, `_JP` | Pecahan 0 sampai 1 | `0.11`, `0.10`, `0.10` |
| `PDF_CJK_FONT` | Path font TTF untuk PDF Jepang dan Mandarin | Font di image Docker; tanpa font itu PDF-nya berbahasa Inggris |

Mata uang atau awalan telepon yang tidak cocok dengan negaranya membuat service berhenti saat start.

* **`regional`**: akun, dokumen, bank, dan space hanya dari `APP_COUNTRY`. Geo-IP tidak dipakai; semua pengunjung melihat space di negara itu.
* **`global`**: `ID`, `AU`, dan `JP` sekaligus, dengan penyaringan Geo-IP.

Aturan per negara ada di `internal/config/region.go`, sama persis di `auth-service`, `space-service`, dan `booking-service` (dijaga `TestRegionSamaDiSemuaService`). Frontend tidak menyimpan salinan aturannya: `lib/region-config.ts` membaca `GET /config/public` paling sering sekali semenit.

**Menambah negara:** isi satu entri di `region.go` dan salin ke ketiga service, tambahkan bank di `auth-service/internal/db/schema.sql`, perluas `CHECK` kolom `country` dan `registered_country`, lalu di frontend tambahkan tipe `Country`, `Currency`, urutan di `fullAddress`, dan label `spaces.address<KODE>`. Terakhir jalankan `UPDATE_GOLDEN=1 go test ./internal/handlers -run TestConfigPublic` di `auth-service`.

### Penyedia layanan

| Interface | Variabel | Pilihan | Lokasi |
| :--- | :--- | :--- | :--- |
| `PaymentProvider` (tagihan, webhook, refund) | `PAYMENT_PROVIDER` | `dummy`, `midtrans`, `xendit`, `stripe` | `booking-service/internal/payment` |
| `PaymentProvider` (rekening bank) | `PAYMENT_PROVIDER` | Sama | `auth-service/internal/services/bank_providers.go` |
| `OTPProvider` | `OTP_PROVIDER` | `mock`, `whatsapp`, `twilio` | `auth-service/internal/services/otp_providers.go` |
| `storage.Provider` | `STORAGE_PROVIDER` | `local`, `s3`, `minio`, `gcs` | `internal/storage` di `auth-service` dan `space-service` |
| Konten blog dan event | `CMS_PROVIDER` | `local`, `payload` | `frontend/src/lib/content.ts`, `cms/` |

* Service berhenti saat start kalau kunci penyedia yang dipilih kosong atau masih contoh (`your_...`).
* `midtrans` dan `xendit` hanya diterima kalau semua negara yang dilayani memakai rupiah.
* **Webhook** penyedia sungguhan: `POST /api/v1/payments/webhook`. Midtrans diperiksa dengan `signature_key`, Stripe dengan `Stripe-Signature`, Xendit dengan `X-Callback-Token`. Rute ini tidak ada saat `PAYMENT_PROVIDER=dummy`; simulasi memakai `/internal/webhooks/payment` di network internal.
* **Refund** semua penyedia masuk ke `customer_balance`. Pembayaran yang datang setelah slotnya dilepas juga masuk ke sana.
* **Rekening:** hanya Midtrans (Iris) yang mengambil nama pemilik dari bank. Dengan `xendit` dan `stripe`, rekening tersimpan dengan `is_verified = false`.
* **Dokumen KYC** memakai bucket sendiri (`S3_KYC_BUCKET`) dan tetap hanya dibuka lewat endpoint yang memeriksa pemilik.
* Service `cms` hanya jalan dengan `COMPOSE_PROFILES=payload`.

## Testing
* `make test-unit` (atau `npm run test:unit`): unit test kelima service Go dan frontend (Vitest), tanpa Docker.
* `make test-integration` (atau `npm run test:integration`): kelima service dijalankan sebagai proses sungguhan lewat API Gateway. Database dan vhost RabbitMQ `lockinspace_test` dibuat ulang setiap run, jadi data dev tidak tersentuh. Kodenya di `tests/integration/`.

---


```

## Pencairan dan komplain

Dana sewa masuk saldo pendapatan spaceowner 3 hari setelah check-in (atau setelah sesi selesai tanpa check-in), dan ditahan selama komplain terbuka. Komplain (`booking_complaints`) wajib menyertakan foto dan video, disimpan privat di `EVIDENCE_DIR` / `S3_EVIDENCE_BUCKET`. Nominal disepakati customer dan spaceowner lalu disetujui admin; tanpa sepakat 3 hari, admin memutuskan. Pengembaliannya dipotong dari bagian spaceowner. `PAYOUT_AUTO_TRANSFER` (bawaan aktif di luar production) menganggap penarikan ke bank langsung terkirim.


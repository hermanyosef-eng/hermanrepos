# Laporan Audit Usability LockinSpace

> **Status 3 Januari 2027:** sudah diperbaiki dan ada di `main`, kecuali temuan 36 (sengaja dilewati). Belum tuntas: 34 (webhook yang gagal belum diulang), 42 (hanya pesan yang bisa muncul dari isian pengguna), dan 46 (`npm audit` di `cms` masih melaporkan 4 high dan 6 moderate).

- **Tanggal:** 2 Januari 2027
- **Versi:** `main` di commit `14f1159`, stack Docker lokal
- **Panduan:** `docs/USABILITY_AUDIT_SKILLS.MD`
- **Cara:** pembacaan kode (keamanan, alur uang, frontend), 242 kunjungan halaman di Chrome sebagai tamu, customer, pemilik space, dan superadmin (1280px; 375px untuk sebagian besar halaman), cek semua link internal, `govulncheck` dan `npm audit`.
- **Sudah lolos sebelumnya:** CI untuk commit ini (unit, integrasi, e2e, build image).
- **Belum diuji:** alur berbayar tidak diklik di browser, gateway pembayaran asli, kamera QR, login Google/Apple, co-admin, dark mode seluruh halaman, dan pengiriman webhook sungguhan.

Tanda ✔ berarti sudah saya periksa ulang di kode atau di browser. Tanpa tanda berarti hasil pembacaan kode yang **belum diperagakan**.

## Ringkasan

| Persona | Skor | Alasan |
|---|---|---|
| Customer | 6/10 | Cari dan booking mulus, tetapi tambah jam bisa memotong uang dua kali. |
| Spaceowner | 7/10 | Dashboard lengkap, beberapa aksi hapus tanpa konfirmasi. |
| Admin | 8/10 | Akses terlindungi dan semua menu terbuka; daftar space meluber di HP. |

**Jumlah temuan:** 1 CRITICAL, 8 HIGH, 22 MEDIUM, 15 LOW. Link internal rusak: 1.

**3 perbaikan tercepat:**
1. Tambah jam: satu tagihan tertunda per booking, dan tolak (refund) kalau jadwal sudah berubah sejak ditagih (temuan 1 dan 2).
2. Tambahkan `/inbox`, `/my-communities`, dan rute privat `/communities` ke `isPrivate` di gateway (temuan 6).
3. Kirim link grup hanya ke anggota yang disetujui, dan kunci `channel_url` setelah komunitas tayang (temuan 8 dan 17).

Singkatan path: `bs/` = `services/booking-service/internal/`, `auth/` = `services/auth-service/internal/`, `fe/` = `frontend/src/`.

## Temuan

| No | Severity | Area / Route | Problem Found | User Impact | Recommended Fix |
|---|---|---|---|---|---|
| 1 | CRITICAL | `POST /bookings/:id/extend` + webhook | ✔ Kunci idempotensi berganti tiap menit, tagihan lama tidak dibatalkan, dan saat lunas tidak dicek apakah jadwal masih sama (`bs/services/extend.go:66`, `bs/repository/charges.go:209`, `packages.go:249`). Dua tagihan tambah jam bisa dibayar keduanya. | Dipotong dua kali, jam hanya bertambah sekali. Kalau urutannya 2 jam lalu 1 jam, jam selesai mundur dan jam yang sudah dibayar dijual lagi. | Satu EXTEND tertunda per booking; simpan jadwal dasar dan refund kalau sudah berubah. |
| 2 | HIGH | Tambah jam lalu reschedule | Reschedule gratis tidak membatalkan tagihan EXTEND; pembayaran sesudahnya memakai jam selesai dari jadwal lama (`charges.go:210`, `bs/services/changes.go:98`). | Booking membentang berhari-hari, atau webhook gagal terus dan uang tidak tercatat. | Batalkan semua tagihan jadwal saat jadwal berubah. |
| 3 | HIGH | Tiket event, tambah jam, add-on, paket jam (gateway asli) | ✔ UI selalu mengirim `qris`/`va`/`balance`, sedangkan gateway asli tidak menerima pilihan metode (`bs/services/bookings.go:488`, `fe/app/(site)/my-bookings/ExtendModal.tsx:21`). | Empat alur berbayar akan mati saat go-live; tidak terlihat di mode dummy. | Ambil daftar metode dari backend; kirim kosong kalau daftarnya kosong. |
| 4 | HIGH | Tambah jam pakai saldo | Tidak ada cek bentrok sebelum menagih; kalau bentrok tagihan menjadi REFUNDED, tetapi UI menampilkan sukses (`ExtendModal.tsx:42`). | Customer mengira jamnya bertambah dan tetap datang. | Cek slot sebelum menagih; sukses hanya kalau status PAID. |
| 5 | HIGH | Modal tambah jam | Harga, pajak, dan biaya kartu tidak tampil sebelum "Tambah & bayar", juga tidak di dialog PIN (`ExtendModal.tsx:55`). | Membayar tanpa tahu jumlahnya. | Endpoint quote dan rincian di modal. |
| 6 | HIGH | Gateway: `/inbox`, `/communities`, `/my-communities` | ✔ Prefix ini tidak ada di `isPrivate` (`services/api-gateway/main.go:414`), jadi sesi tidak diperiksa. | Setelah logout, ganti password, atau dinonaktifkan, token lama masih bisa membaca grup dan (kalau leader) menyetujui anggota sampai kedaluwarsa. | Masukkan ke `isPrivate` dan tambah test gateway. |
| 7 | HIGH | Hapus akun, `GET /history/account` | ✔ Trigger riwayat menyimpan nilai lama nama, email, telepon saat akun dianonimkan, dan tabelnya tidak bisa diubah (`auth/db/schema.sql:539`). | Data pribadi akun "terhapus" tetap tersimpan dan terbaca admin. | Catat hanya "berubah" untuk kolom pribadi; bersihkan baris lama lewat migrasi. |
| 8 | HIGH | `/community/[slug]` | ✔ Link grup WhatsApp/Discord/Slack dikirim ke siapa pun tanpa login (`auth/repository/community.go`). | Persetujuan anggota bisa dilewati. | Kirim link hanya ke anggota APPROVED. |
| 9 | HIGH | Hapus/nonaktifkan host event atau experience | Tanggungan hanya menghitung booking space dan payout (`bs/repository/payouts.go:145`); tiket tetap dijual (`tickets.go:67`). | Pembeli membayar acara yang penyelenggaranya sudah hilang. | Tahan penghapusan selama ada tiket berbayar mendatang; jeda listing saat nonaktif. |
| 10 | MEDIUM | Reschedule booking berdiskon | Diskon last-minute ikut terbawa ke tanggal mana pun (`bs/services/changes.go:98`). | Pemilik space rugi. | Tarik selisih diskon atau larang reschedule. |
| 11 | MEDIUM | Reschedule berbayar | Selisih harga tidak tampil sebelum submit (`RescheduleModal.tsx:25`), padahal jatahnya sekali. | Baru tahu nominal di halaman bayar. | Tampilkan selisih sebelum konfirmasi. |
| 12 | MEDIUM | Permintaan batal yang tidak dijawab | Tidak ada eskalasi waktu; booking dan payout tertahan (`bs/repository/checkin.go:78`, `owner.go:38`). | Dana pemilik tertahan tanpa batas. | Eskalasi otomatis ke admin. |
| 13 | MEDIUM | Komplain lalu pembatalan | Refund saldo hanya sekali per booking (`auth/repository/balance.go:31`). | Refund kedua hilang diam-diam. Jendelanya sempit. | ID refund per peristiwa. |
| 14 | MEDIUM | Saldo (gateway asli) | Saldo tidak bisa dipakai membayar; tarik saldo wajib KYC (`bookings.go:487`). | Uang refund tertahan bagi yang belum KYC. | Aktifkan bayar pakai saldo, atau refund ke metode asal. |
| 15 | MEDIUM | Experience, host tidak datang | Slot hanya bisa dibatalkan sebelum mulai; tidak ada komplain (`bs/repository/experiences.go:355`). | Tamu tidak punya jalur refund. | Komplain atau pembatalan admin sampai H+3. |
| 16 | MEDIUM | `POST /communities/join` | Kode undangan permanen; anggota yang dikeluarkan bisa masuk lagi (`auth/repository/community.go`, `Join`). | Orang yang dikeluarkan membaca grup lagi. | Ganti kode saat mengeluarkan anggota, atau status BANNED. |
| 17 | MEDIUM | `PUT /communities/:id/integrations` | ✔ `channel_url` mengubah link publik komunitas yang sudah disetujui tanpa moderasi. | Leader bisa mengganti link setelah lolos review. | Pisahkan link anggota dari link yang dimoderasi. |
| 18 | MEDIUM | Pendiri hapus akun | Komunitas tetap tayang tanpa pengelola (`auth/repository/deletion.go`). | Permintaan gabung tidak pernah diproses. | Wajibkan alih pendiri atau turunkan komunitas. |
| 19 | MEDIUM | Hapus akun, database lain | Chat, tiket, nama host, dan data tagihan di `inbox_db`, `space_db`, `booking_db` tetap ada. | Data pribadi tertinggal. | Anonimisasi per service; catat yang wajib disimpan untuk pajak. |
| 20 | MEDIUM | Hapus akun talent | File foto portofolio tidak dihapus dari penyimpanan publik (`auth/repository/deletion.go:45`). | Foto masih bisa dibuka lewat `/api/v1/media/`. | Hapus file bersama barisnya. |
| 21 | MEDIUM | Event/experience komunitas | Kepemimpinan hanya dicek saat simpan, tidak saat disetujui (`bs/services/experiences.go:379`). | Leader yang sudah keluar tetap mewakili komunitas. | Cek ulang saat approve; sediakan lepas dari komunitas. |
| 22 | MEDIUM | Panel komunitas, `/owner/events`, `/admin/tax` | Keluarkan anggota, jadikan leader, tolak permintaan, hapus event, dan hapus setoran pajak tanpa konfirmasi (`CommunityPanel.tsx:90`, `EventManager.tsx:185`, `TaxAdmin.tsx:174`). | Satu salah ketuk tidak bisa dibatalkan. | Pakai `ConfirmModal`. |
| 23 | MEDIUM | Form komunitas (gabung, chat, integrasi) | Form `action=` di React mengosongkan isian juga saat gagal (belum dicoba). | Pesan yang diketik hilang. | `onSubmit` dan reset hanya saat sukses. |
| 24 | MEDIUM | Bahasa ar, de, fr, ja, zh, zh-TW | 151 key belum diterjemahkan (`webCheckin`, `admin`, `errors`, `reset`, dan lain-lain). | Layar tampil campur Inggris. Bahasa Indonesia lengkap. | Terjemahkan dan tambah test kelengkapan. |
| 25 | MEDIUM | `/admin/spaces` di HP | ✔ Halaman meluber 355px di lebar 375px (kolom cari dan deretan filter). | Admin harus menggeser ke samping. | `grid-cols-1` dan `min-w-0` pada wadah. |
| 26 | MEDIUM | `/my-bookings` tiket | ✔ Link tiket event yang dibatalkan menuju 404 (`MyTickets.tsx:37`, `bs/repository/events.go:109`). | Pembeli tidak bisa melihat info acaranya. | Tampilkan halaman "dibatalkan" atau jangan beri link. |
| 27 | MEDIUM | `/community/[slug]/inbox` | ✔ Halaman memakai endpoint publik, jadi 404 untuk komunitas draf atau menunggu, termasuk dari panel leader. | Grup tidak bisa dibuka sebelum tayang. | Ambil data dari `/my-communities/:id`. |
| 28 | MEDIUM | Grup inbox saat `inbox-service` mati | ✔ Tombol Discord/Slack baru dipasang setelah thread termuat (`GroupInbox.tsx:27`). | Jalan cadangan ikut hilang. | Pasang tombol sebelum memuat thread. |
| 29 | MEDIUM | Experience | Itinerary boleh 1 titik; tidak ada lama singgah, transportasi, tingkat aktivitas, atau wizard 4 langkah (`bs/models/experience.go:31,101`). | Rute A→B tidak terjamin dan tamu kurang informasi. | Putuskan: tambah field atau ubah spesifikasi. |
| 30 | MEDIUM | Beranda dan navigasi HP | Experience tidak ada di mozaik beranda; Komunitas tidak ada di tab bar dan header di bawah 1280px. | Dua fitur sulit ditemukan. | Kartu penjelas Space/Event/Experience dan link Komunitas. |
| 31 | MEDIUM | `/owner/experiences` buat jadwal | "Sampai tanggal" tanpa hari berulang diabaikan; hanya satu jadwal dibuat (`ExperienceManager.tsx:170`). | Host mengira satu rentang terjadwal. | Tolak isian setengah. |
| 32 | LOW | Leader komunitas | Tidak ada demote. | Mencabut leader harus mengeluarkannya. | Endpoint demote khusus pendiri. |
| 33 | LOW | Panel komunitas | Gagal total kalau `booking-service` mati (`CommunityPanel.tsx:36`). | Approve ikut tidak bisa. | Muat daftar acara terpisah. |
| 34 | LOW | Kabar permintaan gabung | Hilang kalau RabbitMQ mati saat dikirim; webhook tidak diulang kalau gagal. | Leader hanya tahu dari panel. | Outbox dan status kirim. |
| 35 | LOW | `KYC_AUTO_VERIFY` | `true` diterima saat production (`services/auth-service/cmd/main.go:180`). | Salah setel meloloskan semua orang. | Tolak start di production. |
| 36 | LOW | Draf event | Event tidak punya status DRAFT. | Mitra belum KYC tidak bisa menyimpan draf. | Tambah DRAFT atau catat sebagai sengaja. |
| 37 | LOW | Booking kedaluwarsa | Yang tanpa voucher/saldo tidak disapu (`bs/services/refunds.go:45`). | "Menunggu pembayaran" menempel. | Sweeper umum. |
| 38 | LOW | Batal dan reschedule | Tanpa PIN (`bs/handlers/bookings.go:63`). | Sesi yang ditinggal bisa membatalkan. | Putuskan apakah wajib PIN. |
| 39 | LOW | `/my-bookings` | "Belum ada booking" tampil walau ada tiket (`MyBookings.tsx:86`). | Membingungkan. | Cek ketiga daftar. |
| 40 | LOW | Beli tiket/paket sebagai tamu | Link login tanpa `next` (`TicketBox.tsx:105`, `PackageBox.tsx:106`). | Tidak kembali ke halaman asal. | Tambahkan `next`. |
| 41 | LOW | Kartu booking experience | "Memuat" tetap tampil bersama error (`BookingCard.tsx:57`). | Terlihat macet. | Reset state dan tombol coba lagi. |
| 42 | LOW | Form space dan admin | Beberapa pesan validasi backend belum ada di `errorText.ts`. | Muncul dalam bahasa Indonesia di bahasa lain. | Tambah ke `BACKEND_RULES`. |
| 43 | LOW | Target sentuh | ✔ Titik banner 24px, link tabel admin 29px, tombol 34–36px; di bawah 44px. | Sulit diketuk di HP. | Perbesar area sentuh. |
| 44 | LOW | `/admin/highlights`, `/owner/experiences` | Hapus tile tanpa konfirmasi; simpan tanpa pesan sukses. | Ragu atau salah hapus. | Konfirmasi dan toast. |
| 45 | LOW | Tamu di `/community`, `/talent` | ✔ Tombol buat komunitas dan daftar talent membawa tamu ke halaman 403. | Terasa seperti error. | Arahkan ke login dengan `next`. |
| 46 | LOW | `cms` dependensi | ✔ `npm audit`: DOMPurify (high) lewat editor Payload, esbuild (moderate) lewat drizzle-kit. Go dan frontend bersih. | Risiko terbatas pada admin CMS. | Perbarui Payload saat tersedia; `npm audit fix` diuji dulu. |

## Yang Sudah Baik

- Double booking dijaga constraint database; harga, voucher, add-on, pajak, dan biaya dihitung server.
- Webhook pembayaran memeriksa tanda tangan, nominal, dan aman kalau datang ganda (untuk booking).
- Kuota tiket diambil atomik; QR sekali per hari; saldo tidak bisa minus.
- Foto KTP terenkripsi, di volume privat, aksesnya dicatat.
- `/internal/*` tidak bisa diakses dari luar; halaman admin menjawab 404 untuk yang tidak berhak.
- Tidak ada gambar rusak atau error JavaScript pada 242 kunjungan.
- Temuan laporan 27 Desember yang besar sudah diperbaiki (rate limit, lanjutkan bayar, muat lagi, lupa password, payout di ringkasan).

# Product Backlog — Perbaikan Audit Usability LockinSpace

Dokumen ini merupakan daftar tugas (*backlog*) terstruktur berdasarkan **Laporan Audit Usability LockinSpace** (`c8a05c6`), diurutkan dari **paling penting (P0)** hingga **kurang penting (P3)** serta dikelompokkan per kategori.

> **Referensi Quick Wins (Cepat & Berdampak):** Lihat item dengan label ⚡ **Quick Win**.

---

## P0 — Kritis & Blocker (Wajib Segera Dikerjakan)
Masalah teknis yang menyebabkan fungsi inti gagal, berpotensi memicu error 500 saat trafik naik, atau menghambat transaksi customer.

### Infrastruktur & Stabilitas
- [x] **[BUG-01] Perbaiki Rate Limiter di API Gateway**
  - **Role:** Semua | **Area:** `services/api-gateway/main.go` (`limiter`)
  - **Masalah:** Batas 300 req/menit dihitung dari IP koneksi langsung sehingga semua request SSR berbagi 1 kuota (menyebabkan halaman kosong & error 500 saat ramai). Di belakang CDN, batas login 10 req/menit juga terbagi ke semua pengunjung.
  - **Solusi:** Gunakan IP pengunjung asli jika berada di belakang *trusted proxy*, dan bebaskan request internal dari frontend SSR menggunakan *internal token*.

### Alur Transaksi & Keuangan
- [x] **[BUG-02] Tambahkan Tombol & Endpoint "Lanjutkan Pembayaran"**
  - **Role:** Customer | **Area:** `/my-bookings`, `BookingCard.tsx`
  - **Masalah:** Booking berstatus *Menunggu pembayaran* tidak punya tombol bayar karena link pembayaran hanya dikirim sekali saat dibuat. Jika tab tertutup, customer terpaksa menunggu 15 menit hingga slot lepas.
  - **Solusi:** Buat endpoint untuk mengambil ulang link pembayaran yang masih aktif dan tampilkan tombol **"Lanjutkan pembayaran"** pada kartu booking.

- [x] **[BUG-03] Selaraskan Perhitungan Owner di Analitik & Keuangan**
  - **Role:** Spaceowner | **Area:** `/owner/analytics` & `/owner/finance`
  - **Masalah:** Analitik menghitung berdasarkan pemilik saat transaksi, sedangkan Keuangan menghitung berdasarkan pemilik space saat ini (terjadi selisih data jika space berpindah kepemilikan).
  - **Solusi:** Standarkan query kedua modul menggunakan `owner_id` yang konsisten.

---

## P1 — Tinggi (Fitur Inti & Operasional Penting)
Fitur penting yang belum ada atau celah kontrol operasional untuk Customer, Spaceowner, dan Admin.

### Autentikasi & Katalog
- [x] **[UX-01] Implementasi Fitur "Lupa Password"**
  - **Role:** Semua | **Area:** `/auth`, `/admin/login` (Backend & Frontend)
  - **Masalah:** Belum ada alur reset password jika pengguna lupa kata sandi.
  - **Solusi:** Buat alur reset password via link email sekali pakai yang memiliki batas waktu kedaluwarsa.

- [x] **[BUG-04] ⚡ Quick Win — Tambahkan Pagination / "Muat Lagi" di Explore**
  - **Role:** Customer, Spaceowner | **Area:** `/explore`, `ExploreClient.tsx`
  - **Masalah:** Backend mengirim 24 space per halaman, namun frontend belum memiliki tombol untuk memuat halaman berikutnya (space ke-25 dst tidak akan terlihat).
  - **Solusi:** Tambahkan tombol **"Muat lagi"** dan tampilkan total jumlah space dari backend (`page` param sudah didukung backend).

### Manajemen Space & Admin
- [x] **[UX-02] Fitur Jeda / Nonaktifkan Space Sementara oleh Owner**
  - **Role:** Spaceowner | **Area:** `/owner/spaces`
  - **Masalah:** Owner tidak bisa menonaktifkan space-nya sendiri secara keseluruhan (hanya bisa mematikan room satu per satu).
  - **Solusi:** Tambahkan tombol jeda/aktifkan space yang terpisah dari status persetujuan admin.

- [x] **[UX-03] ⚡ Quick Win — Tampilkan Payout Menunggu di Ringkasan Admin**
  - **Role:** Admin | **Area:** `/admin` (`Overview.tsx`)
  - **Masalah:** Bagian *"Perlu tindakan"* tidak menampilkan payout yang masih berstatus `PENDING`.
  - **Solusi:** Ambil data `/admin/payouts`, hitung yang berstatus `PENDING`, lalu tampilkan baris ringkasannya di dashboard.

- [x] **[UX-04] ⚡ Quick Win — Dialog Konfirmasi "Turunkan" Space (Admin)**
  - **Role:** Admin | **Area:** `/admin/spaces` (`SpacesAdmin.tsx`)
  - **Masalah:** Tombol *"Turunkan"* langsung menyembunyikan space tanpa konfirmasi.
  - **Solusi:** Gunakan komponen `Modal` yang sudah ada untuk meminta konfirmasi beserta alasan yang akan dikirim ke owner.

---

## P2 — Sedang (Pengalaman Pengguna & Pengaman Aksi Berisiko)
Perbaikan keamanan UX untuk mencegah salah klik serta peningkatan kenyamanan di perangkat mobile (390px).

### Konfirmasi Aksi Berisiko
- [x] **[UX-05] ⚡ Quick Win — Dialog Konfirmasi Permintaan Pembatalan**
  - **Role:** Semua | **Area:** `CancelResponse.tsx`
  - **Masalah:** Aksi setuju/tolak pembatalan langsung diproses tanpa peringatan nominal refund.
  - **Solusi:** Tampilkan `Modal` konfirmasi yang mencantumkan nominal refund dengan jelas.

- [x] **[UX-06] ⚡ Quick Win — Dialog Konfirmasi Hapus Rekening Bank**
  - **Role:** Spaceowner | **Area:** `BankAccounts.tsx`
  - **Masalah:** Tombol `X` langsung melepas rekening payout tanpa konfirmasi.
  - **Solusi:** Bungkus aksi dengan `Modal` konfirmasi sebelum menghapus.

### Operasional & Navigasi Data
- [x] **[UX-07] Pencarian, Filter Status, & Pagination di Daftar Space Admin**
  - **Role:** Admin | **Area:** `/admin/spaces`
  - **Masalah:** Tidak ada pencarian/filter, dan daftar berhenti di 200 item tanpa pemberitahuan.
  - **Solusi:** Tambahkan search bar, filter status, dan kontrol pagination.

- [x] **[UX-08] Peringatan Unsaved Changes di Form Space Baru**
  - **Role:** Spaceowner | **Area:** `/owner/spaces/new`
  - **Masalah:** Tidak ada peringatan saat user tidak sengaja meninggalkan form panjang yang belum disimpan.
  - **Solusi:** Gunakan kembali mekanisme peringatan perubahan belum disimpan yang sudah ada di editor blog.

### Optimasi Tampilan Mobile (390px)
- [x] **[UX-09] Rapikan Tata Letak Detail Space di HP**
  - **Role:** Customer | **Area:** `/spaces/[slug]`
  - **Masalah:** Video dan 5 foto memenuhi layar pertama sehingga nama dan harga space baru terlihat setelah di-scroll.
  - **Solusi:** Ubah menjadi galeri geser (*carousel*) dan letakkan nama serta harga di area atas (*above the fold*).

- [x] **[UX-10] Sederhanakan Tombol Aksi pada Kartu Booking di HP**
  - **Role:** Customer | **Area:** `/my-bookings`
  - **Masalah:** Satu kartu bisa menampilkan hingga 8 tombol yang terlihat setara dan penuh.
  - **Solusi:** Tampilkan tombol utama saja (QR & Pesan), lalu masukkan aksi sekunder ke dalam menu dropdown **"Lainnya"**.

- [x] **[UX-11] Perbaiki Crop Teks Banner Beranda di HP**
  - **Role:** Customer | **Area:** Beranda (`/`)
  - **Masalah:** Teks di sisi kiri banner terpotong pada layar mobile.
  - **Solusi:** Gunakan gambar khusus mobile atau pisahkan teks ke luar gambar (sebagai elemen HTML).

---

## P3 — Rendah (Polish & SEO)
Penyempurnaan minor dan fondasi mesin pencari yang bisa dikerjakan setelah item P0–P2 selesai.

- [x] **[UX-12] Redirect User yang Sudah Login dari `/auth`**
  - **Role:** Semua | **Area:** `/auth`
  - **Masalah:** User yang masih memiliki sesi aktif tetap melihat form login jika membuka `/auth`.
  - **Solusi:** Otomatis alihkan (*redirect*) ke `/explore` atau halaman tujuan sebelumnya.

- [x] **[UX-13] Tambahkan Tombol CTA di Dashboard Spaceowner Kosong**
  - **Role:** Spaceowner | **Area:** `/owner/dashboard`
  - **Masalah:** Teks mengarahkan owner membuka menu *"Spaces saya"*, tanpa tombol langsung.
  - **Solusi:** Tambahkan tombol **"Daftarkan space"** menuju `/owner/spaces/new`.

- [x] **[SEO-01] Tambahkan `sitemap.xml` dan `robots.txt`**
  - **Role:** Semua | **Area:** Root / Metadata Next.js
  - **Masalah:** Belum ada file sitemap dan robots untuk indexing mesin pencari.
  - **Solusi:** Generate keduanya secara otomatis, pastikan seluruh route `/admin/*` dikecualikan dari indexing.

---

## Rekomendasi Urutan Sprint
1. **Sprint 1 (Stabilitas & Transaksi):** `BUG-01` → `BUG-02` → `BUG-03` → `BUG-04`
2. **Sprint 2 (Aksi Cepat & Fitur Inti):** `UX-03` → `UX-04` → `UX-05` → `UX-06` → `UX-01` → `UX-02`
3. **Sprint 3 (Admin & Mobile Polish):** `UX-07` → `UX-08` → `UX-09` → `UX-10` → `UX-11`
4. **Sprint 4 (Finishing & SEO):** `UX-12` → `UX-13` → `SEO-01`
---

# Backlog Keamanan, Flow & Improvement (ditambahkan 2026-12-29)

Legenda: `[ ]` belum dikerjakan, `[x]` selesai dan test lulus, `[!]` gagal/terblokir. Catatan *"Usulan"* adalah nilai default yang belum dikonfirmasi.

## P0 — Fondasi & Kebocoran

- [x] **[SEC-01] Tutup kebocoran `except_booking` di availability**
  - **Area:** `booking-service` (`GET /api/v1/spaces/:id/availability`)
  - **Selesai jika:** `except_booking` hanya berlaku untuk pemilik booking tersebut; tamu atau user lain tidak bisa membaca jam booking atau jadwal space yang di-pause.
- [x] **[SEC-02] Lengkapi template env per negara**
  - **Area:** `.env.example.id`, `.au`, `.jp`
  - **Selesai jika:** `BIND_ADDRESS` dan `SSR_TOKEN` ada dan `TestTemplateEnvPerNegara` lulus.
- [x] **[SEC-03] Test kepemilikan yang belum ada**
  - **Selesai jika:** ada test "user lain ditolak" untuk edit, pause, lokasi, media, dan jam operasional space, lanjutkan pembayaran, serta daftar payout dan pembatalan.
- [x] **[OPS-01] CI GitHub Actions + update dependency otomatis**
  - **Selesai jika:** setiap push/PR menjalankan test Go semua service, type check dan test frontend, `govulncheck`, dan `npm audit`. Lint frontend punya konfigurasi ESLint.
  - **Usulan:** Dependabot membuat PR; versi patch/minor boleh auto-merge kalau CI hijau, versi major ditinjau manual.

## P1 — Autentikasi & Sesi

- [x] **[AUTH-01] OTP lewat email dan WhatsApp**
  - **Selesai jika:** reset password memakai kode OTP; user bisa masuk tanpa password dengan OTP; login berpassword dari browser yang belum dikenali meminta OTP, dan browser yang lolos diingat.
  - **Tambahan 2026-12-30:** login tanpa password dan pengiriman lewat email atau WhatsApp API.
  - **Usulan:** browser diingat 30 hari; OTP berlaku 5 menit; maksimal 5 percobaan. Admin tetap wajib password.
- [x] **[AUTH-02] Kunci login setelah gagal berulang**
  - **Selesai jika:** akun terkunci sementara setelah beberapa kali gagal, dengan pesan yang jelas; hitungan tetap ada setelah restart (lihat OPS-02).
  - **Keputusan 2026-12-29:** hanya password salah yang dihitung. 5 kali gagal, terkunci 15 menit.
- [x] **[AUTH-03] Auto logout admin saat idle**
  - **Selesai jika:** sesi admin tanpa aktivitas berakhir di server, dengan peringatan sebelum logout. Polling `SingleDevice` tidak dihitung aktivitas.
  - **Keputusan 2026-12-29:** hanya admin, 15 menit. Customer dan spaceowner tidak diubah.
- **[AUTH-04] Batas waktu sesi admin — dibatalkan (2026-12-29):** sesi admin tidak dibatasi durasinya.
- [x] **[AUTH-05] Pemulihan superadmin lewat `.env`**
  - **Selesai jika:** mengisi password baru di `.env`, menyalakan flag reset, lalu restart auth-service akan mengganti password superadmin, mengaktifkan akunnya, dan mencabut sesi lama.
  - **Catatan:** pakai flag (mis. `SUPERADMIN_RESET=true`) supaya password tidak tertimpa di setiap restart; pemakaiannya dicatat di log. Tidak membuat superadmin kedua.
- [x] **[AUTH-06] Email peringatan saat admin login**
  - **Selesai jika:** pemilik akun mendapat email berisi waktu, IP, dan browser.

## P1 — Transaksi

- [x] **[PAY-01] PIN wajib untuk konfirmasi pembayaran (customer & spaceowner)**
  - **Selesai jika:** user wajib membuat PIN 6 digit; PIN diminta sebelum pembayaran (customer) dan payout/ubah rekening (spaceowner). PIN disimpan sebagai hash, ditolak kalau mudah ditebak, terkunci setelah gagal berulang, dan bisa direset lewat OTP. Berlaku juga untuk akun Google/Apple.

- [x] **[PAY-03] Metode Pembayaran: QRIS, Virtual Account, Kartu Kredit (simulasi)**
  - **Role:** Customer | **Area:** `booking-service`, `payment-mock-service`
  - **Selesai jika:** customer memilih metode sebelum membayar; kartu kredit kena biaya 2% yang tidak ikut dikembalikan; pembatalan booking kartu kredit dikembalikan ke kartu (bukan ke saldo, jadi tanpa KYC).
  - **Catatan:** baru di pembayaran simulasi (`PAYMENT_PROVIDER=dummy`). Midtrans/Xendit/Stripe perlu akun sandbox untuk menyambungkan biaya dan refund kartu.

- [x] **[PAY-04] Deposit Saldo lewat Virtual Account dan Bayar Pakai Saldo (uang elektronik)**
  - **Role:** Customer | **Area:** `/my-balance`, `auth-service`, `booking-service`
  - **Selesai jika:** deposit lewat VA menambah saldo tepat satu kali; booking bisa dibayar pakai saldo dengan PIN; batas saldo Rp2.000.000 tanpa KYC dan Rp20.000.000 dengan KYC (konstanta di `auth-service/internal/models/wallet.go`, perlu dicek legal); refund tidak pernah ditolak oleh batas.
  - **Nanti:** saldo juga bisa dipakai membayar ke partner.
  - **Catatan:** dompet dikelola `auth-service` (saldo ada di `auth_db`, bukan di `booking-service`). Deposit dan bayar pakai saldo hanya di pembayaran simulasi. Penarikan: minimum Rp50.000 / A$10 / ¥1.000, tanpa biaya, wajib KYC dan PIN.

- [ ] **[PAY-05] Sambungkan Metode Pembayaran ke Gateway Asli (dikerjakan menjelang go-live)**
  - **Role:** Admin | **Area:** `booking-service`, `auth-service`
  - **Masalah:** pilihan metode, biaya kartu 2%, refund ke kartu, deposit Virtual Account, dan bayar pakai saldo baru jalan di `PAYMENT_PROVIDER=dummy`.
  - **Selesai jika:** diuji di sandbox gateway yang dipilih; izin uang elektronik dan batas saldo sudah dicek legal; pembayaran VA yang datang setelah masa berlaku dikembalikan ke customer (simulasi hanya menolaknya, karena tidak ada uang sungguhan).
  - **Sudah:** tagihan deposit berlaku 24 jam, dan batas waktu bayar booking ditegakkan di webhook (toleransi 5 menit).

- [x] **[PAY-02] Penarikan Saldo (Withdraw) Customer ke Bank Pribadi**
  - **Role:** Customer, Admin | **Area:** `/my-balance`, `/admin/payouts`, `booking-service`
  - **Masalah:** Saldo customer (mis. dari refund) belum bisa ditarik ke rekening bank pribadi.
  - **Selesai jika:**
    - Customer bisa menambah/memilih rekening bank pribadi dan mengajukan penarikan saldo (dengan batas minimum & transparansi biaya admin jika ada).
    - Wajib verifikasi PIN 6 digit (`PAY-01`) saat ubah rekening dan ajukan penarikan.
    - Pemotongan saldo menggunakan transaksi atomik di DB (anti double-withdraw saat request paralel).
    - Request penarikan muncul di antrean admin (`/admin/payouts`) dan tercatat di change history (`HIST-01`).

## P1 — Riwayat & Data

- [x] **[HIST-01] Change history untuk admin, spaceowner, dan customer**
  - **Selesai jika:** perubahan penting tercatat (siapa, apa, sebelum → sesudah, kapan) dan tampil sebagai **list/tabel, bukan card**. Admin melihat semua aksi (nonaktifkan user, role, KYC, payout, komisi, moderasi space); spaceowner dan customer hanya riwayat miliknya.
  - **Catatan:** data sensitif (password, PIN, nomor dokumen) tidak ikut tercatat; riwayat tidak bisa diedit atau dihapus lewat aplikasi.
- [x] **[HIST-02] Pagination riwayat booking customer & data spaceowner**
  - **Selesai jika:** backend dan frontend memakai pagination untuk booking history, daftar space, keuangan, dan payout.
- [x] **[HIST-03] Retensi dan arsip data**
  - **Selesai jika:** data lama dipindahkan ke arsip (bukan dihapus) setelah batas retensi, dan tetap bisa diambil admin.
  - **Usulan:** tampil aktif 3 tahun, arsip sesudahnya. **Perlu dicek ke akuntan/legal:** catatan transaksi di Indonesia umumnya wajib disimpan 10 tahun (UU KUP), jadi penghapusan permanen setelah 5 tahun bisa melanggar.
  - **Dikerjakan:** arsip ditandai di tempat (`archived_at`), bukan dipindah tabel, karena saldo payout dan laporan pajak dihitung dari baris yang sama. Berlaku untuk booking dan payout, default 3 tahun (`ARCHIVE_AFTER_YEARS`), tidak ada yang dihapus. Admin mengambilnya lewat `GET /api/v1/admin/archive` (belum ada halaman UI). Masa retensi tetap perlu dicek akuntan/legal.

## P2 — Infrastruktur

- [x] **[OPS-02] Redis di Docker**
  - **Selesai jika:** service `redis` ada di `docker-compose.yml` (URL dan password dari `.env`), dipakai untuk rate limit, kunci login, dan sesi idle.
- [x] **[OPS-03] Backup database terjadwal**
  - **Selesai jika:** ada backup otomatis ketiga database dan langkah restore yang sudah diuji.
  - **Dikerjakan:** service `db-backup` di compose (tiap 24 jam, simpan 30 hari, folder `./backups`), `make backup` dan `make restore`. Restore sudah diuji. Salinan ke luar server belum diatur.

## Urutan yang Disarankan
1. `SEC-02` → `OPS-01` → `SEC-01` → `SEC-03`
2. `OPS-02` → `AUTH-02` → `AUTH-03` → `AUTH-05`
3. `AUTH-01` → `PAY-01` → `AUTH-06`
4. `HIST-01` → `HIST-02` → `HIST-03` → `OPS-03`


# Backlog Improvement Tambahan (Customer, Owner, Performa & DevOps)

## P1 — Tinggi (Customer & Booking)
- [x] **[IMP-01] Notifikasi Proaktif (Pengingat Jadwal & Batas Bayar)**
  - **Selesai jika:** pengingat otomatis H-1 dan 1 jam sebelum jadwal, serta peringatan 5 menit sebelum batas waktu bayar 15 menit habis terkirim ke customer.
- [x] **[IMP-02] Transparansi Reschedule Mandiri**
  - **Selesai jika:** sisa kuota `reschedule_count` dan tanggal `original_start_at` tampil jelas di kartu booking customer (`/my-bookings`).
- [x] **[IMP-03] Kalender Ketersediaan Real-time**
  - **Selesai jika:** halaman detail space menampilkan grid/kalender visual slot jam yang sudah terisi sehingga customer tidak perlu *trial-and-error*.

## P2 — Sedang (Operasional Owner & Admin)
- [x] **[IMP-04] Kalender Blokir Manual (*Blackout Dates*)**
  - **Selesai jika:** owner bisa memblokir tanggal/jam tertentu secara manual (perawatan studio / sewa offline) tanpa memengaruhi booking yang sudah terkonfirmasi.
- [x] **[IMP-05] Export Laporan Keuangan (CSV/PDF)**
  - **Selesai jika:** owner dan admin bisa mengunduh laporan bulanan di `/owner/finance` dan `/admin/payouts`.
  - **Dikerjakan:** CSV/PDF di `/owner/finance` (sudah ada), ditambah CSV payout bulanan di `/admin/payouts`.

## P2 — Sedang (Performa, SEO & Arsitektur)
- [x] **[PERF-01] Caching Katalog `/explore`**
  - **Selesai jika:** kategori, banner, dan daftar halaman pertama `/explore` ter-cache (via Redis dari `OPS-02`) dengan invalidasi saat ada perubahan data.
- [x] **[SEO-02] Optimasi Gambar & Dynamic Metadata SEO**
  - **Selesai jika:** foto space menggunakan format ringan (WebP / Next `<Image>`) dan setiap halaman detail space memiliki dynamic `og:image`, judul, dan deskripsi untuk preview share link.
  - **Dikerjakan:** `og:image`, judul, deskripsi per space; foto space baru diubah ke WebP (maks. 2048 px) di browser sebelum diunggah. Foto yang sudah ada tidak dikonversi.
- [x] **[OPS-04] Health Check `/health` & Alerting Log Error**
  - **Selesai jika:** keempat service memiliki endpoint `/health` dan ada alert otomatis (Discord/Telegram webhook) saat log `ERROR` muncul berulang di `logs/*.log`.

## Roadmap Fase 2
- [x] **TALENT-01..07** Jasa & talent: profil, portofolio, paket, job, chat, moderasi (Fase 3).
- [x] **TALENT-08** Badge Verified berbayar 1 tahun, tarif diatur admin.
- [x] **TALENT-09** Ulasan customer, poin, dan badge Top Talent (20% tertinggi).
- [x] **TALENT-10** Badge Certified Talent: sertifikat dikirim talent, disetujui admin.
- [x] **TALENT-11** Data contoh talent (termasuk akun customer), moderasi ulasan, pengingat badge Verified.
- [x] **TALENT-12** Data talent di Privacy, FAQ, dan Pusat Bantuan.
- [x] **PAY-06** Dana sewa otomatis cair 3 hari setelah check-in; penarikan ke bank langsung terkirim (simulasi, `PAYOUT_AUTO_TRANSFER`).
- [x] **PAY-07** Komplain setelah check-in dengan foto dan video, tawar-menawar nominal, persetujuan admin.
- [x] **SEC-09** Customer/spaceowner logout 1 hari setelah login; "Ingat saya" 30 hari (`SESSION_REMEMBER_TTL`).
- [x] **UI-01** Teks panjang tidak keluar kotak (badge, cookie banner, menu bawah); pesan sesi dipendekkan.
- [x] **EVENT-02** WordPress diganti Payload (`cms/`) untuk blog dan event, dengan nama space, kota, foto, dan video YouTube. Production: `cms_db` ikut backup; volume `cmsmedia` (gambar) perlu dibackup terpisah.
- [x] **EVENT-01** `/events` dari WordPress (sematan, pagination 12, event lewat disembunyikan, filter tanggal), Contact Us di CMS bawaan, dan blog ikut menampilkan tulisan WordPress. Rincian: `docs/roadmap/FASE-2-EVENTS.md`.
  - Production: WordPress perlu database, backup, dan pembaruan keamanan sendiri.

## P3 — Rendah (Software Factory / Claude Code)
- [x] **[DEV-01] E2E Smoke Test Otomatis (Playwright)**
  - **Selesai jika:** ada 1 alur kritis otomatis (*Login → Explore → Book → Resume Payment → Check-in QR*) yang bisa dijalankan di CI (`OPS-01`).
- [x] **[DEV-02] Git Worktree / Branch Otomatis di `/ship-backlog`**
  - **Selesai jika:** command `/ship-backlog` otomatis membuat branch baru sebelum menulis kode sehingga branch `main` selalu bersih.
- [x] **[GEO-01] Malaysia, Singapura, Bahasa Melayu, dan 繁體中文**
  - **Selesai jika:** MY (MYR, MyKad) dan SG (SGD, NRIC/FIN) bisa dipakai bertransaksi, dan website tampil penuh dalam Bahasa Melayu serta Traditional Chinese.
  - **Perlu dicek sebelum go-live:** tarif pajak (SST 8%, GST 9%), biaya admin, batas saldo e-money per negara, tier komisi, dan terjemahan oleh penutur asli. PDF struk untuk dua bahasa baru masih Inggris.
- [x] **[PWA-01] Website Bisa Dipasang sebagai Aplikasi (PWA) dengan Navigasi Ponsel**
  - **Selesai jika:** ada manifest, ikon, service worker yang tidak menyimpan data akun, halaman `/offline`, tab bar ponsel, dan alamat khusus ponsel `/m/...`.
  - **Dikerjakan:** service worker hanya menyimpan aset statis publik dan `/offline`; semua halaman dan API selalu dari jaringan. Ponsel dialihkan ke `/m/...` (halaman yang sama, navigasi berbeda); tablet, desktop, dan bot tetap di alamat web.
  - **Perlu dicek sebelum go-live:** pasang di iPhone dan Android sungguhan lewat HTTPS (di luar `localhost`, service worker tidak jalan tanpa HTTPS).
- [x] **[PROMO-01] Halaman Promo, Voucher Tersimpan, dan Syarat Voucher** (Fase 1 roadmap)
  - **Selesai jika:** voucher publik tampil di `/promo` dengan halaman detail, bisa disimpan dan dipakai saat booking, punya syarat hari/jam/room/durasi, dan kodenya bisa dibuat otomatis.
  - **Belum:** paket bundling; cache Redis untuk daftar promo; voucher tidak bisa dipasang ke tagihan yang sudah dibuat.


# Backlog Upscale & Skala Bisnis (Revenue, B2B & Otomasi)

## P1 — Tinggi (Mesin Revenue Utama)
- [x] **[UPS-01] Dynamic Pricing (Peak, Off-Peak & Last-Minute)**
  - **Role:** Space Owner, Customer | **Area:** `/owner/spaces`, `/spaces/[slug]`, `space-service`, `booking-service`
  - **Selesai jika:**
    - Owner bisa mengatur harga per hari (weekday/weekend) dan jam (peak/off-peak), serta diskon last-minute (H-0/H-1).
    - Hanya satu potongan per booking: voucher dan last-minute tidak ditumpuk, dipakai yang lebih besar.
    - Reschedule ke jadwal lebih mahal wajib membayar selisih; ke yang lebih murah, selisih tidak dikembalikan.
    - Harga di halaman detail dan checkout selalu sama dengan validasi backend.
- [x] **[UPS-02] Paket Membership / Credit Pack**
  - **Role:** Customer, Space Owner, Admin | **Area:** `/my-balance`, `/owner/spaces`, `booking-service`, `payment-mock-service`
  - **Selesai jika:**
    - Customer bisa membeli paket jam; jam terpotong atomik saat checkout, dan masa berlakunya terlihat.
    - Yang sudah dibayar tidak dikembalikan: sisa jam hangus, ditulis jelas sebelum membeli.
    - Booking bisa ditambah jam kalau slot sesudahnya kosong; di luar itu berunding langsung dengan spaceowner.

## P2 — Sedang (Loyalitas, B2B & Operasional Owner)
- [ ] **[FIN-TAX] Saldo Pajak Khusus**
  - **Role:** Admin | **Area:** `/admin`, `booking-service`
  - Pajak yang dipungut masuk ke keuangan LockinSpace sebagai titipan dan disetor LockinSpace ke pemerintah. Tidak boleh tercampur dengan komisi atau pendapatan owner.
  - **Selesai jika:**
    - Ada saldo pajak per mata uang: terkumpul (booking, add-on, selisih jadwal, paket jam) dikurangi yang dikembalikan lewat refund.
    - Pajak paket jam dihitung sekali, saat dibeli; booking yang memakai jamnya tidak dihitung lagi.
    - Admin mencatat setoran ke pemerintah (tanggal, masa pajak, jumlah, nomor bukti), dan sisa yang belum disetor terlihat.
    - Bisa diunduh per masa pajak.

- [ ] **[UPS-03] Waitlist & Notifikasi Slot Kosong (Wishlist Jadwal)**
  - **Role:** Customer | **Area:** `/spaces/[slug]`, `/my-bookings`, `booking-service`
  - **Selesai jika:**
    - Saat slot waktu penuh, customer bisa menekan *"Masuk Waitlist"* untuk tanggal/jam tersebut.
    - Jika ada booking lain yang `CANCELLED` atau di-reschedule, sistem otomatis mengirim notifikasi ke antrean waitlist teratas.
- [x] **[UPS-04] Digital Invoice & Kwitansi Otomatis (B2B Ready)**
  - **Role:** Customer, Space Owner, Admin | **Area:** `/my-bookings`, `/owner/finance`, `booking-service`
  - **Selesai jika:**
    - Setiap booking berstatus `PAID` otomatis menghasilkan *invoice* digital (PDF) lengkap dengan detail perusahaan/NPWP (opsional), rincian pajak/biaya, dan nomor transaksi resmi untuk kebutuhan *reimburse*.
- [x] **[UPS-05] Smart Split-Payment (Patungan Grup / EO)**
  - **Role:** Customer | **Area:** `/bookings/[id]/payment`, `booking-service`, `payment-mock-service`
  - **Selesai jika:**
    - Pemesan membayar penuh, lalu memakai kalkulator split bill (rata atau nominal per orang) seperti GoPay/ShopeePay.
    - Rinciannya bisa disalin atau dibagikan; pembayaran antar teman terjadi di luar aplikasi.

- [x] **[UPS-06] Status Operasional Studio (Maintenance / Perbaikan)**
  - **Role:** Space Owner, Customer | **Area:** `/owner/spaces`, `/explore`, `/spaces/[slug]`, `space-service`
  - **Selesai jika:**
    - Owner bisa mengubah status studio/ruangan (mis. *Tersedia*, *Sedang Diperbaiki / Maintenance*, *Tutup Sementara*) beserta catatan alasan dan estimasi waktu selesai.
    - Ruangan berstatus *Maintenance* otomatis tidak bisa di-booking baru selama periode tersebut dan menampilkan label status yang jelas di katalog.

## P3 — Rendah (Integrasi Lanjutan & Smart Automation)
- [ ] **[UPS-07] Impor Kalender (siap untuk sync Google)**
  - **Role:** Space Owner | **Area:** `/owner/settings`, `/owner/spaces`, `space-service`, `booking-service`
  - **Selesai jika:**
    - Owner bisa menempel alamat iCal kalendernya per ruangan, dan jadwal sibuknya memblokir slot di LockinSpace.
    - Struktur data siap untuk sync Google 2 arah di tahap berikutnya.

- [x] **[UPS-08] Kode Pintu di Bukti Booking**
  - **Role:** Space Owner, Customer | **Area:** `/owner/spaces`, `/my-bookings`, `space-service`, `booking-service`
  - **Selesai jika:**
    - Owner mengatur kunci pintunya sendiri (TTLock, Tuya, dll.) dan menulis kode/petunjuk sebagai catatan akses, tanpa integrasi API.
    - Catatan hanya tampil di bukti booking pemesan yang sudah lunas.

# Add-ons & Marketplace

Rincian dan aturan: [ROADMAP_ADDONS.md](ROADMAP_ADDONS.md). Rencana kerja: [roadmap/ADDONS.md](roadmap/ADDONS.md).

- [x] **[ADD-01] Katalog add-on owner**
  - **Selesai jika:** owner membuat item sekali lalu menautkannya ke beberapa space, dengan harga dan stok per space.
- [x] **[ADD-02] Add-on saat checkout**
  - **Selesai jika:** dibayar sekaligus dengan booking, kena komisi dan dihitung ke pendapatan bulanan owner, tidak terpotong voucher, ikut kena denda saat batal terlambat, cair ke owner bersamaan dengan uang booking, dan owner bisa membuat voucher berhadiah item gratis.
- [x] **[ADD-03] Pesan add-on dari booking, termasuk saat check-in**
  - **Selesai jika:** customer bisa memesan dan membayar sampai 30 menit sebelum sesi berakhir, dan owner melihat antrean pesanan serta bisa menolaknya dengan refund.


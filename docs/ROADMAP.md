# Roadmap Ekosistem — Promo/Deals, Komunitas/Event & Jasa/Talent

Dokumen ini merangkum rencana pengembangan fitur ekosistem **LockinSpace** untuk memperluas platform dari sekadar marketplace sewa ruangan menjadi ekosistem kreatif dan event.

> **Status:** Perencanaan / Ide (P3 Roadmap — dieksekusi bertahap setelah fondasi P0/P1 di `BACKLOGS.MD` selesai).
> **Aturan Bahasa:** Tetap mendukung `id` dan `en` saja.

---

## 1. Struktur Navigasi (Desktop & Mobile PWA)

Agar navigasi tetap bersih dan nyaman di layar mobile (`390px` / Bottom Tab Bar), maksimal gunakan **5 tab utama**:

* **Mobile Bottom Tab Bar:** `Home` | `Explore` | `Event` | `Promo` | `Booking / Profil`
* **Jasa / Talent:** Ditampilkan sebagai **sub-tab di dalam `/explore`** (`Spaces` | `Talent & EO`) atau shortcut di Home agar bottom bar tidak penuh sesak.
* **Desktop Top Navbar:** `Explore` | `Jasa / Talent` | `Event` | `Promo` | `My Bookings`

---

## 2. Fase 1 — Promo & Deals (`/promo`) — selesai

**Tujuan:** Mendorong konversi cepat untuk slot kosong dengan memanfaatkan sistem voucher/diskon di `booking-service`.

* **Yang sudah jadi:**
  * `/promo` berisi voucher publik yang masih berlaku, dengan kartu memanjang yang digeser ke samping; tanpa search dan filter.
  * Halaman detail `/promo/KODE`: gambar, kode, deskripsi, syarat, tanggal mulai dan berakhir.
  * Customer menyimpan voucher lalu memakainya saat booking; harga dihitung backend.
  * Owner dan admin mengisi gambar, deskripsi, ketentuan, dan syarat detail (beberapa jadwal hari dan jam, room, minimal jam, minimal transaksi). Kode diketik atau dibuat otomatis.
  * Formulir voucher selebar layar di desktop, satu kolom di ponsel.
* **Belum dibuat:** bundling, *last-minute deals* otomatis.
* Rincian: [`roadmap/FASE-1-PROMO.md`](roadmap/FASE-1-PROMO.md).

---

## 3. Fase 2 — Komunitas & Event (`/events`) + Contact Us via WordPress

> **Selesai** (31 Des 2026). Berbeda dari rencana di bawah: Contact Us, About Us, Privacy, dan FAQ diedit di `/admin/pages` (CMS bawaan); **Payload** (`cms/`) menggantikan WordPress untuk Event dan Blog. Rincian: [`roadmap/FASE-2-EVENTS.md`](roadmap/FASE-2-EVENTS.md).

**Tujuan:** Membuat direktori acara publik yang **ringan dan sederhana** dengan memanfaatkan **WordPress yang sudah ada** (tanpa perlu membuat tabel/CMS event baru di microservice Go).

### A. Alur Event via WordPress (Simple MVP)

* **Input oleh Admin:** Admin cukup membuat postingan event di WordPress dengan mengisi:

  * **Tanggal & jam acara**

  * **Lokasi** (nama/link space terkait jika ada)

  * **Detail acara**

  * **Foto / poster acara**

* **Pengajuan dari Space Owner:** Space owner tidak perlu input mandiri di tahap ini—cukup **menghubungi admin** (via email/kontak di footer) jika ada acara publik di tempat mereka agar dimasukkan ke kalender event.

* **Tampilan Frontend (`/events`):** Next.js menarik data event dari WordPress REST API dan menampilkannya sebagai daftar/kalender sederhana berdasarkan tanggal.

* ** Tampilan & Aturan Data Frontend (`/events`):

  - Next.js menarik data event dari WordPress REST API dan menampilkannya sebagai daftar/kalender sederhana berdasarkan tanggal.

  - Pagination: Halaman /events wajib menggunakan pagination agar tetap ringan dan rapi saat jumlah event bertambah (mis. 9–12 event per halaman).

  - Prioritas Urutan: Event yang di-pin (sticky) oleh admin selalu ditampilkan paling atas, diikuti oleh event terbaru (latest).

  - Auto-Hide Event Lama (Kedaluwarsa): Event yang tanggalnya sudah terlalu lama lewat tidak lagi ditampilkan di halaman publik (di-filter di query API / arsip WordPress atau otomatis diubah statusnya agar tidak mengotori database aktif & halaman depan).

### B. Penambahan "Contact Us" di Footer

* **Kebutuhan:** Di bagian footer website belum tersedia informasi **Contact Us**.

* **Solusi:**

  * Tambahkan halaman/bagian **Contact Us** yang tertaut di footer (memuat email resmi untuk keperluan umum maupun pengajuan event oleh space owner).

  * **Kelola via WordPress Admin:** Seluruh teks/keterangan kontak (email, jam operasional, nomor HP/WA bila ada) disimpan di **WordPress** sehingga admin bisa mengeditnya kapan saja tanpa perlu deploy ulang frontend.

## 4. Fase 3 — Jasa & Talent (`/talent`) + Model Freelance Job

**Tujuan:** Menyediakan direktori & sistem *booking request* jasa kreatif (EO, Fotografer, Videografer, Sound Engineer, MC/Moderator) yang bisa langsung dihubungkan dengan lokasi studio/space yang dipesan.

### A. Syarat & Alur Pendaftaran (Tanpa Akun Terpisah)

Karena penyedia jasa/talent **bukan Space Owner** (mereka tidak mengelola ruangan atau `checkin_code`), mereka tidak perlu membuat role/akun yang benar-benar terpisah dari awal:

1. **Gunakan Akun Customer:** Cukup login menggunakan akun `customer` yang sudah ada.

2. **Kontak Terhubung:** Menggunakan **nomor telepon** dan **email** yang sudah terdaftar & terverifikasi di akun customer.

3. **Verifikasi Identitas (KYC KTP):** Talent wajib **upload KTP** (memanfaatkan alur KYC yang sudah ada di `auth-service`) untuk validasi admin sebelum listing bisa tayang.

4. **Registrasi Talent (`/talent/register`):** Setelah KYC disetujui (atau status menunggu verifikasi), user mengisi profil talent, upload foto pribadi talent, kategori jasa, kota jangkauan, dan memposting paket jasa.

### B. Model "Freelance Job" (Paket Harga Tetap — Tanpa Nego Rumit)

Untuk menghindari negosiasi harga yang membingungkan di chat maupun kerumitan escrow di tahap awal:

* **Listing Paket Harga Tetap:** Talent memposting kartu jasa/paket dengan harga & cakupan jelas (mis. *Paket Foto Studio 2 Jam — Rp750.000*, *Sound Engineer Full Day — Rp1.200.000*), model foto, gym trainer, dsbnya.

* **Booking Request Sederhana:** Customer memilih tanggal, durasi, lokasi space (opsional terhubung ke booking studio aktif), lalu klik **Ajukan Job / Pesan**.

* **Status Job:** Talent cukup klik **Terima** atau **Tolak** (`REQUESTED` → `CONFIRMED` → `COMPLETED` / `REJECTED`).

* **Kontak Langsung & Tanpa Escrow di Awal:** Setelah job diajukan/dikonfirmasi, customer dan talent dapat langsung terhubung melalui **chat in-app**, **nomor telepon/WhatsApp**, atau **email** yang sudah terverifikasi. Pembayaran jasa di tahap awal diselesaikan langsung antara customer dan talent.

### C. Route Khusus (Frontend)

* `/talent` — Halaman direktori publik (pencarian & filter: kategori jasa, kota, rentang harga).

* `/talent/[slug]` — Halaman profil, portofolio, daftar paket harga tetap, dan tombol **Ajukan Job / Hubungi**.

* `/talent/register` — Alur registrasi talent (cek kontak email/HP → upload KTP/KYC → buat profil & paket pertama).

* `/talent/dashboard` — Dashboard khusus penyedia jasa (terpisah dari `/owner/*`):

  * Kelola profil, kategori jasa, kota layanan, dan portofolio.

  * Kelola paket jasa (*rate card* harga tetap) & status ketersediaan (`Tersedia` / `Penuh`).

  * Daftar **Job Request** masuk (Terima / Tolak / Selesai).

  * Kotak masuk / **Lead & Chat** dari calon klien.

### D. Strategi Monetisasi Bertahap

* **Tahap Awal (Gratis):** Talent bebas daftar dan posting jasa secara gratis setelah lolos verifikasi KTP (bisa dibatasi kuota wajar, mis. maks. 2–3 paket aktif per akun untuk menjaga kualitas katalog).

* **Tahap Ramai (Subscription):** Terapkan paket berlangganan bulanan bagi talent untuk membuka kuota posting lebih banyak, mendapatkan badge **Verified / Featured**, dan prioritas urutan tampil di `/talent`.

---

## 5. Urutan Eksekusi yang Disarankan

1. **Selesaikan P0 & P1 `BACKLOGS.MD`** terlebih dahulu (`SEC-03`, `OPS-01`, `OPS-02`, `AUTH-*`, `PAY-01`, dan `UX-14` PWA).
2. ~~**Eksekusi Fase 1 (`/promo`)**~~ — selesai.
3. ~~**Eksekusi Fase 2 (`/events`)**~~ — selesai.
4. **Eksekusi Fase 3 (`/talent` & `/talent/dashboard`)** — mulai dari direktori portofolio & chat tanpa escrow.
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

## 2. Fase 1 — Promo & Deals (`/promo`)

**Tujuan:** Mendorong konversi cepat untuk slot kosong dengan memanfaatkan sistem voucher/diskon yang sudah ada di `booking-service`.

* **Fitur Utama:**
  * Menampilkan daftar space yang memiliki voucher aktif, diskon paket, atau *last-minute deals* (slot kosong hari ini dengan harga miring).
  * Filter cepat: `Hari Ini`, `Diskon Terbesar`, `Bundling`.
* **Perubahan Teknis Ringan:**
  * Backend (`booking-service` / `space-service`): Endpoint atau query param filter untuk space dengan promo/voucher publik aktif.
  * Frontend: Halaman `/promo` dengan card bergaya `.glass-panel` dan badge potongan harga yang jelas.

---

## 3. Fase 2 — Komunitas & Event (`/events`)

**Tujuan:** Membuat direktori acara publik yang sedang berlangsung di space partner LockinSpace berdasarkan tanggal.

* **Fitur Utama:**
  * Pengunjung dapat memilih tanggal (mis. *"tanggal 10 Januari ada event apa saja di Jakarta?"*) dan melihat daftar workshop, seminar, atau *open mic* beserta lokasi space-nya.
  * Setiap kartu event langsung tertaut ke halaman detail space (`/spaces/[slug]`).
* **Alur Publikasi:**
  * Saat customer/EO selesai booking (atau melalui owner), terdapat opsi opsional: *"Tampilkan di Kalender Event Publik"* (judul event, deskripsi singkat, poster, jam, kategori, link pendaftaran/tiket eksternal).
  * Opsional moderasi ringan oleh admin/owner sebelum tayang publik.
* **Perubahan Teknis:**
  * Tabel baru `public_events` yang terhubung ke `booking_id` dan `space_id`.
  * Frontend: Halaman `/events` dengan date-picker/kalender horizontal dan filter kota/kategori.

---

## 4. Fase 3 — Jasa & Talent (`/talent`) + Portal Khusus Non-Spaceowner

**Tujuan:** Menyediakan direktori kreatif (EO, Fotografer, Videografer, Sound Engineer, MC/Moderator) yang bisa dikawinkan dengan lokasi studio/space yang dipesan.

### Portal Khusus Penyedia Jasa/Talent (`/talent/dashboard`)
Karena penyedia jasa/talent **bukan Space Owner** (mereka tidak punya ruangan, `checkin_code`, atau jadwal slot ruang), mereka membutuhkan **1 halaman/portal terpisah** agar UX tidak bercampur dengan `/owner/*`:

* **Role Baru (atau Flag Profil):**
  * Bisa berupa role baru `talent` (atau flag `is_talent` di `auth-service` sehingga customer biasa tetap bisa daftar jadi talent dengan 1 akun).
* **Route Khusus (Frontend):**
  * `/talent` — Halaman direktori publik (pencarian & filter: kategori jasa, kota, rentang harga).
  * `/talent/[slug]` — Halaman profil & portofolio publik (galeri karya, rate card, kota jangkauan, tombol **Chat / Hubungi**).
  * `/talent/register` — Form pendaftaran/onboarding menjadi penyedia jasa (terpisah dari `/owner/spaces/new`).
  * `/talent/dashboard` — Dashboard khusus non-spaceowner:
    * Kelola profil, kategori jasa (EO, Fotografer, dll.), & area layanan.
    * Upload portofolio & atur *rate card* (harga mulai dari).
    * Kelola status ketersediaan (`Tersedia` / `Penuh`).
    * Kotak masuk / **Lead & Chat** dari calon klien (memanfaatkan sistem chat/notifikasi di `auth-service`).
* **Pendekatan MVP (Tanpa Escrow di Awal):**
  * Tahap pertama cukup berupa **listing direktori + tombol Chat/Hubungi** untuk mempertemukan klien dengan talent.
  * Belum memerlukan sistem pembayaran/escrow terpisah atau manajemen jadwal kompleks sampai trafik dan transaksi sudah terbukti ramai.

---

## 5. Urutan Eksekusi yang Disarankan

1. **Selesaikan P0 & P1 `BACKLOGS.MD`** terlebih dahulu (`SEC-03`, `OPS-01`, `OPS-02`, `AUTH-*`, `PAY-01`, dan `UX-14` PWA).
2. **Eksekusi Fase 1 (`/promo`)** — paling cepat karena menumpang infrastruktur voucher yang ada.
3. **Eksekusi Fase 2 (`/events`)** — fitur pembeda utama yang langsung menaikkan eksposur space partner.
4. **Eksekusi Fase 3 (`/talent` & `/talent/dashboard`)** — mulai dari direktori portofolio & chat tanpa escrow.
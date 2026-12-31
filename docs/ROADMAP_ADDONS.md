# Rancangan Fitur Add-ons & In-Booking Marketplace (LockinSpace)

Dokumen ini berisi spesifikasi fungsional dan rencana teknis untuk fitur **Add-ons & Marketplace** di **LockinSpace**. Fitur ini memungkinkan Space Owner menjual atau menyewakan item tambahan (alat musik, makanan/minuman seperti paket McD/kopi, perlengkapan *bowling/billiard*, lighting, proyektor, dll.) baik **saat checkout booking** maupun **setelah booking lewat halaman `/my-bookings`**.

> **Status:** Perencanaan / Siap Eksekusi (Prioritas Tinggi untuk meningkatkan *Average Order Value* / AOV)
> **Tech Stack:** Next.js (App Router), Golang (`space-service`, `booking-service`), PostgreSQL

---

## 1. Konsep & Nilai Bisnis

* **Bukan Hanya Studio Kreatif:** Space bisa berupa studio musik/podcast, ruang meeting, hingga tempat main seperti **bowling** atau **billiard**.
* **Katalog Reusable (Buat Sekali, Pakai di Banyak Space):** Space Owner membuat master item add-on satu kali (mis. *"Stick Billiard Carbon"*, *"Paket Snack & Minum"*, *"Sewa Gitar Elektrik"*), lalu cukup mencentang item mana saja yang tersedia untuk setiap space miliknya.
* **Dua Titik Pembelian (Dual Entry Point):**
  1. **Saat Checkout Booking:** Ditawarkan langsung sebelum pembayaran agar **total booking + add-ons disatukan dalam 1 transaksi**.
  2. **Di Halaman `/my-bookings` (Pasca-Booking):** Muncul sebagai **mini-marketplace** bagi customer yang sudah booking (mis. mau pesan makanan/minuman tambahan atau sewa alat mendadak sebelum/saat hari-H).
* **Fleksibilitas Pembayaran:** Mendukung **pembayaran terpadu via LockinSpace** maupun **abaikan/bayar langsung di lokasi (*Pay at Venue*)** ke Space Owner.

---

## 2. Alur Pengguna (User Flow)

### A. Space Owner (Manajemen Add-ons)
1. **Master Katalog Add-ons (`/owner/addons`):**
   * Owner membuat item add-on baru: Nama, Kategori (`Alat Musik`, `Makanan & Minuman`, `Peralatan Main/Event`, `Lainnya`), Tipe (`Sewa` atau `Jual/Habis Pakai`), Harga, Satuan (`per jam`, `per sesi`, `per pcs`), Stok (opsional), dan Foto.
2. **Penautan Setelah Create / Edit Space (`/owner/spaces/[id]`):**
   * Begitu Space Owner selesai membuat space baru, sistem menampilkan langkah/tab **"Tambahkan Add-ons"**.
   * Owner bisa langsung:
     * **Memilih dari item yang sudah pernah dibuat** (*Reuse Existing Item*) untuk space lain miliknya.
     * **Membuat item add-on baru** langsung dari halaman tersebut.
     * *(Opsional)* Mengatur **override harga** khusus untuk space tertentu jika diperlukan.

### B. Customer — Titik 1: Saat Checkout (`/spaces/[slug]`)
1. Customer memilih tanggal, jam, dan durasi sewa ruangan.
2. Sebelum tombol bayar, muncul bagian **Add-ons Tambahan** yang relevan dengan space tersebut (mis. *"Tambah Stick Billiard / Paket Minuman / Sewa Mic"*).
3. Customer bisa menambah/mengurangi kuantitas item (**atau langsung lewati / ignore**).
4. Total harga otomatis terhitung: `Total Booking + Total Add-ons`.
5. Customer memilih metode pembayaran:
   * **Bayar Sekaligus (Default):** Satu invoice/tagihan untuk sewa space + add-ons.
   * **Bayar di Lokasi (*Pay at Venue* — khusus Add-ons):** Jika owner mengizinkan, customer bisa memesan item untuk dibayar langsung di kasir/owner saat tiba.

### C. Customer — Titik 2: Marketplace di `/my-bookings`
1. Pada kartu booking aktif (`CONFIRMED` / `CHECKED_IN`), tampil tombol/tab **"Pesan Add-ons / Marketplace"**.
2. Customer dapat melihat katalog item yang ditautkan ke space tempat ia booking (mis. pesan makanan/minuman atau tambah sewa alat).
3. Setelah memilih item:
   * **Opsi 1:** Bayar langsung lewat sistem (membuat tagihan tambahan yang terhubung ke `booking_id` tersebut).
   * **Opsi 2:** *Ignore* / Bayar langsung ke Space Owner di lokasi (order tetap tercatat sebagai *request* atau *pay_at_venue* agar owner bisa menyiapkan barangnya).

---

## 3. Rancangan Skema Database (PostgreSQL)

Katalog dan tautan ke space ada di `space_db`; pesanan ada di `booking_db`; akun ada di `auth_db`. Karena beda database, **tidak ada foreign key lintas database**: `owner_id` dan `addon_id` di pesanan disimpan sebagai UUID biasa.

### A. `addons` (katalog induk milik owner, `space_db`)
`id`, `owner_id`, `name`, `description`, `category`, `addon_type` (`rent` | `buy`), `pricing_unit` (`per_item` | `per_hour` | `per_booking`), `currency`, `base_price`, `image_url` (diunggah lewat penyimpanan yang ada), `is_active`, waktu dibuat dan diubah.

### B. `space_addons` (tautan ke space, `space_db`)
`space_id`, `addon_id`, `override_price`, `stock_qty` (**stok per space**; NULL berarti tidak dibatasi), `is_available`, `sort_order`.

### C. `addon_orders` dan `addon_order_items` (`booking_db`)
- `addon_orders`: satu kali pesan. `booking_id`, sumber (`checkout` | `my_bookings`), jumlah, pajak, biaya, komisi, bagian owner, referensi pembayaran, status bayar, status layanan (`ORDERED` | `SERVED` | `REJECTED`).
- `addon_order_items`: `addon_id`, salinan nama dan harga satuan, jumlah, subtotal, catatan.
- Pesanan saat checkout menumpang di pembayaran booking; pesanan sesudahnya punya tagihan sendiri.

Salinan nama dan harga memastikan invoice lama tidak berubah saat owner mengubah katalog.

### D. Stok dan sewa
- Barang habis pakai: stok dikurangi saat dipesan, dan dikembalikan kalau tagihannya hangus, dibatalkan, atau ditolak.
- Barang sewaan: jumlah yang bisa disewa dihitung dari pesanan lain yang jadwalnya bertabrakan.

---

## 4. Rancangan API Endpoint (Golang)

### `space-service` (Manajemen Katalog Owner)
* `POST   /api/v1/owner/addons` — Buat item add-on baru di master katalog.
* `GET    /api/v1/owner/addons` — Ambil semua item add-on milik owner (untuk dipilih ulang di space lain).
* `PUT    /api/v1/owner/addons/:id` — Edit detail / harga / status aktif item.
* `PUT    /api/v1/owner/spaces/:spaceId/addons` — Simpan/sinkronkan daftar `addon_id` (dan opsional `override_price`) yang ditautkan ke suatu space.
* `GET    /api/v1/spaces/:spaceId/addons` — Daftar add-on publik yang tersedia pada sebuah space.

### `booking-service` (Transaksi & Marketplace)
* `POST   /api/v1/bookings` *(diperluas)* — Menerima array opsional `addons: [{ addon_id, quantity, payment_mode }]` dan menggabungkan nominalnya ke `total_price` jika `payment_mode == 'integrated'`.
* `POST   /api/v1/bookings/:bookingId/addons` — Tambah pesanan add-on baru dari halaman `/my-bookings` (bisa buat tagihan payment terpisah atau status `pay_at_venue`).
* `GET    /api/v1/bookings/:bookingId/addons` — Daftar add-on yang sudah dipesan pada booking tersebut.

---

## 5. Aturan yang sudah diputuskan (31 Des 2026)

| Topik | Aturan |
| :-- | :-- |
| Komisi | Nilai add-on dijumlahkan dengan booking, lalu dipotong komisi. Ikut menambah pendapatan bulanan owner, sehingga bisa menurunkan tarif komisinya. |
| Voucher | Tidak memotong harga add-on. Spaceowner boleh membuat voucher berhadiah item gratis (mis. makanan); biayanya ditanggung owner. Tetap satu voucher per booking. |
| Pembatalan | Add-on ikut kena denda seperti sewa, karena misalnya makanan sudah disiapkan. Batal dalam masa gratis: kembali seluruhnya. |
| Pembayaran | Setiap pesanan harus dibayar saat memesan. |
| Pencairan | Uang add-on baru masuk ke spaceowner bersamaan dengan uang booking (3 hari sesudah check-in, ditahan kalau ada komplain). |
| Waktu pesan | Saat checkout, sesudah booking, dan selama check-in (seperti memesan di restoran), sampai **30 menit sebelum sesi berakhir**. |

### Usulan turunan (berlaku kalau tidak diubah)
- Metode bayar sama dengan booking: saldo dengan PIN, QRIS, VA, atau kartu.
- Owner boleh menandai item **bayar di lokasi**: item itu hanya tampil seperti daftar menu. Tidak bisa dipesan lewat sistem, tidak dicatat di booking, dan tidak kena komisi, pajak, denda, atau stok.
- Pembatalan oleh owner atau admin, dan pesanan yang ditolak, dikembalikan penuh tanpa denda.
- Pajak mengikuti tarif space; biaya admin tidak dipungut lagi untuk pesanan susulan; biaya kartu tetap berlaku.
- Owner bisa menolak pesanan (mis. habis), dan uangnya langsung kembali.
- Owner punya antrean pesanan untuk sesi yang sedang berjalan.
- Komplain setelah check-in boleh mencakup nilai add-on.
- **Bayar di lokasi** ditunda ke tahap terakhir dan bawaannya mati, karena tidak menghasilkan komisi.

---

## 6. Urutan Implementasi
1. **ADD-01:** katalog owner, tautan ke space, stok per space.
2. **ADD-02:** add-on saat checkout, dibayar sekaligus; komisi, pajak, denda pembatalan, pencairan, dan voucher item gratis.
3. **ADD-03:** tagihan tambahan dan pesan dari `/my-bookings` termasuk saat check-in, antrean pesanan owner. Tagihan tambahan dipakai bersama UPS-01 (bayar selisih) dan UPS-02 (tambah jam).
4. **Kemudian:** bayar di lokasi.

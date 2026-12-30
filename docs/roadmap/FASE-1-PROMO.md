# Fase 1: Promo & Deals (`/promo`)

**Tujuan:** slot kosong lebih cepat terisi dengan menampilkan diskon yang sudah ada.

## Kondisi sekarang
- Tabel `vouchers` di `booking-service` sudah punya persen diskon, batas potongan, minimum transaksi, kuota, masa berlaku, mata uang, dan `space_id`.
- Voucher owner berlaku di satu space atau semua space miliknya. Voucher admin hanya berlaku di space milik owner yang mengaktifkannya.
- **Belum ada penanda voucher publik.** Kode voucher sekarang hanya diketahui orang yang diberi tahu, jadi tidak boleh langsung ditampilkan.
- **Belum ada paket bundling** dan belum ada harga khusus per jam.

## Ralat saat dikerjakan (30 Des 2026)
Yang berlaku, menggantikan bagian di bawah kalau bertentangan:
- Tanpa filter dan tanpa search (`PROMO-04` dibatalkan). Kartu mendatar dalam baris yang digeser ke samping.
- Ada halaman detail `/promo/KODE`; gambar, deskripsi, dan ketentuan diisi di formulir voucher.
- Customer bisa menyimpan voucher publik dan memilihnya saat booking.
- Kode bisa diketik (dicek sudah dipakai atau belum) atau dibuat otomatis.
- Syarat pemakaian: beberapa jadwal (hari dan jam sampai menit), room, minimal jam, dan minimal transaksi. Syarat ini juga diperiksa saat jadwal ulang.
- Belum di-cache di Redis; daftar promo diambil langsung dari database.

## Ruang lingkup
| Masuk | Tidak masuk |
| :-- | :-- |
| Halaman `/promo` berisi space dengan voucher publik yang masih berlaku | Bundling atau paket |
| Filter `Diskon Terbesar` dan `Hari Ini` | Harga dinamis per jam |
| Owner dan admin memilih voucher mana yang publik | Notifikasi atau email promo |
| Kode voucher bisa disalin dan terisi otomatis saat booking | |

## Keputusan
- **P1. Bundling.** *Usulan:* ditunda. Ini fitur harga baru (paket, perhitungan, komisi, refund), bukan tampilan voucher. Filternya tidak ditampilkan dulu.
- **P2. Arti "Hari Ini".** *Usulan:* space berpromo yang masih punya slot kosong hari ini menurut zona waktu space. Tidak ada diskon tambahan khusus last-minute.
- **P3. Voucher lama.** *Usulan:* semuanya tetap privat; pemiliknya yang menyalakan "Tampilkan di halaman Promo".

## Rancangan
**Data:** `vouchers.is_public boolean NOT NULL DEFAULT false`.

**API** (`booking-service`, lewat gateway):
- `GET /api/v1/promos?sort=discount&today=true&currency=IDR&page=1`, tanpa login, dengan rate limit.
- Hasil: space (judul, slug, foto, kota, harga mulai) beserta voucher terbaiknya (kode, persen, batas, minimum, berakhir).
- Hanya voucher `is_public`, aktif, dalam masa berlaku, kuota belum habis, dan space-nya tayang serta owner-nya aktif.
- Data space diambil dari `space-service` lewat endpoint internal untuk banyak ID sekaligus.
- Di-cache di Redis, dibuang saat voucher atau space berubah.

**Frontend:**
- `/promo`: kartu `.glass-panel` dengan badge potongan; keadaan kosong yang jelas.
- Formulir voucher owner dan admin: toggle "Tampilkan di halaman Promo".
- `/spaces/[slug]/book?voucher=KODE`: kode terisi, tetap divalidasi backend.
- Navigasi: `Promo` di navbar desktop dan tab bar ponsel (K2).

## Task
| ID | Isi | Selesai jika |
| :-- | :-- | :-- |
| PROMO-01 | Kolom `is_public` dan toggle di formulir voucher | voucher lama tetap privat; owner tidak bisa mengubah voucher orang lain |
| PROMO-02 | `GET /promos` | voucher privat, kedaluwarsa, habis, atau milik space nonaktif tidak pernah muncul (ada test) |
| PROMO-03 | Halaman `/promo` dan kode terisi otomatis | bisa dari kartu promo sampai halaman bayar dengan diskon yang benar |
| PROMO-04 | Filter `Hari Ini` | space yang hari ini penuh, tutup, atau diblokir tidak muncul |
| PROMO-05 | Navigasi, sitemap, seed contoh | tab bar sesuai K2; data simulasi punya minimal 3 promo |

## Risiko
- Voucher admin memotong pendapatan platform. Sebelum dipublikasikan, pastikan `usage_limit` dan masa berlakunya diisi; formulir akan mewajibkan keduanya untuk voucher admin yang publik.

## Contoh uji
```bash
curl "http://localhost:8000/api/v1/promos?sort=discount&today=true"
```

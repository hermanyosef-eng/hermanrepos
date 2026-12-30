# Fase 1: Promo & Deals (`/promo`)

**Status: selesai** (31 Des 2026). Dokumen ini mencatat apa yang dibangun.

**Tujuan:** slot kosong lebih cepat terisi dengan menampilkan diskon dari voucher yang sudah ada.

## Yang dibangun

### Halaman
| Rute | Isi |
| :-- | :-- |
| `/promo` | Voucher publik yang masih berlaku, dipisah "Dari LockinSpace" dan "Dari space owner". Voucher tersimpan milik customer tampil di atasnya. Kalau tidak ada, tertulis tidak ada. |
| `/promo/KODE` | Detail: gambar, kode (salin dan simpan), deskripsi, syarat pemakaian, ketentuan, tanggal mulai dan berakhir, daftar space. |

### Layout
- Kartu memanjang ke samping (gambar di kiri), dalam baris yang digeser. Di ponsel satu kartu hampir selebar layar.
- Formulir voucher (owner dan admin): mulai lebar 1024px selebar layar dalam tiga kolom (isian utama, syarat, halaman Promo); di ponsel satu kolom yang digulir.
- Navigasi: `Promo` di navbar desktop dan tab bar ponsel.

### Voucher
- **Publik itu pilihan.** Voucher lama tetap privat sampai "Tampilkan di halaman Promo" dicentang.
- **Gambar** opsional; tanpa gambar dipakai foto space.
- **Kode** bisa diketik (dicek sudah dipakai atau belum) atau dibuat otomatis.
- **Disimpan customer**, lalu dipilih atau diketik saat booking; harga langsung terpotong. Harga selalu dihitung backend.
- **Syarat pemakaian:**
  - sampai 14 jadwal, tiap jadwal berisi hari dan jam sampai menit (contoh: Rabu 09.00–13.00), menurut zona waktu space;
  - room tertentu, minimal jam per booking, minimal transaksi;
  - diperiksa saat booking dan saat jadwal ulang.

### Aturan keamanan
- Voucher publik dari admin wajib punya kuota dan tanggal berakhir.
- Nama, deskripsi, dan ketentuan voucher owner tidak boleh berisi nomor telepon, email, atau link chat.

### API (`booking-service`, lewat gateway)
| Endpoint | Akses |
| :-- | :-- |
| `GET /api/v1/promos`, `GET /api/v1/promos/{kode}` | publik |
| `GET /api/v1/vouchers/saved`, `PUT`/`DELETE /api/v1/vouchers/saved/{kode}` | customer |
| `GET /api/v1/owner/vouchers/code`, `GET /api/v1/admin/vouchers/code` | owner, admin |

```bash
curl http://localhost:8000/api/v1/promos
curl http://localhost:8000/api/v1/promos/AKHIRTAHUN
```

## Task
| ID | Isi | Status |
| :-- | :-- | :-- |
| PROMO-01 | Voucher publik dan isian halaman Promo | selesai |
| PROMO-02 | `GET /promos` | selesai |
| PROMO-03 | Halaman `/promo`, detail, voucher di halaman booking | selesai |
| PROMO-04 | Filter `Hari Ini` dan `Diskon Terbesar` | dibatalkan (tanpa search dan filter) |
| PROMO-05 | Navigasi, sitemap, data contoh | selesai |

## Belum dibuat
- **Bundling atau paket.** Itu fitur harga baru (perhitungan, komisi, refund).
- **Last-minute deals** otomatis untuk slot kosong hari ini.
- **Cache Redis**; daftar promo diambil langsung dari database.
- Voucher tidak bisa ditambahkan setelah tagihan dibuat, supaya tidak terjadi bayar dobel.

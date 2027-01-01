# Pembaruan Arsitektur Event & Ticketing (Payload CMS + PostgreSQL)

## 1. Pembagian Peran Sistem
| Lapisan | Teknologi | Tanggung Jawab |
| :--- | :--- | :--- |
| **Transaksi & Ticketing** | **Golang + PostgreSQL** | Pembuatan event oleh Space Owner, approval admin, manajemen kuota tiket atomik, pembayaran, *profit sharing*, dan QR Check-in. |
| **Konten Editorial & Hub** | **Payload CMS** | Banner promo event di beranda, artikel/liputan recap event, halaman panduan penyelenggara (*FAQ / S&K*), dan direktori `/community`. |

> **Catatan:** Payload CMS **tidak menyimpan** data transaksi, stok tiket, maupun status `PENDING_APPROVAL` agar sumber kebenaran (*single source of truth*) uang dan kuota tetap 100% di PostgreSQL.

## 2. Alur Halaman `/events` (Terintegrasi)
1. **Event List (`/events`):**
   - Data utama diambil dari endpoint Golang (`GET /api/v1/events?status=PUBLISHED&upcoming=true`) dengan urutan `is_pinned DESC, start_at ASC`.
   - Opsional: Menampilkan 1 slot banner *featured* / pengumuman editorial dari koleksi **`event-banners`** di Payload CMS di bagian atas halaman.
2. **Detail Event (`/events/[slug]`):**
   - Informasi jadwal, lokasi, tier tiket, harga, dan tombol **Beli Tiket / RSVP Gratis** sepenuhnya dari PostgreSQL.
   - Jika Space Owner menghubungkan event ke artikel recap atau syarat tambahan, frontend bisa me-render blok *rich text* opsional dari Payload CMS.

## 3. Skema Collection Pendukung di Payload CMS (Opsional)
Jika ingin menampilkan banner promosi event atau panduan di halaman `/events`, cukup tambahkan *collection* ringan berikut di Payload:

```ts
// collections/EventBanners.ts
import type { CollectionConfig } from 'payload'

export const EventBanners: CollectionConfig = {
  slug: 'event-banners',
  access: {
    read: () => true,
  },
  fields: [
    { name: 'title', type: 'text', required: true },
    { name: 'subtitle', type: 'text' },
    { name: 'image', type: 'upload', relationTo: 'media', required: true },
    { name: 'targetEventSlug', type: 'text', label: 'Slug Event (di PostgreSQL)' },
    { name: 'isActive', type: 'checkbox', defaultValue: true },
    { name: 'displayOrder', type: 'number', defaultValue: 0 },
  ],
}

## 4. Keputusan (1 Jan 2027)
- Event yang sudah disetujui **tidak bisa dibatalkan dan tidak bisa ganti jadwal**.
- Tiket berbayar **hangus** kalau peserta tidak datang; tidak ada refund.
- Setiap peserta mendapat **QR** untuk check-in.
- Harga tiket yang sudah terjual **tetap** dan tidak bisa diubah.
- Kalau **penyelenggara gagal** mengadakan acara, uang semua pembeli dikembalikan penuh. Pembatalan ini dilakukan admin.

### Keputusan lanjutan (1 Jan 2027)
- Event **boleh diadakan di luar** space yang terdaftar. Kalau di ruangan LockinSpace, slotnya ikut terkunci.
- Pembeli tiket **wajib punya akun**; tiket masuk ke **Booking saya** dalam bentuk QR.
- Bagian LockinSpace **20% dari harga tiket** (tiket Rp50.000 → Rp10.000). Pembeli **tidak dikenai biaya admin**.
- Daftar event dipindah dari Payload ke PostgreSQL; Payload hanya untuk banner dan recap.
- `/community` dibiarkan kosong dulu.
- LockinSpace **belum PKP**, jadi PPN dimatikan lewat saklar di **Saldo pajak** (hanya superadmin).

- Event dibuat oleh **space owner** (perlu disetujui) atau **admin** (langsung tayang).
- Uang tiket cair ke penyelenggara **3 hari setelah acara selesai**.
- Pengajuan space owner wajib melampirkan dokumen pendukung (PDF/JPG/PNG, 1 sampai 10 file, privat); admin opsional.
- Bagian LockinSpace 20% secara default, bisa diubah superadmin; event lama tetap memakai tarif saat dibuat.
- Event bisa beberapa hari (maks 14). Tiket bisa untuk satu tanggal atau semua hari, dengan periode penjualan opsional.
- Paling banyak 10 jenis tiket per event dan 5 tiket per akun per event.

## 5. Rencana per Fase
1. **Event (selesai 1 Jan 2027):** tabel event, penyelenggara membuat, admin menyetujui, `/events` membaca dari PostgreSQL. Event yang disetujui tidak bisa dibatalkan atau dipindah.
2. **Tiket (selesai 1 Jan 2027):** kuota atomik, bayar dengan QRIS, VA, atau saldo, RSVP gratis, QR di Booking saya.
3. **Hari acara dan uang (selesai):** scan QR, komisi 20%, pencairan, refund penuh oleh admin kalau penyelenggara gagal.
4. **Editorial:** banner dan recap di Payload, daftar event lama di Payload dilepas.

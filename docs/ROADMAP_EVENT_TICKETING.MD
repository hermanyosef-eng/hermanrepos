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

### Masih terbuka
| # | Pertanyaan | Usulan |
| :-- | :-- | :-- |
| 1 | Event boleh di luar space LockinSpace? | Tidak; di ruangan milik owner, dan slotnya ikut terkunci |
| 2 | Beli tiket wajib punya akun? | Berbayar wajib akun, RSVP gratis cukup email terverifikasi |
| 3 | Komisi platform dan waktu pencairan? | Dipotong komisi, cair 3 hari setelah event (persennya belum ditentukan) |
| 4 | Daftar event di Payload sekarang? | Pindah ke PostgreSQL; Payload hanya banner dan recap |
| 5 | Isi halaman `/community`? | Belum dijelaskan |

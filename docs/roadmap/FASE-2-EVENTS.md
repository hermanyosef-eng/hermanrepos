# Fase 2: Komunitas & Event (`/events`)

**Tujuan:** orang bisa melihat acara publik di space partner berdasarkan tanggal dan kota.

## Kondisi sekarang
- Booking, unggah media, notifikasi, dan moderasi space sudah ada.
- Belum ada data event sama sekali.

## Ruang lingkup
| Masuk | Tidak masuk |
| :-- | :-- |
| Penyewa mengajukan event dari booking yang sudah terkonfirmasi | Penjualan tiket di LockinSpace |
| Owner membuat event di space miliknya sendiri | Daftar peserta atau RSVP |
| Moderasi sebelum tayang | Event berulang |
| `/events` dengan pilihan tanggal, kota, kategori | Ulasan event |

## Keputusan
- **E1. Siapa yang memoderasi.** Roadmap menyebut moderasi "opsional". *Usulan:* wajib. Halaman publik berisi poster dan teks buatan pengguna. Owner menyetujui event di space-nya; admin bisa menurunkan event kapan saja.
- **E2. Link tiket eksternal.** Ini membuka jalan keluar platform (K3). *Usulan:* boleh, hanya `https` ke daftar domain tiket yang diatur admin. Link chat, nomor, dan email tetap ditolak.
- **E3. Booking batal.** *Usulan:* event otomatis hilang saat booking dibatalkan atau dijadwal ulang; setelah dijadwal ulang harus diajukan lagi.
- **E4. Privasi penyewa.** *Usulan:* yang tampil nama penyelenggara yang diisi sendiri, bukan nama akun.

## Rancangan
**Data** (`booking_db`, karena terikat booking):

`public_events`: `id`, `booking_id` (unik, boleh kosong untuk event owner), `space_id`, `created_by`, `organizer_name`, `title`, `description`, `poster_url`, `category`, `city`, `starts_at`, `ends_at`, `timezone`, `external_url`, `status` (`PENDING`, `PUBLISHED`, `REJECTED`, `HIDDEN`), `rejection_reason`, `created_at`.

Aturan: jam event berada di dalam jam booking. `space_id`, `city`, dan `timezone` diambil backend dari booking atau space, bukan dari client.

**API:**
- `GET /api/v1/events?date=2027-01-10&city=Jakarta&category=workshop` (publik)
- `GET /api/v1/events/{id}` (publik)
- `POST /api/v1/bookings/{id}/event` (pemilik booking)
- `POST /api/v1/owner/events` (owner, space miliknya)
- `PATCH /api/v1/owner/events/{id}/status`, `PATCH /api/v1/admin/events/{id}/status`

**Frontend:**
- `/events`: kalender horizontal, filter kota dan kategori; kartu tertaut ke `/spaces/[slug]`.
- `/my-bookings`: tombol "Tampilkan di Kalender Event Publik".
- Antrean moderasi di dashboard owner dan admin.
- Navigasi: `Event` di navbar dan tab bar (K2).

## Task
| ID | Isi | Selesai jika |
| :-- | :-- | :-- |
| EVENT-01 | Tabel dan endpoint pengajuan | hanya pemilik booking terkonfirmasi yang bisa mengajukan (ada test) |
| EVENT-02 | Unggah poster | tipe dan ukuran diperiksa dari isi file, sama seperti foto space |
| EVENT-03 | Moderasi owner dan admin, plus notifikasi | event belum disetujui tidak bisa dibaca publik |
| EVENT-04 | `/events` dan filter | tanggal dihitung menurut zona waktu space |
| EVENT-05 | Sinkron dengan pembatalan dan jadwal ulang | booking batal berarti event tidak tampil |
| EVENT-06 | SEO, sitemap, navigasi, seed | tiap event punya judul dan `og:image` sendiri |

## Risiko
- Konten bermasalah di halaman publik: ditangani moderasi wajib dan tombol turunkan.
- Halaman kosong di awal: isi seed, dan tampilkan ajakan membuat event saat kosong.

## Contoh uji
```bash
curl "http://localhost:8000/api/v1/events?date=2027-01-10&city=Jakarta"
```

# Fase 2: Event (`/events`) dan Contact Us lewat WordPress

> Sejak 1 Jan 2027 daftar event dibaca dari `booking-service`, bukan Payload. Lihat [ROADMAP_EVENT_TICKETING.MD](../ROADMAP_EVENT_TICKETING.MD).

**Status: selesai** (31 Des 2026), memakai **Payload CMS**, bukan WordPress.

## Yang berjalan sekarang
Menggantikan rancangan WordPress di bawah, yang disimpan sebagai catatan.
- Service `cms/` (Payload, database `cms_db`), admin di `http://localhost:8086/admin`. Dinyalakan dengan `CMS_PROVIDER=payload` dan `COMPOSE_PROFILES=payload`.
- Kolom event: judul, nama space, kota, deskripsi, foto utama, foto tambahan, video YouTube, ringkasan, jadwal mulai dan selesai (dengan zona waktu), alamat atau ruangan, slug space, link pendaftaran, sematkan. Artikel blog punya judul, kategori, nama space, kota, deskripsi, foto, video YouTube, dan ringkasan.
- Contact Us, About Us, Privacy, dan FAQ diedit di `/admin/pages`.
- Website hanya membaca `GET /api/public/events` dan `/api/public/posts` (hanya yang sudah terbit). REST bawaan Payload butuh login.
- Memori: sekitar 100 MB, sebelumnya sekitar 200 MB dengan WordPress dan MariaDB.
- Contoh data dengan `PAYLOAD_SEED=true`. Perubahan skema lewat `npx payload migrate:create` di `cms/`.

---

**Tujuan:** direktori acara publik yang ringan. Event ditulis admin di WordPress; tidak ada tabel atau CMS event baru di service Go.

## Kondisi sekarang
- WordPress sudah tersedia di `docker-compose.yml` tetapi **tidak dijalankan**: bawaannya `CMS_PROVIDER=local`. Fase ini perlu `CMS_PROVIDER=wordpress` dan `COMPOSE_PROFILES=wordpress`, artinya dua container tambahan (WordPress dan MariaDB).
- Frontend sudah punya klien WordPress (`lib/wordpress.ts`) yang menyaring HTML, dan halaman `/info/[slug]` sudah bisa menampilkan halaman WordPress.
- REST API bawaan WordPress tidak bisa mengurutkan atau menyaring menurut tanggal acara, jadi perlu plugin kecil.

## Ruang lingkup
| Masuk | Tidak masuk |
| :-- | :-- |
| Admin membuat event di WordPress | Space owner atau customer mengajukan sendiri |
| `/events` dengan pagination, sematan, dan pilihan tanggal | Penjualan tiket, RSVP |
| Halaman detail event | Event berulang, moderasi bertingkat |
| Contact Us di footer, isinya dari WordPress | Formulir kontak (sudah ada di Help) |

Space owner yang punya acara publik menghubungi admin lewat kontak di Contact Us.

## Keputusan
- **E1. Urutan.** Event yang disematkan admin selalu paling atas. Roadmap menulis "diikuti event terbaru". *Usulan:* yang dimaksud acara **paling dekat tanggalnya**, bukan postingan yang paling baru ditulis.
- **E2. Kapan event lama hilang.** *Usulan:* sehari setelah acara selesai, menurut zona waktu acara. Disaring saat diambil; postingannya tidak dihapus atau diubah di WordPress.
- **E3. Jumlah per halaman.** *Usulan:* 12.
- **E4. Link ke luar** (tiket atau pendaftaran). *Usulan:* boleh, hanya `https`, karena yang menulis admin.

## Rancangan

### WordPress (`wordpress/mu-plugins/lockin-events.php`)
- Tipe konten `event`: judul, isi (detail acara), gambar unggulan (poster).
- Isian tambahan: tanggal dan jam mulai, jam selesai, zona waktu, nama lokasi, slug space (opsional), link luar (opsional), centang **Sematkan**.
- Satu endpoint `GET /wp-json/lockin/v1/events?page=&date=` yang sudah mengurutkan (E1), menyembunyikan yang lewat (E2), dan membagi halaman; dan `GET /wp-json/lockin/v1/events/{slug}`.

### Frontend
| Rute | Isi |
| :-- | :-- |
| `/events` | Pilihan tanggal, kartu event, pagination (`?page=`, `?date=`) |
| `/events/[slug]` | Poster, tanggal dan jam, lokasi, detail, tombol ke `/spaces/[slug]` kalau ada |
| `/info/contact` | Teks Contact Us dari halaman WordPress |

### Layout
| Bagian | Desktop | Ponsel (390px) |
| :-- | :-- | :-- |
| Daftar event | kartu memanjang (poster di kiri), 2 kolom | kartu yang sama, 1 kolom |
| Event disematkan | di urutan pertama dengan badge "Disematkan" | sama |
| Pilihan tanggal | satu baris di atas daftar | sama |
| Pagination | tombol sebelumnya/berikutnya dan nomor halaman di bawah | sama |
| Detail | poster di kiri, informasi di kanan | ditumpuk |

- Keadaan kosong dan WordPress mati punya pesan yang berbeda, supaya gangguan tidak terlihat seperti tidak ada event.
- Navigasi: `Event` di navbar desktop, dan tab bar ponsel menjadi `Beranda · Jelajah · Event · Promo · Booking` (tamu: `Masuk`).
- Footer: tautan **Contact Us**.

## Task
| ID | Isi | Selesai jika |
| :-- | :-- | :-- |
| EVENT-01 | Plugin tipe konten `event` dan endpoint-nya | urutan, sematan, penyembunyian, dan pagination teruji |
| EVENT-02 | Aktifkan WordPress untuk development, contoh 15 event | `make up` menghasilkan data yang cukup untuk dua halaman |
| EVENT-03 | `/events` dan `/events/[slug]` | rapi di 390px dan desktop, light dan dark |
| EVENT-04 | Contact Us di footer | admin mengubah teks di WordPress dan langsung tampil tanpa deploy |
| EVENT-05 | Navigasi, sitemap, `og:image`, terjemahan antarmuka | tiap event punya judul dan gambar bagikan sendiri |

## Risiko
- **Produksi butuh WordPress yang hidup**, dengan database, backup, dan pembaruan keamanannya sendiri. Kalau itu terasa berat, alternatifnya menulis event di `/admin/blog` yang sudah ada; keputusan ini sebaiknya diambil sebelum EVENT-01.
- Isi event dari admin ditulis dalam satu bahasa; hanya teks antarmuka yang diterjemahkan.
- HTML dari WordPress tetap disaring di frontend seperti halaman `/info`.

## Contoh uji
```bash
curl "http://localhost:8085/wp-json/lockin/v1/events?page=1"
```
Port mengikuti `NEXT_PUBLIC_WORDPRESS_API_URL` di `.env`.

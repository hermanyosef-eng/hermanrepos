# Fase 3: Jasa & Talent (`/talent`) dengan model Freelance Job

**Status: selesai** (31 Des 2026).

## Yang berjalan sekarang
- Keputusan T1–T5 dipakai seperti usulan. Lokasi job diisi teks; `booking_id` tidak disimpan.
- **Verified** (biru): opsional, dibeli dari saldo dengan PIN, berlaku 1 tahun, bisa diperpanjang 30 hari sebelum habis. Admin mengatur tarif di `/admin/talents` (Rp50.000–100.000). Terpisah dari KYC.
- **Top Talent**: poin dari ulasan (★5 +10, ★4 +5, ★2 -5, ★1 -10), satu ulasan per customer. 20% talent tayang dengan poin tertinggi, poin di atas 0.
- **Certified Talent**: talent mengirim foto sertifikat, admin menyetujui. File hanya bisa dibuka pemilik dan admin.
- Data contoh muncul kalau `SEED_DEMO_DATA=true` (bukan production).
- Admin bisa menyembunyikan ulasan (dengan alasan) dan menampilkannya lagi di `/admin/talents`.
- Pengingat badge Verified lewat notifikasi dan email: 30 hari, 7 hari, dan saat habis (diperiksa tiap jam).
- Privacy, FAQ (kategori Talent), dan Pusat Bantuan (kategori tiket Jasa & talent) sudah memuat talent.
- Data contoh: 5 talent (termasuk akun `CUSTOMER_USERNAME`) dengan paket, portofolio, dan ulasan.

---

**Tujuan:** direktori dan permintaan job untuk jasa kreatif (EO, fotografer, videografer, sound engineer, MC/moderator, model foto, gym trainer, dan lainnya), bisa dikaitkan dengan space yang dipesan. Belum ada pembayaran di platform.

## Kondisi sekarang
- Akun customer sudah punya email dan nomor telepon beserta status verifikasinya.
- KYC KTP sudah ada di `auth-service`.
- Chat terikat pada space: `conversations` mewajibkan `space_id`. Chat talent butuh perubahan di sini.

## Ruang lingkup
| Masuk | Tidak masuk |
| :-- | :-- |
| Daftar talent dengan akun customer yang sama | Escrow, pembayaran, komisi |
| Profil, foto pribadi, portofolio, paket harga tetap | Nego harga di dalam platform |
| Job request: ajukan, terima, tolak, selesai | Kalender jadwal per jam |
| Chat, telepon/WhatsApp, dan email | Rating dan ulasan |
| Status `Tersedia` / `Penuh` | Langganan berbayar (tahap ramai) |

## Alur
1. Login sebagai customer, buka `/talent/register`.
2. Cek email dan nomor telepon sudah terverifikasi.
3. Upload KTP (KYC yang sudah ada).
4. Isi profil, **foto pribadi**, kategori, kota jangkauan, dan paket pertama. Boleh diisi selagi KYC menunggu.
5. Profil tayang setelah KYC disetujui dan admin menyetujui profil.
6. Customer memilih paket, tanggal, durasi, lokasi (opsional dari booking aktifnya), lalu **Ajukan Job**.
7. Talent **Terima** atau **Tolak**, lalu menandai **Selesai**.

Status job: `REQUESTED` → `CONFIRMED` → `COMPLETED`, atau `REQUESTED` → `REJECTED`.

## Keputusan
- **T1. Role atau penanda.** *Usulan:* penanda `is_talent`, bukan role baru.
- **T2. Kapan kontak terlihat.** Roadmap menyebut "setelah job diajukan/dikonfirmasi". *Usulan:* nomor dan email muncul ke kedua pihak setelah **CONFIRMED**; sebelum itu hanya chat. Ini mencegah nomor talent dikumpulkan lewat permintaan asal-asalan.
- **T3. Pembatalan.** Roadmap belum mengaturnya. *Usulan:* tambah `CANCELLED`, boleh oleh customer atau talent sebelum tanggal job.
- **T4. Kuota gratis.** *Usulan:* maksimal 3 paket aktif per akun.
- **T5. Teks profil.** *Usulan:* nomor, email, dan link chat tetap ditolak di bio dan paket; kontak hanya keluar lewat T2. Link portofolio ke domain yang diizinkan (Instagram, YouTube) boleh.

## Rancangan

### Data (`auth_db`, dekat akun, KYC, chat, dan notifikasi)
- `users.is_talent`
- `talent_profiles`: `user_id`, `slug`, `headline`, `bio`, `photo_url`, `categories`, `cities`, `availability` (`AVAILABLE`, `FULL`), `status` (`DRAFT`, `PENDING`, `PUBLISHED`, `REJECTED`, `HIDDEN`)
- `talent_portfolio`: `profile_id`, `media_url`, `media_type`, `caption`, `position`
- `talent_packages`: `profile_id`, `title`, `description`, `price`, `currency`, `duration_hours`, `is_active`
- `talent_jobs`: `package_id`, `customer_id`, `title` dan `price` (disalin saat diajukan), `job_date`, `duration_hours`, `location`, `booking_id` (opsional), `note`, `status`, `rejection_reason`
- `conversations`: tambah jenis (`space` atau `talent`); `space_id` boleh kosong untuk `talent`, dengan CHECK dan indeks unik sendiri

Harga job diambil backend dari paket, bukan dari client. `booking_id` hanya diterima kalau milik customer itu.

### API
| Endpoint | Akses |
| :-- | :-- |
| `GET /api/v1/talents`, `GET /api/v1/talents/{slug}` | publik |
| `GET`/`PUT /api/v1/talent/me`, `.../portfolio`, `.../packages`, `PATCH .../availability` | talent |
| `POST /api/v1/talents/{slug}/jobs`, `GET /api/v1/jobs`, `PATCH /api/v1/jobs/{id}/cancel` | customer |
| `GET /api/v1/talent/me/jobs`, `PATCH /api/v1/talent/me/jobs/{id}/status` | talent |
| `POST /api/v1/talents/{slug}/conversations` | wajib login |
| `PATCH /api/v1/admin/talents/{id}/status` | admin |

### Halaman
| Rute | Isi |
| :-- | :-- |
| `/talent` | Direktori: filter kategori, kota, rentang harga; pagination |
| `/talent/[slug]` | Foto, profil, portofolio, paket, tombol **Ajukan Job** dan **Hubungi** |
| `/talent/register` | Pendaftaran bertahap |
| `/talent/dashboard` | Profil, portofolio, paket dan ketersediaan, Job Request, Lead & Chat |

### Layout
| Bagian | Desktop | Ponsel (390px) |
| :-- | :-- | :-- |
| Masuk ke direktori | link `Jasa / Talent` di navbar; sub-tab `Spaces \| Talent & EO` di `/explore` | sub-tab di Jelajah; tidak menambah tab bawah |
| Kartu talent | foto di kiri, nama, kategori, kota, harga mulai; 2–3 kolom | 1 kolom |
| Profil | foto dan portofolio di kiri, paket menempel di kanan | ditumpuk; tombol Ajukan menempel di bawah |
| Formulir profil dan paket | selebar layar, beberapa kolom, tanpa scroll | satu kolom yang digulir |
| Job Request | daftar, bukan kartu, dengan tombol Terima/Tolak/Selesai | baris yang ditumpuk |

## Task
| ID | Isi | Selesai jika |
| :-- | :-- | :-- |
| TALENT-01 | Penanda, profil, foto, pendaftaran dengan syarat kontak dan KYC | akun lama tidak terpengaruh; profil belum disetujui tidak bisa dibaca publik |
| TALENT-02 | Portofolio dan paket harga tetap | hanya pemilik yang bisa mengubah; kuota paket ditegakkan |
| TALENT-03 | Direktori, halaman profil, sub-tab Jelajah, moderasi admin | filter jalan di 390px dan desktop |
| TALENT-04 | Job request dan notifikasi | hanya pihak terkait yang bisa membaca; kontak muncul sesuai T2 (ada test) |
| TALENT-05 | Chat talent | chat space lama tetap jalan; migrasi diuji pada database berisi |
| TALENT-06 | Dashboard talent | talent tanpa space tidak melihat menu owner |
| TALENT-07 | Hapus akun dan arsip | profil, portofolio, dan paket ikut turun; job berjalan dibatalkan |

## Tahap ramai (belum dikerjakan)
Langganan bulanan untuk kuota paket lebih banyak, badge **Verified / Featured**, dan prioritas urutan di `/talent`.

## Risiko
- Tanpa pembayaran di platform, LockinSpace tidak bisa menengahi sengketa dan belum mendapat pendapatan. Halaman job perlu mengatakan bahwa pembayaran diurus langsung.
- Foto pribadi dan nomor telepon adalah data pribadi: kebijakan privasi perlu diperbarui.
- Perubahan `conversations` menyentuh chat yang sudah ada. Kalau mau lebih kecil, rilis TALENT-01 sampai 04 dulu.

## Contoh uji
```bash
curl "http://localhost:8000/api/v1/talents?category=photographer&city=Jakarta"
```

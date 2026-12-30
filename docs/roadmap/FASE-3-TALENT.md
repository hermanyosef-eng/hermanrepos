# Fase 3: Jasa & Talent (`/talent`)

**Tujuan:** direktori EO, fotografer, videografer, sound engineer, dan MC yang bisa dihubungi penyewa space. Tahap ini tanpa pembayaran dan tanpa jadwal.

## Kondisi sekarang
- Satu akun sudah bisa merangkap space owner lewat penanda `is_spaceowner`.
- Chat terikat pada space: `conversations` mewajibkan `space_id` dan unik per (space, customer, owner). Chat talent butuh perubahan di sini.
- Chat menolak nomor telepon, email, dan link chat.

## Ruang lingkup
| Masuk | Tidak masuk |
| :-- | :-- |
| Daftar jadi talent dengan akun yang sama | Escrow, pembayaran, komisi |
| Profil, portofolio, rate card "mulai dari" | Kalender jadwal |
| Direktori dan filter | Rating dan ulasan talent |
| Chat di dalam platform | Kontrak atau penawaran otomatis |
| Status `Tersedia` / `Penuh` | |

## Keputusan
- **T1. Role atau penanda.** *Usulan:* penanda `is_talent`, bukan role baru. Customer dan owner bisa jadi talent tanpa akun kedua, dan aturan role yang ada tidak berubah.
- **T2. Verifikasi.** *Usulan:* wajib KYC (sudah ada) sebelum profil tayang, lalu dimoderasi admin sekali. Orang akan menemui talent secara langsung.
- **T3. Kontak.** *Usulan:* hanya lewat chat LockinSpace (K3). Link portofolio ke domain yang diizinkan (misalnya Instagram, YouTube) boleh ditampilkan. Perlu disadari: tanpa pembayaran di platform, kesepakatan tetap bisa pindah keluar, jadi fase ini belum menghasilkan pendapatan.
- **T4. Letak di navigasi.** Sesuai roadmap: sub-tab `Spaces | Talent & EO` di `/explore`, plus link `Jasa / Talent` di navbar desktop. Tidak menambah tab bawah.

## Rancangan
**Data** (`auth_db`, dekat akun, chat, dan KYC):
- `users.is_talent`
- `talent_profiles`: `user_id`, `slug`, `headline`, `bio`, `categories`, `cities`, `price_from`, `currency`, `availability`, `status` (`DRAFT`, `PENDING`, `PUBLISHED`, `REJECTED`, `HIDDEN`)
- `talent_portfolio`: `profile_id`, `media_url`, `media_type`, `caption`, `position`
- `conversations`: tambah jenis (`space` atau `talent`); `space_id` boleh kosong untuk jenis `talent`, dengan CHECK dan indeks unik sendiri

**API:**
- `GET /api/v1/talents`, `GET /api/v1/talents/{slug}` (publik)
- `POST /api/v1/talent/register`, `GET|PUT /api/v1/talent/me`
- `POST /api/v1/talent/me/portfolio`, `PATCH /api/v1/talent/me/availability`
- `POST /api/v1/talents/{slug}/conversations` (wajib login)
- `PATCH /api/v1/admin/talents/{id}/status`

**Frontend:** `/talent`, `/talent/[slug]`, `/talent/register`, `/talent/dashboard` (profil, portofolio, status, pesan). Dashboard memakai kerangka yang sama dengan area owner tetapi menunya sendiri.

## Task
| ID | Isi | Selesai jika |
| :-- | :-- | :-- |
| TALENT-01 | Penanda, profil, onboarding | akun lama tidak terpengaruh; kontak di teks profil ditolak |
| TALENT-02 | Portofolio | hanya pemilik yang bisa mengubah (ada test) |
| TALENT-03 | Moderasi admin dan syarat KYC | profil belum disetujui tidak bisa dibaca publik |
| TALENT-04 | Direktori dan halaman profil | filter kategori, kota, harga jalan di 390px |
| TALENT-05 | Chat talent | chat space yang lama tetap jalan, dan migrasinya aman pada data yang sudah ada |
| TALENT-06 | Dashboard, navigasi, sitemap, seed | talent tanpa space tidak melihat menu owner |
| TALENT-07 | Hapus akun dan arsip | menghapus akun ikut menurunkan profil dan portofolio |

## Risiko
- Perubahan `conversations` menyentuh data chat yang sudah ada. Migrasi diuji dengan database berisi, bukan hanya database kosong.
- Fase ini paling besar. Kalau mau lebih kecil, rilis TALENT-01 sampai 04 dulu dan chat menyusul.

## Contoh uji
```bash
curl "http://localhost:8000/api/v1/talents?category=photographer&city=Jakarta"
```

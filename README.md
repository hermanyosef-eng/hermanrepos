<picture>
  <source media="(prefers-color-scheme: dark)" srcset="public/logo/lockinspace-logo-dark.svg">
  <img src="public/logo/lockinspace-logo-light.svg" alt="Logo LockinSpace" width="96">
</picture>

# LockinSpace

Platform booking ruang kreatif dan event per jam: studio musik, studio foto, ruang meeting, podcast room, ruang pertunjukan, dan sejenisnya. Bukan hotel atau apartemen.

## Fitur

- **Explore dan booking:** filter dan sorting, slot per jam sesuai jam buka, pencegahan double booking di PostgreSQL, harga dihitung di backend.
- **Negara pengunjung:** listing, kota, dan mata uang mengikuti negara asal IP (Indonesia, Australia, Jepang). Space di negara lain tidak bisa dibuka.
- **Space owner:** banyak space per akun di satu negara, banyak room per space, pendaftaran space (minimal 1 video dan 5 foto), jam operasional, dan dashboard. Customer bisa menyewakan ruang tanpa membuat akun baru.
- **Akun:** login email, Google, atau Apple, verifikasi OTP email dan WhatsApp, KYC, dan rekening payout. Google, Apple, WhatsApp, dan cek rekening disimulasikan sampai kredensialnya diisi atau penyedianya dipasang.
- **Pembatalan dan refund:** disetujui pihak lawan, lalu dana masuk ke My Balance.
- **Bantuan:** tiket untuk guest dan user login, chat customer dengan pemilik space, notifikasi.
- **Admin:** moderasi space, kelola user, undangan co-admin, verifikasi identitas (Indonesia, Australia, Jepang), tiket, editor blog (TipTap), dan editor halaman FAQ & Help, About Us, Privacy.
- **Tampilan:** light dan dark mode, 7 bahasa (Inggris, Indonesia, Jepang, Mandarin, Prancis, Jerman, Arab dengan RTL).

## Teknologi

| Bagian | Teknologi |
| --- | --- |
| Frontend | Next.js (App Router), TypeScript, Tailwind CSS, next-intl |
| Backend | Go, lima service terpisah |
| Data dan event | PostgreSQL 16, RabbitMQ |
| Konten | WordPress headless (opsional), cadangan di PostgreSQL |
| Lokal | Docker Compose, Mailhog |

## Menjalankan

Yang dibutuhkan: Docker dengan Compose. Go dan Node.js hanya perlu untuk menjalankan test.

```bash
cp .env.example .env
docker compose up -d --build --wait
```

Ganti nilai rahasia di `.env` sebelum dipakai di luar komputer sendiri, terutama `JWT_SECRET`, `PAYMENT_WEBHOOK_SECRET`, dan semua password. Akun demo untuk mode development juga diatur di file itu.

Akun dan space contoh dimuat saat start jika `SEED_DEMO_DATA` aktif. Untuk memuatnya manual:

```bash
make seed
```

| Alamat | Isi |
| --- | --- |
| http://localhost:3000 | Website |
| http://localhost:8000 | API gateway, semua endpoint di `/api/v1` |
| http://localhost:8001 sampai 8004 | auth, space, booking, payment mock |
| http://localhost:8025 | Mailhog, email yang dikirim saat development |
| http://localhost:8085 | WordPress |
| http://localhost:15672 | RabbitMQ Management |

Setiap service punya `GET /health`.

### Negara pengunjung

Dari localhost Anda dianggap berada di Indonesia. Untuk mencoba negara lain, isi `DEV_DEFAULT_COUNTRY=AU` atau `JP` di `.env`, lalu jalankan `docker compose up -d` lagi.

Di production, jalankan di belakang proxy yang mengisi negara pengunjung (misalnya Cloudflare) dan isi `TRUST_PROXY_HEADERS=true`. Syarat dan pilihan database MaxMind ada di `.env.example`.

## Test

```bash
npm run test:unit          # sama dengan make test-unit
npm run test:integration   # sama dengan make test-integration, butuh Docker
```

Pasang dulu dependensi frontend dengan `npm ci` di folder `frontend/`. Integration test memakai database `lockinspace_test`, jadi data development tidak tersentuh.

## Struktur folder

```
services/            api-gateway, auth, space, booking, payment-mock
frontend/            website Next.js dan terjemahan di messages/
database/migrations/ migrasi SQL berurutan
tests/integration/   integration test lintas service
docs/                DESIGN.md dan seed data
wordpress/           skrip instalasi WordPress
```

Dokumentasi lanjutan: [arsitektur](LOCKINSPACE_ARCHITECTURE.md) dan [panduan desain](docs/DESIGN.md).

## Alur Git

`main` berisi versi yang siap dijalankan. Setiap perubahan dikerjakan di branch sendiri, lalu digabung ke `main` setelah test lulus.

| Awalan branch | Untuk |
| --- | --- |
| `feat/` | Fitur baru |
| `fix/` | Perbaikan bug |
| `docs/` | Dokumentasi |
| `chore/` | Konfigurasi dan perawatan |

Pesan commit memakai awalan yang sama, misalnya `feat: tambah tiket untuk guest`. File `.env` tidak pernah di-commit.

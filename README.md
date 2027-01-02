<picture>
  <source media="(prefers-color-scheme: dark)" srcset="public/logo/lockinspace-logo-dark.svg">
  <img src="public/logo/lockinspace-logo-light.svg" alt="Logo LockinSpace" width="96">
</picture>

# LockinSpace

Platform booking ruang kreatif dan event per jam: studio musik, studio foto, ruang meeting, podcast room, ruang pertunjukan, dan sejenisnya. Bukan hotel atau apartemen.

## Fitur

- **Explore dan booking:** filter dan sorting, slot per jam sesuai jam buka, pencegahan double booking di PostgreSQL, harga dihitung di backend.
- **Negara pengunjung:** listing, kota, dan mata uang mengikuti negara asal IP (Indonesia, Australia, Jepang). Space di negara lain tidak bisa dibuka.
- **Space owner:** banyak space per akun di satu negara, banyak room per space, pendaftaran space (titik lokasi dipilih di peta, minimal 1 video dan 5 foto), jam operasional, dan dashboard. Customer bisa menyewakan ruang tanpa membuat akun baru.
- **Akun:** login email, Google, atau Apple, verifikasi OTP email dan WhatsApp, KYC, dan rekening payout. Google, Apple, WhatsApp, dan cek rekening disimulasikan sampai kredensialnya diisi atau penyedianya dipasang.
- **Voucher dan komisi:** voucher platform (ditanggung LockinSpace) dan voucher owner, komisi 10–25% menurut pendapatan 30 hari terakhir, biaya admin dan pajak per negara.
- **Laporan dan invoice:** laporan keuangan dan pajak bulanan untuk admin dan space owner (CSV, PDF), invoice PDF untuk customer dalam 7 bahasa.
- **Reschedule dan pembatalan:** booking paling cepat untuk besok. Satu booking bisa dipindah satu kali. Batas reschedule, batas bebas denda, dan persen denda diatur per space. Refund masuk ke My Balance.
- **Check-in QR:** booking yang sudah dibayar punya tiket QR. Space owner memindainya di `/owner/checkin` dengan kamera atau mengetik kodenya. Ada juga poster QR di lokasi untuk check-in mandiri (`/checkin/{kode}`) dan portal staf ber-PIN (`/staff/checkin/{kode}`); keduanya diatur di `/owner/spaces/{id}/checkin`.
- **Ulasan terverifikasi:** hanya untuk booking yang sudah selesai, dengan maksimal 3 foto dan balasan dari owner di `/owner/reviews`.
- **Nama alias:** customer dan space owner punya nama publik sendiri. Nama asli hanya untuk KYC, invoice, pajak, payout, dan pengelolaan booking.
- **Payout:** space owner menarik saldo dari `/owner/finance`, admin memprosesnya di `/admin/payouts`. Transfernya dilakukan admin di luar aplikasi.
- **Analitik:** `/owner/analytics` (pendapatan, okupansi, jam ramai) dan `/admin/analytics` (GMV, booking, voucher).
- **Privasi:** pilihan cookie, dan penghapusan akun sendiri dari halaman profil. Catatan keuangan tetap ada tanpa identitas pemiliknya.
- **Kalender:** tambah booking ke Google Calendar atau unduh `.ics`, dan URL iCal pribadi per room untuk owner.
- **Bantuan:** tiket untuk guest dan user login, chat customer dengan pemilik space, notifikasi.
- **Karier:** lowongan kerja di `/careers` dengan pencarian, dikelola di `/admin/careers`. Lowongan kedaluwarsa bisa ditayangkan ulang dengan mengganti tanggalnya.
- **Log sistem:** `/admin/logs` menampilkan error dan request yang gagal dari semua service. Hanya bisa dibaca.
- **Metrik sistem:** `/admin/metrics` menampilkan traffic, latency, memori, dan kondisi database. Prometheus bisa membacanya lewat `/api/v1/admin/metrics/prometheus` dengan `METRICS_TOKEN`.
- **Admin:** moderasi space, kelola user, undangan co-admin, verifikasi identitas (Indonesia, Australia, Jepang), tiket, editor blog (TipTap), dan editor halaman FAQ & Help, About Us, Privacy.
- **Tampilan:** light dan dark mode, menu bahasa mengikuti negara pengunjung (Indonesia: Indonesia dan Inggris; Jepang: Jepang dan Inggris; Australia: Inggris dan Mandarin; Singapura: Inggris, Indonesia, dan Mandarin).

## Teknologi

| Bagian | Teknologi |
| --- | --- |
| Frontend | Next.js (App Router), TypeScript, Tailwind CSS, next-intl |
| Backend | Go, lima service terpisah |
| Data dan event | PostgreSQL 16, RabbitMQ |
| Konten | PostgreSQL; Payload CMS untuk blog dan event (opsional) |
| Lokal | Docker Compose, Mailhog |

## Menjalankan

Yang dibutuhkan: Docker dengan Compose. Go dan Node.js hanya perlu untuk menjalankan test.

```bash
cp .env.example.id .env      # atau .env.example.au, .env.example.jp, .env.example.my, .env.example.sg
docker compose up -d --build --wait
```

Satu deployment melayani satu negara, sesuai `APP_COUNTRY` di `.env`: mata uang, format alamat, dokumen KYC, bank, dan bahasa awal mengikuti negara itu. Pakai server dan database terpisah untuk tiap negara.

Ganti nilai rahasia di `.env` sebelum dipakai di luar komputer sendiri, terutama `JWT_SECRET`, `PAYMENT_WEBHOOK_SECRET`, dan semua password. Akun demo untuk mode development juga diatur di file itu.

Akun dan space contoh dimuat saat start jika `SEED_DEMO_DATA` aktif. Untuk memuatnya manual, lengkap dengan data simulasi untuk mencoba semua alur:

```bash
make seed      # atau: npm run seed
```

Delapan space contoh milik `admin@lockinspace.test`, dan deskripsinya diawali keterangan bahwa itu contoh.

Akun untuk testing, semuanya dengan password `LockinTest123!`:

| Peran | Username | Email | Halaman login |
| --- | --- | --- | --- |
| Superadmin | `admin` | `admin@lockinspace.test` | `/admin/login` |
| Space owner, Kemang Creative Hub | `owner.kemang` | `owner.kemang@lockinspace.test` | Masuk di website |
| Space owner, Dago Studio Collective | `owner.bandung` | `owner.bandung@lockinspace.test` | Masuk di website |
| Customer | `customer1` | `customer1@lockinspace.test` | Masuk di website |
| Customer | `customer2` | `customer2@lockinspace.test` | Masuk di website |

`ADMIN_*`, `SPACEOWNER_*`, dan `CUSTOMER_*` di `.env` berisi akun yang sama. Password ini ada di repo publik, jadi jangan dipakai di luar komputer sendiri; service menolaknya sebagai `ADMIN_SEED_PASSWORD` di production.

Data simulasi ada di `docs/seed/simulation.json`: lima akun beserta password-nya, dua space dengan lima room milik dua space owner, dua voucher, lima booking, satu payout, 27 ulasan contoh, banner, artikel, FAQ, dan lowongan. Delapan space mendapat rating 1,5 sampai 5,0; Putih Polos dan Meja Kriya sengaja tanpa ulasan. Harga, komisi, dan nomor invoice dihitung aplikasi, bukan ditulis di file itu. Perintahnya aman diulang: data yang sudah ada tidak digandakan dan tidak ditimpa, termasuk yang sudah kamu ubah. Tanggal booking dihitung dari hari seed pertama kali dijalankan. Data simulasi hanya untuk `APP_COUNTRY=ID` dan ditolak di production.

| Alamat | Isi |
| --- | --- |
| http://localhost:3000 | Website |
| http://localhost:8000 | API gateway, semua endpoint di `/api/v1` |
| http://localhost:8001 sampai 8005 | auth, space, booking, payment mock, inbox |
| http://localhost:8025 | Mailhog, email yang dikirim saat development |
| http://localhost:8086/admin | Payload (blog dan event), hanya dengan `COMPOSE_PROFILES=payload` |
| http://localhost:15672 | RabbitMQ Management |

Setiap service punya `GET /health`.

### Mengganti penyedia

Pembayaran, kode verifikasi, penyimpanan file, dan blog dipilih lewat `PAYMENT_PROVIDER`, `OTP_PROVIDER`, `STORAGE_PROVIDER`, dan `CMS_PROVIDER`. Bawaannya simulasi dan penyimpanan lokal, jadi tidak perlu akun apa pun. Untuk layanan sungguhan, isi kuncinya di `.env`; service menolak start kalau ada yang belum diisi. Rinciannya di [arsitektur](LOCKINSPACE_ARCHITECTURE.md).

```bash
curl http://localhost:8000/api/v1/config/public
```

### Negara pengunjung

Bagian ini hanya untuk `APP_DEPLOYMENT_MODE=global`, saat satu deployment melayani Indonesia, Australia, dan Jepang sekaligus. Dari localhost Anda dianggap berada di Indonesia. Untuk mencoba negara lain, isi `DEV_DEFAULT_COUNTRY=AU` atau `JP` di `.env`, lalu jalankan `docker compose up -d` lagi.

Di production, jalankan di belakang proxy yang mengisi negara pengunjung (misalnya Cloudflare) dan isi `TRUST_PROXY_HEADERS=true`. Port 3000, 8000, dan 8004 hanya dibuka untuk komputer itu sendiri (`BIND_ADDRESS=127.0.0.1`), jadi proxy-nya berjalan di mesin yang sama. Syarat dan pilihan database MaxMind ada di `.env.example`.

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
database/migrations/ pembuatan database tiap service
tests/integration/   integration test lintas service
docs/                DESIGN.md dan seed data
cms/                 Payload CMS untuk blog dan event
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

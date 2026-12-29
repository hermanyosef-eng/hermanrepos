# Laporan Audit Usability LockinSpace

- **Tanggal:** 27 Desember 2026
- **Versi:** `main` di commit `c8a05c6`, stack Docker lokal
- **Panduan:** `docs/USABILITY_AUDIT_SKILLS.MD`
- **Cakupan:** 261 kunjungan halaman sebagai guest, customer, owner, dan superadmin di Chrome (lebar 1280px dan 390px), pemeriksaan kode, dan percobaan beberapa form. Kode aplikasi tidak diubah.
- **Diuji lewat integration test di database test, tidak diklik langsung:** booking, refund, payout, dan blokir user. Semua test lulus.
- **Belum diuji:** halaman pembayaran, kamera QR, login Google/Apple, dan akun co-admin.

## 1. Ringkasan Eksekutif

- **Skor Usability Customer: 7/10.** Alur cari sampai pilih jadwal jelas, tetapi pembayaran yang terputus tidak bisa dilanjutkan dan password yang lupa tidak bisa di-reset.
- **Skor Usability Spaceowner: 7/10.** Dashboard dan form rapi, tetapi owner tidak bisa menonaktifkan space-nya sendiri.
- **Skor Usability Admin: 7/10.** Akses aman dan menu lengkap, tetapi payout yang menunggu tidak muncul di Ringkasan dan daftar space tidak bisa dicari.
- **Total Temuan Kritis:** 0 broken links | 4 fungsi tidak jalan.

Yang sudah baik:

- Tidak ada gambar rusak, error konsol, atau layout yang meluber di lebar HP (390px).
- Semua halaman admin menjawab 404 untuk selain admin. Halaman privat menjawab 403 untuk yang tidak berhak.

## 2. Daftar Broken Links & Fungsi Tidak Jalan

| No | Role | Halaman / File | Tipe | Detail Masalah | Solusi Perbaikan |
|---|---|---|---|---|---|
| 1 | Semua | `services/api-gateway/main.go` (`limiter`) | Bug Fungsi | Batas 300 request per menit dihitung dari alamat koneksi langsung, sehingga semua halaman yang dirender server berbagi satu jatah. Saat beranda dibuka 90 kali, 30 di antaranya tampil tanpa space, lalu halaman detail error 500. Di belakang CDN, batas login 10 per menit juga akan dibagi semua pengunjung. | Pakai IP pengunjung kalau proxy dipercaya, dan bebaskan request internal dari frontend lewat token internal. |
| 2 | Customer, Spaceowner | `/explore`, `ExploreClient.tsx` | API Mismatch | Backend mengirim 24 space per halaman, tetapi frontend tidak punya tombol halaman berikutnya. Space ke-25 dan seterusnya tidak muncul tanpa filter lain. Belum terasa karena baru ada 10 space. | Tambahkan tombol "Muat lagi" dan jumlah total dari backend. |
| 3 | Customer | `/my-bookings`, `BookingCard.tsx` | Bug Fungsi | Booking "Menunggu pembayaran" tidak punya tombol bayar, karena link pembayaran hanya dikirim sekali saat booking dibuat. Kalau tab tertutup, customer harus menunggu slot lepas (15 menit). | Tambahkan endpoint untuk mengambil ulang link dan tombol "Lanjutkan pembayaran". |
| 4 | Spaceowner | `/owner/analytics` dan `/owner/finance` | Bug Fungsi | Analitik menghitung per pemilik saat booking, Keuangan menghitung per space yang dimiliki sekarang. Di akun demo lama, Analitik menampilkan Rp160.000 dan Keuangan Rp0. Hanya terjadi kalau space pindah pemilik. | Pakai `owner_id` di keduanya. |

## 3. Laporan Improvement & Usability

| No | Role | Area / Halaman | Temuan UX / Apa yang Kurang | Prioritas | Rekomendasi Improvement |
|---|---|---|---|---|---|
| 1 | Semua | `/auth`, `/admin/login` | Tidak ada "Lupa password" di frontend maupun backend. | Tinggi | Reset lewat link email sekali pakai yang kedaluwarsa. |
| 2 | Spaceowner | `/owner/spaces` | Space tidak bisa dinonaktifkan sementara; hanya bisa mematikan room satu per satu. | Tinggi | Tombol jeda/aktifkan yang terpisah dari persetujuan admin. |
| 3 | Admin | `/admin` | "Perlu tindakan" tidak memuat payout. Saat audit ada 1 payout Rp500.000 menunggu dan tidak terlihat di sana. | Tinggi | Tambahkan baris payout menunggu. |
| 4 | Admin | `/admin/spaces` | "Turunkan" langsung menyembunyikan space tanpa konfirmasi. | Tinggi | Dialog konfirmasi dengan alasan untuk owner. |
| 5 | Semua | Permintaan pembatalan (`CancelResponse.tsx`) | Setuju atau tolak langsung diproses, padahal menyangkut refund. | Sedang | Konfirmasi yang menampilkan nominal refund. |
| 6 | Spaceowner | Rekening bank (`BankAccounts.tsx`) | Tombol X langsung melepas rekening payout. | Sedang | Dialog konfirmasi. |
| 7 | Admin | `/admin/spaces` | Tidak ada pencarian atau filter, dan daftar berhenti di 200 tanpa pemberitahuan. | Sedang | Pencarian, filter status, dan pagination. |
| 8 | Customer | Detail space di HP | Video dan 5 foto memenuhi layar pertama; nama space baru terlihat setelah di-scroll. | Sedang | Galeri geser, dengan nama dan harga di atas. |
| 9 | Customer | `/my-bookings` di HP | Satu kartu bisa berisi 8 tombol yang tampil hampir setara. | Sedang | Tampilkan QR dan pesan, sisanya di menu "Lainnya". |
| 10 | Customer | Banner beranda di HP | Teks di sisi kiri banner terpotong. | Sedang | Gambar khusus HP atau teks di luar gambar. |
| 11 | Spaceowner | `/owner/spaces/new` | Tidak ada peringatan saat meninggalkan form panjang yang belum disimpan. | Sedang | Pakai peringatan yang sudah ada di editor blog. |
| 12 | Semua | `/auth` | User yang sudah login masih melihat form login. | Rendah | Alihkan ke `/explore` atau halaman tujuan. |
| 13 | Spaceowner | `/owner/dashboard` kosong | Teks menyuruh membuka menu "Spaces saya", tanpa tombol. | Rendah | Tombol "Daftarkan space". |
| 14 | Semua | SEO | Tidak ada `sitemap.xml` dan `robots.txt`. | Rendah | Buat keduanya, tanpa memasukkan alamat admin. |

## 4. 3 Quick Wins (Paling Berdampak & Cepat Diperbaiki)

1. **Payout di Ringkasan admin:** ambil `/admin/payouts` di `frontend/src/app/admin/Overview.tsx`, hitung yang `PENDING`, lalu tambahkan satu baris.
2. **Konfirmasi untuk aksi berisiko:** pakai komponen `Modal` yang sudah ada di `SpacesAdmin.tsx`, `CancelResponse.tsx`, dan `BankAccounts.tsx`.
3. **"Muat lagi" di Explore:** backend sudah menerima `page`, jadi perubahannya terutama di `ExploreClient.tsx`.

## Saran Urutan Pengerjaan

1. Rate limit, karena bisa membuat situs error saat ramai.
2. Lanjutkan pembayaran di Booking saya.
3. "Muat lagi" di Explore.
4. Lupa password.

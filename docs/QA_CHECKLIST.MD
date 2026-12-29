# Checklist Verifikasi & Audit QA — LockinSpace

Dokumen ini melengkapi `backlogs.md` dengan daftar pengecekan *edge case*, keamanan, dan area yang **belum diuji** pada laporan audit sebelumnya (`c8a05c6`). Gunakan checklist ini saat QA manual maupun lewat **Claude Code**.

> **Status verifikasi (2026-12-28):** semua butir di bawah sudah diperiksa terhadap kode dan test otomatis (unit Go, 490 test frontend, dan test integrasi, semuanya lolos). Yang belum dicoba dengan pihak ketiga asli ditulis di barisnya.

---

## 1. Area Belum Diuji (Wajib Sebelum Launch)

- [x] **Halaman Pembayaran (`/checkout` / Payment Gateway)**
  - [x] Skenario sukses, gagal, dan kedaluwarsa (15 menit slot otomatis lepas).
    - Bukti: `TestApplyPayment`, `payment_test.go` (EXPIRED → gagal), `TestLanjutkanPembayaran`, `TestBatasBookingBelumDibayar`; `BOOKING_HOLD_MINUTES=15`. Diuji dengan payment-mock, belum dengan gateway asli.
  - [x] Uji *double-click* tombol bayar (pastikan ada *idempotency key*, tidak terjadi tagihan ganda).
    - Bukti: `TestBookingDikirimUlang` (4 permintaan bersamaan → 1 booking), `frontend/tests/booking-retry.test.tsx`.
  - [x] Pastikan webhook/callback pembayaran memverifikasi *signature* dari payment gateway.
    - Bukti: `TestWebhookTanpaSignature` (`401 INVALID_SIGNATURE`), `TestSignature`; `payment/payment.go:108`, `midtrans.go:49`, `xendit.go:29`.
- [x] **Check-in (QR Statis & Portal Staf)**
  - [x] Customer berhasil self check-in via scan kamera HP bawaan → `/checkin/[code]`.
    - Bukti: `TestCheckinLewatWeb`, `frontend/tests/web-checkin.test.tsx`. Scan dengan kamera HP sungguhan belum dicoba.
  - [x] Portal Staf (`/staff/checkin/[code]`) menolak PIN salah (`401`), memiliki rate limit, dan tidak membocorkan nominal uang/omzet.
    - Bukti: `TestCheckinLewatWeb` (`401 STAFF_PIN_WRONG`, respons tanpa price/amount/commission), `TestTebakanPINBersamaan` (terkunci setelah 10 kali salah), limiter gateway `main.go:170`.
  - [x] Reset PIN langsung menggagalkan akses menggunakan PIN lama.
    - Bukti: `TestCheckinLewatWeb`: setelah PIN diganti, token dan PIN lama ditolak `401`.
- [x] **Login Sosial (Google / Apple)**
  - [x] Login berhasil untuk user baru & user lama dengan email yang sama.
    - Bukti: `TestLoginOAuthSimulasi`, `TestOAuthAkunYangSudahAda`. Akun lama dihubungkan hanya kalau email-nya sudah terverifikasi; yang belum, dan akun admin, ditolak dengan sengaja. Diuji lewat simulasi, belum dengan kredensial Google/Apple asli.
  - [x] Pastikan redirect setelah login mengarah kembali ke halaman tujuan sebelumnya.
    - Bukti: `frontend/src/lib/oauth.ts:23` menyimpan `next`, `OAuthCallback.tsx:29` memakainya.
- [x] **Akun `co_admin` (RBAC)**
  - [x] Pastikan `co_admin` **tidak bisa** mengakses aksi khusus `superadmin` (mis. hapus permanen, ubah konfigurasi kritikal, kelola role admin).
    - Bukti: `TestAuthDanSeed` (co_admin tidak bisa mengedit/menonaktifkan superadmin), `TestInviteAdmin`, `TestAdminUpdateUser`, `TestKYCCoAdminDiputuskanSuperadmin`; tier komisi `handlers/finance.go:44`.

---

## 2. Edge Case & Keamanan dari Bug Kritis

- [x] **`[BUG-01]` Rate Limiter (`services/api-gateway/main.go`)**
  - [x] Header `X-Forwarded-For` hanya dipercaya dari *trusted proxy*/CDN (cegah *IP spoofing*).
    - Bukti: `security.go:145` hanya membaca hop terakhir dan hanya saat `TRUST_PROXY_HEADERS=true`; `TestAsalPengunjungTidakBisaDipalsukan`, `TestJatahPerPengunjung`.
  - [x] Request internal SSR dari Next.js menggunakan token internal yang aman dan tidak terekspos ke browser/client.
    - Bukti: `SSR_TOKEN` tanpa prefix `NEXT_PUBLIC_`, dibaca hanya di server (`frontend/src/lib/api.ts:29`), dibandingkan dengan `hmac.Equal` dan dibuang sebelum diteruskan (`security.go:172`); `TestSSRTidakDibatasi`.
- [x] **`[BUG-02]` Lanjutkan Pembayaran (`/my-bookings`)**
  - [x] Tombol **"Lanjutkan pembayaran"** hanya muncul jika status `PENDING` & belum kedaluwarsa.
    - Bukti: `frontend/tests/my-bookings.test.tsx:67` dan `:85`; backend `409 PAYMENT_CLOSED` di `TestLanjutkanPembayaran`.
  - [x] Terdapat *countdown timer* sisa waktu pembayaran (15 menit) sebelum slot dilepas otomatis.
    - Bukti: `BookingCard.tsx:41` (`useCountdown`), diuji di `my-bookings.test.tsx:78`.
- [x] **`[BUG-03]` Analitik vs Keuangan (`/owner/analytics` & `/owner/finance`)**
  - [x] Menggunakan `owner_id` saat transaksi sehingga histori pendapatan pemilik lama tetap utuh jika space berpindah kepemilikan.
    - Bukti: `repository/analytics.go:19,33,50` memakai `owner_id` booking; `TestKeuanganMengikutiPemilikSaatBooking`, `TestAnalyticsDanFinance`.
- [x] **`[BUG-04]` Pagination "Muat Lagi" (`/explore`)**
  - [x] Posisi scroll tidak lompat ke atas saat klik **"Muat lagi"**.
    - Bukti: `MoreSpaces.tsx` menambah kartu di tempat tanpa navigasi; `explore.test.tsx:356`. Belum dicek di browser sungguhan.
  - [x] Seluruh filter aktif (`min_duration`, `min_capacity`, `min_price`, `max_price`) tetap ikut terkirim pada halaman ke-2 dst.
    - Bukti: `MoreSpaces.tsx:34` memakai query yang sama dari `toQuery(filters)` lalu menambah `page`; `explore.test.tsx:367`.

---

## 3. Edge Case Fitur Baru & Konfirmasi

- [x] **`[UX-01]` Lupa Password**
  - [x] Pesan respons selalu generik (*"Jika email terdaftar, link reset telah dikirim"*) agar tidak membocorkan eksistensi email.
    - Bukti: `TestLupaPassword`: email tidak terdaftar tetap `200`.
  - [x] Token reset hanya bisa dipakai **1 kali**, memiliki waktu kedaluwarsa, dan diberi rate limit.
    - Bukti: `TestLupaPassword` (`410 RESET_EXPIRED` saat dipakai ulang), `passwords.go:18` (1 jam), limiter gateway `main.go:155`.
- [x] **`[UX-02]` Jeda / Nonaktifkan Space Sementara**
  - [x] Space yang dijeda hilang dari pencarian `/explore`, tetapi booking yang **sudah terkonfirmasi (`PAID`/`CONFIRMED`) tidak ikut batal**.
    - Bukti: `TestJedaSpace`, `TestRescheduleSaatSpaceDijeda`.
  - [x] Dialog konfirmasi memberi tahu owner jumlah booking aktif yang masih harus dilayani.
    - Bukti: `frontend/src/app/owner/spaces/PauseModal.tsx:19,35` (`pauseActive`).
- [x] **`[UX-04 & UX-05]` Dialog Konfirmasi dengan Alasan**
  - [x] Alasan yang diketik admin saat menurunkan space atau menolak pembatalan **tersimpan di database** dan **terkirim via notifikasi/email** ke owner/customer.
    - Bukti: `TestAlasanSpaceDiturunkan` (tabel `space_moderations`, email, notifikasi), `TestAlasanPenolakanPembatalan` (`response_note`, email).

---

## 4. Prompt Siap Pakai untuk Claude Code

Copy-paste prompt berikut ke **Claude Code** untuk melakukan pengecekan otomatis terhadap seluruh poin di atas:

```text
Tolong lakukan pengecekan keamanan, edge case, dan kesiapan fitur LockinSpace berdasarkan `docs/QA_CHECKLIST.md` dan `docs/backlogs.md`.
Fokus bahasa `id` dan `en` saja. Jangan ubah kode dulu—buatkan laporan singkat hasil pengecekan (PASS / FAIL / PERLU PERBAIKAN) beserta file dan nomor baris yang relevan.

Periksa secara berurutan:
1. `services/api-gateway/main.go`:
   - Apakah rate limiter rentan terhadap `X-Forwarded-For` spoofing?
   - Apakah request SSR dari frontend sudah dibedakan dengan aman dari request publik?
2. `booking-service` & `/my-bookings`:
   - Apakah ada endpoint untuk mengambil ulang link pembayaran aktif + sisa waktu (expiry)?
   - Apakah `/owner/analytics` dan `/owner/finance` sama-sama menghitung berdasarkan `owner_id` saat transaksi?
   - Apakah ada idempotency key / proteksi double-charge saat checkout?
3. `space-service` & `/explore`:
   - Apakah pagination `?page=` di `ExploreClient.tsx` mempertahankan filter aktif (`min_duration`, `min_capacity`, `min_price`, `max_price`)?
   - Apakah ada fitur jeda/nonaktifkan space oleh owner tanpa membatalkan booking `CONFIRMED`/`PAID`?
4. `auth-service` & RBAC:
   - Apakah sudah ada alur lupa password (token 1x pakai, expiry, pesan generik, rate limit)?
   - Apakah hak akses `co_admin` sudah terpisah tegas dari `superadmin`?
5. Check-in (QR Statis & Portal Staf):
   - Apakah endpoint Portal Staf menolak PIN salah (`401`), punya rate limit, dan tidak membocorkan data finansial?
6. Konfirmasi Modal Admin/Owner:
   - Apakah aksi berisiko (`SpacesAdmin.tsx`, `CancelResponse.tsx`, `BankAccounts.tsx`) sudah memiliki dialog konfirmasi dan menyimpan alasan ke DB?

Akhiri laporan dengan daftar prioritas file yang paling mendesak untuk diperbaiki.
```
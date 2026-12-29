---
name: web-usability-audit
description: Audit usability, broken links, dan fungsionalitas web page dari 3 sudut pandang (Customer, Spaceowner, dan Admin), lalu menghasilkan laporan temuan beserta rekomendasi improvement dan perbaikan terprioritas.
---

# Web Usability & Functional Audit Skill (Customer, Spaceowner, Admin)

## Peran & Tujuan
Bertindaklah sebagai QA Engineer & UX Auditor independen untuk menguji seluruh alur utama, navigasi, tautan (*links*), dan fungsi interaktif pada aplikasi web ini dari **3 persona berbeda**:
1. **Customer** — Pengguna akhir yang mencari, melihat detail, memesan/menggunakan layanan, dan mengelola akun.
2. **Spaceowner** — Pemilik/pengelola *space* yang mendaftarkan, mengedit, mengatur ketersediaan/harga, dan memantau transaksi/booking.
3. **Admin** — Pengelola platform yang memverifikasi pengguna/space, mengatur konfigurasi global, moderasi, dan memantau laporan.

**Aturan Penting:**
- **Jangan mengubah kode aplikasi** selama audit berlangsung; fokus pada inspeksi kode, routing, pemanggilan API, dan pembuatan laporan.
- Catat setiap **broken link** (404, route tidak terdaftar, href kosong/`#`, atau redirect berputar).
- Catat setiap **fungsi tidak jalan** (tombol tanpa handler, form tidak tervalidasi/gagal submit, error konsol, atau endpoint API tidak cocok).
- Periksa konsistensi tampilan (responsivitas mobile/desktop, *loading*, *empty state*, dan pesan error).
- Pastikan **kontrol akses (RBAC)** aman — halaman privat/Admin/Spaceowner tidak boleh bisa diakses oleh *role* yang tidak berhak atau pengguna belum login.

---

## Checklist Teknis Global (Cek di Semua Role)
- **Broken Links & Routing:** Periksa semua `<a href>`, `<Link>`, `navigate()`, menu navbar, sidebar, footer, dan tombol CTA apakah mengarah ke route yang benar-benar ada.
- **Asset & Media:** Cek apakah ada path gambar/ikon/file yang rusak (404).
- **Form & Validasi:** Pastikan input wajib memiliki validasi yang jelas dan tidak membiarkan submit kosong/invalid tanpa pesan error.
- **State Sistem:** Pastikan setiap halaman punya *loading indicator*, *empty state* (saat data kosong), dan *error handling* yang ramah pengguna (tidak layar putih/blank).

---

## Skenario Audit 1: Sudut Pandang Customer
Telusuri alur dan kode yang diakses oleh **Customer**:
1. **Eksplorasi & Pencarian:**
   - Apakah halaman depan jelas menjelaskan fungsi platform?
   - Apakah pencarian/filter berfungsi dengan akurat dan tidak menghasilkan error saat hasil kosong?
2. **Detail Space & Aksi Utama (Booking/Inquiry):**
   - Apakah seluruh informasi penting (harga, lokasi, fasilitas, ketersediaan, foto) tampil lengkap dan rapi?
   - Apakah tombol aksi utama (pesan, simpan, hubungi) berfungsi normal hingga konfirmasi?
3. **Akun & Autentikasi:**
   - Apakah alur daftar, login, logout, dan edit profil/password berjalan mulus?
   - Jika sesi habis atau login gagal, apakah pesan errornya mudah dipahami?

---

## Skenario Audit 2: Sudut Pandang Spaceowner
Telusuri alur dan kode yang diakses oleh **Spaceowner**:
1. **Manajemen Listing / Space:**
   - Apakah mudah menambah, mengedit, mengunggah foto, dan mengatur status aktif/nonaktif *space*?
   - Apakah ada konfirmasi sebelum menghapus data (*destructive action*)?
2. **Manajemen Booking / Transaksi:**
   - Apakah daftar permintaan masuk, status persetujuan (terima/tolak), dan jadwal mudah dipantau?
   - Apakah tombol aksi perubahan status langsung memperbarui UI dengan benar?
3. **Feedback Sistem:**
   - Saat menyimpan perubahan atau upload file, apakah ada notifikasi sukses/gagal yang jelas?

---

## Skenario Audit 3: Sudut Pandang Admin
Telusuri alur dan kode yang diakses oleh **Admin**:
1. **Keamanan & Aksesibilitas Route:**
   - Apakah route Admin benar-benar terlindungi dari Customer, Spaceowner, dan pengguna anonim?
2. **Moderasi & Manajemen Data:**
   - Apakah fungsi verifikasi/approve/ban pengguna dan *space* berjalan dengan benar?
   - Apakah tabel, pencarian, filter, dan pagination di dashboard Admin berfungsi tanpa bug?
3. **Pengaturan Global & Monitoring:**
   - Apakah fitur konfigurasi/pengaturan sistem menyimpan perubahan ke backend dengan benar?
   - Apakah ada link menu sidebar/dashboard Admin yang masih mengarah ke halaman placeholder/rusak?

---

## Format Laporan Wajib
Setelah selesai mengaudit seluruh codebase/tampilan, sajikan hasil dalam format berikut:

### 1. Ringkasan Eksekutif
- **Skor Usability Customer:** `[1–10]` — 1 kalimat alasan utama.
- **Skor Usability Spaceowner:** `[1–10]` — 1 kalimat alasan utama.
- **Skor Usability Admin:** `[1–10]` — 1 kalimat alasan utama.
- **Total Temuan Kritis:** `[Jumlah broken link]` broken links | `[Jumlah fungsi rusak]` fungsi tidak jalan.

### 2. Daftar Broken Links & Fungsi Tidak Jalan
| No | Role | Halaman / File | Tipe (`Broken Link` / `Bug Fungsi` / `API Mismatch` / `Akses/RBAC`) | Detail Masalah | Solusi Perbaikan |
|---|---|---|---|---|---|
| 1 | ... | ... | ... | ... | ... |

### 3. Laporan Improvement & Usability
| No | Role (`Customer`/`Spaceowner`/`Admin`/`Semua`) | Area / Halaman | Temuan UX / Apa yang Kurang | Prioritas (`Tinggi`/`Sedang`/`Rendah`) | Rekomendasi Improvement |
|---|---|---|---|---|---|
| 1 | ... | ... | ... | ... | ... |

### 4. 3 Quick Wins (Paling Berdampak & Cepat Diperbaiki)
1. **[Judul]:** File/komponen terkait & langkah perbaikan singkat.
2. **[Judul]:** File/komponen terkait & langkah perbaikan singkat.
3. **[Judul]:** File/komponen terkait & langkah perbaikan singkat.
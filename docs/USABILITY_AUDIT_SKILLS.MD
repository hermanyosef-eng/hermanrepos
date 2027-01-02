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

## Checklist Tambahan (Audit Lanjutan)
Dari `docs/USABILITY_ADD_ON`, ditambah bagian B untuk area yang belum tercakup. Nama rute dan field di bawah adalah
yang diharapkan; kalau kode memakai nama lain, catat bedanya, dan laporkan sebagai temuan hanya kalau fungsinya tidak ada.

## A1. Visual Hierarchy & Landing Page ("Live Metro")
- [ ] **Container Alignment:** Verify all landing sections (`Most booked`, `Most viewed`, `Top rated`, `Ecosystem`, `Experiences`) share the exact same container width (`max-w-7xl mx-auto px-6`) with zero dead whitespace on the right side.
- [ ] **Live Metro Tiles:** Check that tiles lock together tightly without gaps, even when a section has fewer items (e.g., 2 items in `Top rated`).
- [ ] **Motion & Controls:** Confirm auto-slide/crossfade is staggered, pauses on hover/touch, respects `prefers-reduced-motion`, and still provides manual navigation arrows or `"View all →"`.
- [ ] **Clean Visuals:** No dark muddy overlays or neon pill clutter covering photos. Text inside tiles remains readable (bottom scrim only) and rating badges stay clean.
- [ ] **Routing:** Clicking any venue tile routes cleanly to its detail page or `/explore`.

## A2. Spaces vs. Events vs. Experiences (Mental Model Test)
- [ ] **Clear Distinction:** Can a first-time user tell the difference within 5 seconds?
  - **Space** = Hourly physical room rental (`/explore`)
  - **Event** = One-time ticketed happening on a fixed date (`/events`)
  - **Experience** = Multi-stop guided route (`A → B → C`) with recurring schedules (`/experiences`)
- [ ] **Experience Detail Page (`/experiences/[slug]`):**
  - Displays visual timeline itinerary (`A → B → C`), stay duration, transport mode, activity level, meeting point, and included/excluded items.
  - Booking card supports switching between `Open Session` (per person) and `Private Group` (per group) with live calendar slots.
- [ ] **4-Step Creation Wizard (`/host/experiences/create`):**
  - Validates minimum **2 stops** (`START` and `END`/`STOP`) before allowing submission.
  - Allows saving as `DRAFT` between steps without losing route stops.
  - `linked_space_id` is **optional** (must work smoothly for independent tour guides using public meeting points).

## A3. Partner Capabilities & Roles (Business Logic Audit)
- [ ] **No Space-Owner Lock-in:** Confirm an independent Tour Guide, EO, or Community Leader can host an Event or Experience **without** owning a physical space (`can_list_spaces == false`).
- [ ] **Sidebar Visibility:** Partner dashboard menus adapt strictly to enabled capabilities (`Spaces`, `Events`, `Experiences`).
- [ ] **KYC Gate:** Unverified partners can save drafts, but publishing requires `is_kyc_verified == true`.

## A4. Community Hub & Governance (`/community`)
- [ ] **Creation Rule:** Submitting a new community for admin approval is blocked if `member_count < 2` (clear error feedback shown in UI and enforced in backend).
- [ ] **Join with Message:** Clicking `"Request to Join"` opens a message modal, saves `status = PENDING`, and changes the button to `"Request Pending"`.
- [ ] **Leader Management (`/community/[slug]/manage`):**
  - Only `FOUNDER` / `LEADER` of that community can see and access the panel.
  - Approve/Reject actions immediately update the member list and show/hide the applicant's `join_message`.
  - Promoting a member to `LEADER` works and unlocks community Event/Experience creation.
- [ ] **Inbox & External Webhooks:** Non-approved members cannot access `inbox-service` threads. Discord/Slack webhook URL validation prevents invalid URLs and fails gracefully without blocking the join request.

## A5. Security & Data Privacy (KTP Verification)
- [ ] **No Public URLs:** KTP files must **never** be exposed via static folders, S3 public URLs, or unauthenticated endpoints.
- [ ] **Encryption at Rest:** Verify uploads pass through `auth-service/internal/security/crypto.go` (AES-256-GCM) before storage, using env keys (`KTP_ENCRYPTION_KEY`, `NIK_HASH_PEPPER`).
- [ ] **Audit Logging & Watermark:** Every admin KTP view writes to `ktp_access_logs`, streams with `Cache-Control: no-store`, and displays a non-selectable watermark with admin email + date.

## A6. Forms, Edge States & Responsiveness
- [ ] **Empty States:** What happens when a search returns 0 results, a host has no slots open, or a community has 0 pending requests? Ensure helpful empty states and clear CTAs exist.
- [ ] **Mobile Usability (375px width):** No horizontal overflow, clipped cards, overlapping sticky booking bars, or untappable buttons (`min-h-[44px]`).
- [ ] **Transparency in Pricing:** Checkout clearly separates `Base Price`, `Add-ons`, `Platform Fee`, and `Tax` (only shown when enabled).

## B1. Uang: Booking, Pembayaran, Saldo, Payout
- [ ] Tidak ada double booking; harga, voucher, add-on, denda, dan pajak dihitung di backend, bukan dari input client.
- [ ] Bayar bisa dilanjutkan setelah tab tertutup; webhook pembayaran ganda atau terlambat tidak menggandakan saldo.
- [ ] Refund, komplain, reschedule, dan payout H+3 konsisten; saldo tidak bisa minus; aksi uang meminta PIN.
- [ ] Tiket event dan experience: kuota tidak terlampaui, QR hanya sekali pakai.

## B2. Akun dan Sesi
- [ ] Register, login, OTP, lupa password, logout, dan remember me.
- [ ] Admin hanya satu device; superadmin tidak bisa dibuat atau dinonaktifkan dari aplikasi.
- [ ] Rate limit pada login, OTP, PIN, tiket, dan upload.
- [ ] Hapus akun menghapus data pribadi di semua database (auth, booking, space, inbox, cms).

## B3. Akses Data (IDOR)
- [ ] Setiap endpoint dengan ID memeriksa pemiliknya; rute `/internal/*` tidak bisa diakses dari luar.
- [ ] Unggahan divalidasi jenis dan ukurannya; Markdown/HTML disanitasi; tidak ada SSRF lewat URL dari user.

## B4. Bahasa, Tema, dan Aksesibilitas
- [ ] 9 bahasa tanpa teks yang belum diterjemahkan atau pesan error backend yang lolos; Arab tampil RTL.
- [ ] Light dan dark mode terbaca (`docs/DESIGN.md`); fokus keyboard terlihat; form berlabel; dialog bisa ditutup dengan Escape.

## B5. Ketahanan
- [ ] Saat `ocr-service`, `cms`, `inbox-service`, atau RabbitMQ mati, halaman lain tetap jalan dan pesannya jelas.
- [ ] Privacy tetap tampil dari salinan Redis.
- [ ] PWA tidak menyimpan data pribadi di cache.

## Format Laporan: Tabel Prioritas
Setiap temuan masuk satu tabel, diurutkan dari yang paling berat. Temuan harus sudah diperiksa: sebutkan `file:baris`
atau rute yang dicoba, dan tandai yang hanya disimpulkan dari kode.

| Severity | Area / Route | Problem Found | User Impact | Recommended Fix |
|---|---|---|---|---|
| `CRITICAL` / `HIGH` / `MEDIUM` / `LOW` | ... | ... | ... | ... |

- `CRITICAL`: uang atau data pribadi bisa bocor atau hilang, atau alur utama mati.
- `HIGH`: fitur utama rusak atau aturan bisnis bisa dilewati.
- `MEDIUM`: mengganggu, tetapi ada jalan lain.
- `LOW`: kerapian.

## Ringkasan Laporan
Sebelum tabel: skor usability Customer, Spaceowner, dan Admin (1–10, satu kalimat alasan), jumlah temuan per
severity, apa yang diuji dan belum diuji, serta 3 perbaikan tercepat yang paling berdampak.

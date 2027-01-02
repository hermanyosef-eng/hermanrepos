# Rencana Perbaikan Audit (2 Januari 2027)

> **Status 3 Januari 2027:** sudah diperbaiki dan ada di `main`, kecuali temuan 36 (sengaja dilewati). Belum tuntas: 34 (webhook yang gagal belum diulang), 42 (hanya pesan yang bisa muncul dari isian pengguna), dan 46 (`npm audit` di `cms` masih melaporkan 4 high dan 6 moderate).

Nomor temuan mengacu ke `docs/USABILITY_AUDIT_REPORT.md`. Urutan dari CRITICAL ke LOW.

**Cara kerja tiap tahap:** branch sendiri, test, commit, merge `--no-ff` ke `main`, push, rebuild Docker, cek di browser, cek CI.

## Keputusan

| Hal | Keputusan |
|---|---|
| Booking berdiskon last-minute | Tidak bisa di-reschedule. |
| Saldo di gateway asli | Tetap bisa dipakai membayar. |
| Batal dan reschedule | Wajib PIN. |
| Experience | Minimal 2 titik, ditambah lama singgah, transportasi, tingkat aktivitas. Form tetap satu halaman. |
| Draf event (36) | Tidak dikerjakan; pengecekan KYC saat persetujuan sudah menjaga. |

## Tahap 1: tambah jam dan pembayaran (CRITICAL, HIGH)

- [x] **1** Tagihan tambah jam tidak bisa dibayar ganda: begitu jadwal berubah, tagihan jadwal lain dibatalkan; yang telanjur dibayar dikembalikan.
- [x] **2** Reschedule membatalkan tagihan tambah jam yang belum dibayar.
- [x] **3** Daftar metode bayar diambil dari `GET /bookings/methods`.
- [x] **4** Cek bentrok sebelum menagih; "sukses" hanya kalau status PAID.
- [x] **5** Rincian harga lewat `POST /bookings/:id/extend/calculate` sebelum bayar.

## Tahap 2: keamanan dan data pribadi (HIGH)

- [x] **6** `/inbox`, `/my-communities`, rute privat `/communities` masuk `isPrivate` di gateway.
- [x] **7** Riwayat akun tidak menyimpan nilai data pribadi; baris lama dibersihkan lewat migrasi.
- [x] **8** Link grup komunitas hanya untuk anggota yang disetujui.
- [x] **9** Akun host dengan tiket berbayar mendatang tidak bisa dihapus; listing dijeda saat dinonaktifkan.

## Tahap 3: reschedule, pembatalan, refund (MEDIUM)

- [x] **10** Booking berdiskon tidak bisa di-reschedule.
- [x] **11** Selisih harga reschedule tampil sebelum konfirmasi.
- [x] **12** Permintaan batal yang tidak dijawab naik ke admin.
- [x] **13** Refund saldo per peristiwa, bukan sekali per booking.
- [x] **14** Saldo bisa dipakai membayar di gateway asli.
- [x] **15** Tamu experience bisa komplain kalau host tidak datang.

## Tahap 4: komunitas, hapus akun, form (MEDIUM)

- [x] **16** Anggota yang dikeluarkan tidak bisa masuk lagi dengan kode lama.
- [x] **17** Ganti link komunitas tidak mengubah link yang sudah dimoderasi.
- [x] **18** Komunitas tanpa pengelola tidak tetap tayang.
- [x] **19** Anonimisasi data di `inbox_db`, `space_db`, `booking_db`. Data tagihan dan rekening payout tetap disimpan karena catatan pajak dan keuangan.
- [x] **20** Foto portofolio ikut terhapus dari penyimpanan.
- [x] **21** Kepemimpinan komunitas dicek ulang saat persetujuan acara.
- [x] **22** Konfirmasi sebelum aksi hapus.
- [x] **23** Isian form tidak hilang saat gagal.
- [x] **27** Grup inbox bisa dibuka untuk komunitas yang belum tayang.
- [x] **28** Tombol Discord/Slack tetap ada saat inbox mati.

## Tahap 5: terjemahan, tampilan, experience (MEDIUM)

- [x] **24** Lengkapi terjemahan ar, de, fr, ja, zh, zh-TW dan test kelengkapannya.
- [x] **25** `/admin/spaces` tidak meluber di HP.
- [x] **26** Link tiket event yang dibatalkan tidak 404.
- [x] **29** Itinerary experience dilengkapi.
- [x] **30** Experience di beranda; Komunitas mudah ditemukan di HP.
- [x] **31** Isian jadwal setengah lengkap ditolak.

## Tahap 6: sisanya (LOW)

- [x] **32** Demote leader. **33** Panel tetap jalan saat booking mati. **34** Kabar permintaan gabung tidak hilang.
- [x] **35** `KYC_AUTO_VERIFY` ditolak di production. **37** Sweeper booking kedaluwarsa. **38** PIN untuk batal dan reschedule.
- [x] **39** Empty state *Booking saya*. **40** Link login dengan `next`. **41** State gagal di kartu experience.
- [x] **42** Terjemahan pesan validasi. **43** Target sentuh 44px. **44** Konfirmasi dan pesan sukses.
- [x] **45** Tamu diarahkan ke login, bukan 403. **46** Dependensi `cms`.

Catatan tahap 6: 34 baru menjamin notifikasi di aplikasi; webhook yang gagal belum diulang. 42 hanya pesan yang bisa muncul dari isian pengguna.

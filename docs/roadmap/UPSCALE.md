# Rencana Upscale (UPS-01 sampai UPS-08)

Item ada di [BACKLOGS.MD](../BACKLOGS.MD). **Status: rencana, belum ada yang dikerjakan.**

## Ringkasan dan urutan yang disarankan

| Urutan | Item | Sudah ada | Yang kurang | Ukuran |
| :-- | :-- | :-- | :-- | :-- |
| 1 | UPS-06 Status operasional | Jeda listing, blokir jadwal (`room_blackouts`) | Status per ruangan, alasan, estimasi selesai, label di katalog | Kecil |
| 2 | UPS-04 Invoice B2B | Nomor invoice otomatis, kwitansi PDF dengan pajak | Data perusahaan/NPWP, kirim lewat email | Kecil |
| 3 | UPS-01 Harga dinamis | Satu harga per jam per ruangan | Aturan harga, hitung per jam, tampilan harga per slot | Besar |
| 4 | UPS-03 Waitlist | Notifikasi, email, pekerja berkala | Antrean dan pemicu | Sedang |
| 5 | UPS-02 Paket jam | Saldo dengan PIN, pencairan ke owner | Produk paket, saldo jam, kedaluwarsa | Besar |
| 6 | UPS-05 Patungan | Simulasi QRIS/VA/kartu, refund | Pembayaran sebagian, batas waktu, refund per orang | Besar |
| 7 | UPS-07 Google Calendar | Ekspor `.ics` per ruangan | Impor jadwal sibuk, atau OAuth 2 arah | Sedang–besar |
| 8 | UPS-08 TTLock | Check-in QR dan PIN staf | Akun TTLock, pembuat kode sementara | Sedang |

UPS-06 dan UPS-04 didahulukan karena kecil dan fondasinya sudah ada. Kalau pendapatan lebih mendesak, mulai langsung dari UPS-01.

Berlaku untuk semua item: 9 bahasa, light dan dark, sesuai `docs/DESIGN.md`, unit dan integration test, serta teks Privacy/FAQ kalau ada uang atau data baru. Status yang di backlog disebut `PAID` di kode bernama `CONFIRMED`.

## UPS-06 Status operasional
- Kolom per ruangan di `space_db`: status (`AVAILABLE`, `MAINTENANCE`, `CLOSED`), catatan, mulai, estimasi selesai.
- Selama periodenya, booking dan reschedule ditolak backend; tanpa estimasi selesai berarti tertutup sampai diubah.
- Label di `/explore` dan `/spaces/[slug]`; owner mengubahnya di `/owner/spaces`.
- Booking yang sudah dibayar di periode itu **tidak dibatalkan otomatis**. Owner diberi daftarnya dan memakai alur pembatalan yang ada.
- Blokir jadwal per jam tetap dipakai untuk penutupan singkat.

## UPS-04 Invoice B2B
- Isian opsional nama perusahaan, NPWP, dan alamat; disimpan per booking saat invoice dibuat.
- Kwitansi PDF yang ada ditambah blok pembeli, lalu dilampirkan di email setelah lunas.
- Data perusahaan bisa diisi atau diperbaiki sampai H+7, dan setiap perubahan masuk riwayat.
- Ini kwitansi untuk reimburse, **bukan faktur pajak resmi** (e-Faktur butuh integrasi DJP).

## UPS-01 Harga dinamis
- Aturan per ruangan: hari, jam mulai–selesai, naik/turun persen. Ditambah diskon last-minute (H-0 atau H-1).
- Harga dihitung per jam lalu dijumlahkan, menggantikan `models.Subtotal`. Rinciannya disimpan di booking.
- Kalau dua aturan mengenai jam yang sama, yang paling atas menang. Last-minute dihitung sesudahnya.
- Halaman detail menampilkan harga tiap slot; checkout memakai angka dari backend.
- **Reschedule:** sekarang harga tidak dihitung ulang, sehingga booking jam sepi bisa dipindah ke jam sibuk. Harus ditutup bersamaan.

## UPS-03 Waitlist
- Customer mendaftar untuk ruangan, tanggal, dan rentang jam.
- Pekerja berkala memeriksa slot yang sudah kosong (pembatalan, reschedule, tagihan hangus, blokir dicabut).
- Antrean pertama diberi tahu; kalau 30 menit tidak dibooking, lanjut ke berikutnya. Slot tidak dikunci.
- Entri hangus otomatis setelah jadwalnya lewat.

## UPS-02 Paket jam
- Owner membuat paket: ruangan, jumlah jam, harga, masa berlaku.
- Customer membeli, lalu memakai jamnya saat checkout. Pemotongan jam dan pembuatan booking dalam satu transaksi.
- Pembatalan mengembalikan jam, bukan uang.
- Bagian owner cair per sesi yang selesai (mengikuti aturan 3 hari), bukan saat paket dibeli.

## UPS-05 Patungan
- Pemesan membagi tagihan dan membagikan link. Anggota membayar tanpa harus punya akun.
- Slot dikunci sampai batas waktu; hanya untuk booking yang jadwalnya masih jauh.
- `CONFIRMED` hanya setelah lunas semua. Lewat batas: pemesan bisa melunasi sisanya, kalau tidak booking batal dan tiap orang direfund ke metode asalnya.
- Link memakai token acak, dan jumlah yang dibayar dikunci di server.

## UPS-07 Google Calendar
Dua pilihan:
- **A. iCal dulu (disarankan):** owner menempel alamat iCal rahasia kalendernya. Sistem menariknya tiap 15 menit dan menjadikannya blokir jadwal. Booking kita sudah bisa dilanggan lewat `.ics`. Tidak perlu verifikasi Google, tetapi ada jeda.
- **B. OAuth 2 arah:** hampir seketika, tetapi izin kalender perlu verifikasi aplikasi oleh Google sebelum dipakai publik, token harus disimpan terenkripsi, dan butuh domain publik.

Untuk A, alamat yang ditarik server wajib dibatasi ke host kalender yang dikenal (mencegah SSRF).

## UPS-08 TTLock
- Butuh akun developer TTLock dan kunci fisik untuk uji. Dikerjakan dulu dengan simulasi di balik satu antarmuka, seperti payment mock.
- Kode dibuat setelah lunas, berlaku selama jam sewa, hanya tampil di halaman check-in pada rentang itu.
- Reschedule dan pembatalan mencabut kode lama.
- Kemampuan API (perlu gateway atau tidak) dicek ke dokumentasi TTLock sebelum dikerjakan.

## Keputusan yang dibutuhkan
| # | Pertanyaan | Usulan |
| :-- | :-- | :-- |
| K1 | Reschedule ke jam yang lebih mahal? | Ditolak; ke jam yang sama atau lebih murah boleh, tanpa pengembalian selisih |
| K2 | Voucher boleh ditumpuk dengan last-minute? | Tidak; dipakai yang potongannya lebih besar |
| K3 | Sisa jam paket yang kedaluwarsa? | Hangus, bagiannya cair ke owner dipotong komisi, dan ditulis jelas sebelum membeli |
| K4 | Batas waktu patungan? | 24 jam, hanya untuk jadwal minimal 3 hari lagi |
| K5 | Google Calendar: A atau B? | A |
| K6 | TTLock: sudah punya kuncinya? | Kalau belum, simulasi dulu |

# Rencana Upscale (UPS-01 sampai UPS-08)

Item ada di [BACKLOGS.MD](../BACKLOGS.MD). **Status: UPS-04, UPS-05, UPS-06, UPS-08, dan UPS-01 selesai; UPS-02, UPS-03, dan UPS-07 belum.**

## Ringkasan dan urutan yang disarankan

| Urutan | Item | Sudah ada | Yang kurang | Ukuran |
| :-- | :-- | :-- | :-- | :-- |
| 1 | UPS-06 Status operasional | Jeda listing, blokir jadwal (`room_blackouts`) | Status per ruangan, alasan, estimasi selesai, label di katalog | Kecil |
| 2 | UPS-04 Invoice B2B | Nomor invoice otomatis, kwitansi PDF dengan pajak | Data perusahaan/NPWP, kirim lewat email | Kecil |
| 3 | UPS-01 Harga dinamis | Satu harga per jam per ruangan | Aturan harga, harga per slot, **bayar selisih** | Besar |
| 4 | UPS-03 Waitlist | Notifikasi, email, pekerja berkala | Antrean dan pemicu | Sedang |
| 5 | UPS-02 Paket jam dan tambah jam | Saldo dengan PIN, pencairan ke owner | Produk paket, saldo jam, perpanjang booking | Besar |
| 6 | UPS-05 Patungan | Total booking | Kalkulator split bill dan tombol bagikan | Kecil |
| 7 | UPS-07 Kalender | Ekspor `.ics` per ruangan | Impor iCal, siap untuk sync Google | Sedang |
| 8 | UPS-08 Kode pintu | Check-in QR dan PIN staf | Catatan akses dari owner di bukti booking | Kecil |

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
- Kalau dua aturan mengenai jam yang sama, yang paling atas menang.
- **Hanya satu potongan:** voucher dan last-minute tidak ditumpuk; dipakai yang potongannya lebih besar.
- Halaman detail menampilkan harga tiap slot; checkout memakai angka dari backend.
- **Reschedule:** pindah ke jadwal yang lebih mahal wajib membayar selisihnya dulu; jadwal lama tetap berlaku sampai lunas. Pindah ke yang lebih murah boleh, selisihnya tidak dikembalikan.
- Pembayaran selisih ini dipakai juga oleh "tambah jam" (UPS-02).

## UPS-03 Waitlist
- Customer mendaftar untuk ruangan, tanggal, dan rentang jam.
- Pekerja berkala memeriksa slot yang sudah kosong (pembatalan, reschedule, tagihan hangus, blokir dicabut).
- Antrean pertama diberi tahu; kalau 30 menit tidak dibooking, lanjut ke berikutnya. Slot tidak dikunci.
- Entri hangus otomatis setelah jadwalnya lewat.

## UPS-02 Paket jam dan tambah jam
- Owner membuat paket: ruangan, jumlah jam, harga, masa berlaku.
- Customer membeli, lalu memakai jamnya saat checkout. Pemotongan jam dan pembuatan booking dalam satu transaksi.
- Yang sudah dibayar tidak dikembalikan: sisa jam yang tidak dipakai hangus, dan ini ditulis jelas sebelum membeli.
- Pembatalan booking dari paket mengembalikan jam, bukan uang.
- Bagian owner cair per sesi yang selesai (aturan 3 hari); sisa paket yang hangus cair saat kedaluwarsa, dipotong komisi.
- **Keputusan 1 Jan 2027:**
  - Jam paket berlaku di semua jam; owner boleh membatasi paket ke hari dan jam tertentu.
  - Pajak dan biaya admin dikenakan sekali saat membeli paket. Booking dengan jam paket tidak kena lagi. Add-on atau tambah jam yang dibayar lewat sistem tetap kena pajak (penjualan baru), tanpa biaya admin.
  - Booking yang dibatalkan owner atau admin: jamnya kembali, dan sisa yang tidak bisa dipakai karena itu di-refund ke saldo customer.
- **Tambah jam:** booking bisa diperpanjang kalau slot sesudahnya kosong, dibayar dengan jam paket atau harga normal. Di luar itu customer boleh berunding langsung dengan spaceowner, tanpa dicatat sistem.

## UPS-05 Patungan: kalkulator split bill
Seperti fitur split bill di GoPay/ShopeePay.
- Pemesan **membayar penuh dulu**; status booking tidak bergantung pada patungan.
- Kalkulator: total booking dibagi rata ke jumlah orang, atau nominal per orang diubah sendiri, dengan sisa yang belum terbagi terlihat.
- Hasilnya bisa disalin atau dibagikan sebagai teks. Pembayaran antar teman lewat transfer atau e-wallet masing-masing, di luar aplikasi.
- Tidak ada link pembayaran, saldo, atau refund baru.

## UPS-07 Kalender
- **Tahap ini, impor:** owner menempel alamat iCal rahasia kalendernya. Sistem menariknya tiap 15 menit dan menjadikannya blokir jadwal. Booking kita sudah bisa dilanggan lewat `.ics`.
- Alamat yang ditarik server dibatasi ke host kalender yang dikenal (mencegah SSRF).
- **Disiapkan untuk sync:** blokir jadwal diberi kolom sumber dan ID acara luar, dan koneksi kalender disimpan terpisah, supaya sync Google tinggal menambah satu sumber.
- Login Google yang ada tidak otomatis memberi akses kalender. Sync nanti meminta izin tersendiri dari owner, perlu verifikasi aplikasi oleh Google, domain publik, dan token terenkripsi.

## UPS-08 Kode pintu (TTLock, Tuya, atau lainnya)
- Tanpa API. Owner mengatur kunci pintunya sendiri.
- Owner menulis catatan akses (kode pintu, petunjuk masuk): bawaan per ruangan, bisa diganti per booking.
- Hanya tampil bagi pemesan yang sudah lunas, di detail booking dan bukti booking; tidak pernah di halaman publik. Booking yang batal tidak menampilkannya lagi.
- Pemesan diberi notifikasi kalau catatannya diisi atau diubah.

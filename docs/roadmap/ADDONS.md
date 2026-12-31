# Rencana kerja: Add-ons (ADD-01 sampai ADD-03)

Aturan produk ada di [ROADMAP_ADDONS.md](../ROADMAP_ADDONS.md). Dokumen ini berisi langkah pengerjaannya di kode. **Status: ADD-01 sampai ADD-03 selesai.** Tagihan susulan ada di `booking_charges` dan dilebur ke booking saat lunas; dipakai juga untuk selisih harga (UPS-01). Endpoint owner memakai awalan `/api/v1/provider/`, dan item pesanan disimpan di `booking_addons`. Item bayar di lokasi hanya daftar menu: tidak bisa dipesan dan tidak dicatat di booking.

## ADD-01 Katalog owner
Semua di `space-service`.
- Tabel `addons` dan `space_addons` (stok dan harga khusus per space), riwayat perubahan seperti tabel lain.
- Endpoint: `GET/POST /api/v1/owner/addons`, `PATCH /api/v1/owner/addons/:id`, `PUT /api/v1/owner/spaces/:id/addons`, publik `GET /api/v1/spaces/:slug/addons`.
- Gambar lewat unggahan media yang sudah ada. Nama dan deskripsi diperiksa filter kontak seperti nama ruangan.
- UI: `/owner/addons` dan bagian "Add-on" di halaman ruangan space.
- Selesai jika: satu item bisa ditautkan ke dua space dengan stok berbeda, dan owner lain tidak bisa melihat atau mengubahnya.

## ADD-02 Add-on saat checkout
Terutama `booking-service`.
1. Tabel `addon_orders` dan `addon_order_items`. Klien hanya mengirim `addon_id` dan jumlah; harga diambil server.
2. Harga (`models.Calculate`): voucher hanya memotong sewa; add-on ditambahkan sesudahnya, kena pajak dan komisi.
3. Tier komisi (`revenue30`): nilai add-on ikut dihitung ke pendapatan 30 hari.
4. Stok: dipesan dalam transaksi yang sama dengan booking; dilepas saat tagihan hangus atau batal. Barang sewaan dihitung dari jadwal yang bertabrakan.
5. Pembatalan: denda dihitung dari sewa setelah diskon **ditambah nilai add-on** (`Settle`); pembatalan oleh owner atau admin tetap tanpa denda.
6. Uang add-on cair bersamaan dengan uang booking (aturan `releaseAt` yang sama, ditahan kalau ada komplain). Pencairan, kwitansi, laporan owner dan admin menampilkan baris add-on.
7. Voucher owner berhadiah item gratis: item masuk pesanan dengan harga 0, stok tetap berkurang.
- Selesai jika: integration test membuktikan total, komisi, refund, dan stok benar, termasuk dua pemesan yang berebut stok terakhir.

## ADD-03 Pesan dari booking dan saat check-in
- Tagihan tambahan per pesanan. Simulasi pembayaran sekarang memakai `booking_id` sebagai kunci tagihan dan refund, jadi perlu kunci per tagihan. Ini dipakai juga oleh UPS-01 (bayar selisih) dan UPS-02 (tambah jam).
- Batas pesan: 30 menit sebelum sesi berakhir, diperiksa server.
- Antrean pesanan owner (`ORDERED`, `SERVED`, `REJECTED`); ditolak berarti refund otomatis dan stok kembali.
- Pesanan susulan harus lunas dulu. Uangnya tidak cair sendiri: ikut jadwal pencairan booking-nya.
- Komplain memperhitungkan pesanan susulan.

## Urutan pengerjaan
UPS-05 → ADD-01 → ADD-02 → tagihan tambahan (UPS-01 bersama ADD-03) → UPS-02 → UPS-03 → UPS-07.

## Yang perlu diperhatikan
- ADD-02 mengubah hitungan uang. Dikerjakan di branch sendiri, dan booking tanpa add-on harus menghasilkan angka yang sama persis dengan sekarang.
- Teks baru dalam 9 bahasa; Privacy/FAQ ditambah saat ADD-02.

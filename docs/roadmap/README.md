# Rencana Roadmap per Fase

Rincian dari [`../ROADMAP.md`](../ROADMAP.md). Satu fase dikerjakan sampai selesai, dicoba, baru fase berikutnya dimulai.

| Fase | Dokumen | Isi | Bergantung pada |
| :-- | :-- | :-- | :-- |
| 1 | [FASE-1-PROMO.md](FASE-1-PROMO.md) | `/promo` dari voucher yang sudah ada | tidak ada |
| 2 | [FASE-2-EVENTS.md](FASE-2-EVENTS.md) | `/events`, kalender event publik | navigasi dari Fase 1 |
| 3 | [FASE-3-TALENT.md](FASE-3-TALENT.md) | `/talent` dan dashboard talent | navigasi dari Fase 1 |

**Status prasyarat:** task P0 dan P1 di `BACKLOGS.MD` sudah selesai. Yang belum hanya `PAY-05` (gateway asli), yang memang menunggu go-live dan tidak menghalangi ketiga fase.

## Cara kerja per fase
1. Jawab **Keputusan** di dokumen fase. Kalau tidak dijawab, nilai *Usulan* yang dipakai.
2. Task fase itu disalin ke `BACKLOGS.MD`, lalu dikerjakan di branch sendiri.
3. Selesai berarti: test lulus, `npm run build` bersih, dicoba di lebar 390px dan desktop, light dan dark, CI hijau.

## Keputusan yang berlaku untuk semua fase

### K1. Bahasa
`ROADMAP.md` menulis "tetap `id` dan `en` saja", padahal website sekarang punya 9 bahasa dan test mewajibkan setiap kunci ada di semuanya.
*Usulan:* teks halaman baru ditulis dalam `id` dan `en`; 7 file bahasa lain diisi teks Inggris. Terjemahannya bisa menyusul.

### K2. Tab bar ponsel
Sekarang isinya `Beranda · Jelajah · Booking · Saldo · Akun`. Roadmap meminta maksimal 5 dengan Event dan Promo.
*Usulan:*

| Pengunjung | Tab |
| :-- | :-- |
| Tamu | Beranda · Jelajah · Event · Promo · Masuk |
| Sudah masuk | Beranda · Jelajah · Event · Promo · Booking |

Akun dan Saldo tetap bisa dibuka dari menu profil di atas. Bantuan untuk tamu tetap ada di footer. Selama Fase 2 belum jadi, tab Event tidak ditampilkan.

### K3. Kontak di luar platform
Chat dan deskripsi space sekarang menolak nomor telepon, email, dan link chat supaya transaksi tidak pindah ke luar LockinSpace. Aturan ini menyangkut link tiket event (Fase 2) dan profil talent (Fase 3). Keputusannya ada di masing-masing dokumen.

## Berlaku di setiap fase
- UI mengikuti `docs/DESIGN.md`.
- Halaman publik baru masuk `sitemap.ts` dan punya judul serta deskripsi sendiri.
- Alamat `/m/...` berlaku otomatis; tidak perlu rute tambahan.
- Service worker tidak diubah: halaman dan API tetap tidak disimpan di perangkat.
- Semua input publik divalidasi di backend, dan setiap endpoint privat punya test kepemilikan data.

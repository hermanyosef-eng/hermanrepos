---
description: Kerjakan item docs/BACKLOGS.MD yang belum dicentang, di branch baru
argument-hint: "[ID item, mis. IMP-01; kosong = semua yang belum selesai]"
---

Kerjakan item backlog: $ARGUMENTS

1. Baca `docs/BACKLOGS.MD`. Kalau argumen kosong, ambil semua item `[ ]` menurut prioritas (P1 dulu).
2. **Sebelum mengubah kode apa pun**, buat branch baru dari `main` terbaru: `git checkout main && git pull --ff-only && git checkout -b feat/<id-atau-topik>`. Jangan bekerja langsung di `main`. Perubahan lokal yang bukan bagian tugas ini dibiarkan.
3. Cek dulu apa yang sudah ada di kode, lalu tampilkan rencana singkat. Kerjakan hanya yang belum ada.
4. Ikuti `CLAUDE.md` dan `docs/DESIGN.md`. Teks UI diisi di semua bahasa di `frontend/messages`.
5. Jalankan test yang relevan: `go test ./...` di service yang diubah, `npm run typecheck && npm test` di `frontend`, dan `make test-integration` kalau alur antar-service berubah.
6. Centang item `[x]` di `docs/BACKLOGS.MD`, tulis catatan singkat kalau ada yang sengaja tidak dikerjakan, lalu commit bersama pekerjaannya.
7. Merge ke `main` dan push hanya kalau semua test lulus. Cek dulu tidak ada rahasia yang ikut (repo publik).

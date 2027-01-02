# CLAUDE.md — LockinSpace Project Guide

File ini dibaca otomatis oleh Claude Code pada setiap sesi. Patuhi seluruh konvensi di bawah ini saat menulis, mengedit, atau me-refactor kode di repositori **LockinSpace**.

## 1. Konteks Proyek
**LockinSpace** adalah platform booking *creative & event spaces* (Studio Musik, Foto, Meeting, Podcast, Ruang Pertunjukan, dll.) — **bukan** hotel atau apartemen.
- Referensi arsitektur lengkap ada di `LOCKINSPACE_ARCHITECTURE.md`.
- Target audiens: **Gen Z** (UI interaktif, *Metro UI Bento Grid*, tidak kaku, mendukung Light & Dark Mode).

## 2. Arsitektur & Bahasa
- **Backend:** Golang (`go 1.23+`) dengan pendekatan *microservices* di dalam folder `services/`:
  - `api-gateway` (`:8000`)
  - `auth-service` (`:8001`)
  - `space-service` (`:8002`)
  - `booking-service` (`:8003`)
  - `payment-mock-service` (`:8004`) — simulasi payment gateway pihak ke-3 + webhook callback.
  - `inbox-service` (`:8005`) — notifikasi, chat, tiket bantuan, dan grup inbox komunitas (webhook Discord/Slack).
  - `ocr-service` (`:8006`, hanya jaringan internal) — membaca foto KTP untuk `auth-service`; tanpa database, boleh dimatikan (formulir diisi manual).
- **Database:** PostgreSQL 16 (database terpisah: `auth_db`, `space_db`, `booking_db`, `inbox_db`).
- **Frontend:** Next.js (App Router, TypeScript, Tailwind CSS, `next-themes`) di folder `frontend/` (`:3000`).
- **Infra Lokal:** Docker & Docker Compose + Mailhog untuk SMTP testing.

## 3. Aturan Coding (Backend — Go)
- Gunakan struktur bersih: `cmd/main.go` dan `internal/{handlers,models,services,repository,middleware,config}`.
- **Jangan pernah** menuliskan *hardcoded secret*, password, atau URL database di dalam kode. Selalu baca dari *environment variables* (`.env`).
- Setiap microservice wajib memiliki endpoint `GET /health` yang mengembalikan status JSON `{"status": "ok", "service": "<nama-service>"}`.
- Format response API standar:
  ```json
  {
    "success": true,
    "message": "string",
    "data": {},
    "error": null
  }
  ```
- **Validasi Bisnis Kritis:**
  - `auth-service`: User wajib register sebagai `RENTER` atau `PROVIDER`. Admin login lewat halaman terpisah (`/admin/login`), lalu bekerja di `/admin`.
  - `space-service`: Setiap listing *space* wajib memiliki **minimal 1 video (`VIDEO`)** dan **minimal 5 foto (`IMAGE`)**, serta `area_sqm`, `max_capacity`, `min_duration_hours`, dan `category_id`.
  - `booking-service`: Cegah *double booking* dengan validasi *time-range overlap* di PostgreSQL. Hitung `total_price` di backend (jangan percaya input harga dari client).

## 4. Aturan Coding (Frontend — Next.js & Tailwind)
- Gunakan TypeScript *strict mode* — hindari penggunaan `any`.
- Semua komponen UI wajib mendukung **Light Mode** dan **Dark Mode** menggunakan utility class `dark:` dari Tailwind.
- Gunakan komponen `LogoLockinSpace` (SVG monogram simetris `L` & `S` terinspirasi estetika *Rolls-Royce* versi modern/minimalis).
- Pertahankan nuansa **Metro UI**: *tile/bento grid* tegas, tipografi bold (*Space Grotesk* / *Plus Jakarta Sans*), *micro-interactions* halus.
- Gunakan **seed data** dari `docs/seed/seed_data.json` untuk *mocking* atau *initial seeding* agar UI tidak kosong.

## 5. Keamanan & Git Workflow
- Jangan pernah me-commit file `.env` (hanya `.env.example`).
- Pastikan semua endpoint privat memvalidasi JWT dari `auth-service`.
- Pastikan endpoint webhook dari `payment-mock-service` ke `booking-service` memvalidasi `PAYMENT_WEBHOOK_SECRET`.

## 6. Kebiasaan Kerja Claude Code
- Sebelum membuat perubahan besar, tampilkan rencana singkat terlebih dahulu.
- Setelah membuat endpoint baru, berikan contoh `curl` singkat untuk mengujinya.
- Gunakan `Makefile` (`make up`, `make down`, `make logs`, `make seed`) untuk mempermudah eksekusi stack Docker.
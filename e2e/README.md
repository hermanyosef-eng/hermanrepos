# Smoke test E2E

Alur yang diuji: login, explore, booking, lanjutkan pembayaran, QR check-in. Butuh stack Docker yang sudah berisi data demo,
pembayaran simulasi (`PAYMENT_PROVIDER=dummy`), dan `DEVICE_OTP=false`.

```bash
DEVICE_OTP=false docker compose up -d --build --wait
cd e2e && npm ci && npx playwright install chromium && npm test
```

Kalau port 3000, 5432, atau 8025 sudah dipakai, jalankan sebagai proyek terpisah:

```bash
export DEVICE_OTP=false NEXT_PUBLIC_APP_URL=http://localhost:3300 ALLOWED_ORIGINS=http://localhost:3300
docker compose -p lockinspace-e2e -f docker-compose.yml -f e2e/compose.ports.yml up -d --build --wait
cd e2e && E2E_BASE_URL=http://localhost:3300 E2E_MAIL_URL=http://localhost:18025 npm test
# selesai: docker compose -p lockinspace-e2e down -v
```

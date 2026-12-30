import { defineConfig, devices } from "@playwright/test";

/** Menguji stack Docker yang sudah menyala. Alamatnya bisa diganti lewat E2E_BASE_URL, E2E_API_URL, dan E2E_MAIL_URL. */
export default defineConfig({
  testDir: ".",
  timeout: 120_000,
  expect: { timeout: 20_000 },
  retries: process.env.CI ? 1 : 0,
  reporter: "list",
  use: { ...devices["Desktop Chrome"], baseURL: process.env.E2E_BASE_URL ?? "http://localhost:3000", locale: "en-US", trace: "retain-on-failure" },
});

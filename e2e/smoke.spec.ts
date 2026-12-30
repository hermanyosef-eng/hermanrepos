import { expect, test, type APIRequestContext, type Page } from "@playwright/test";

const API = process.env.E2E_API_URL ?? "http://localhost:8000/api/v1";
const MAIL = process.env.E2E_MAIL_URL ?? "http://localhost:8025";
const PIN = "739154";

/** Akun baru tiap kali jalan, lengkap dengan PIN transaksi. Kodenya dibaca dari Mailhog. */
async function newCustomer(request: APIRequestContext) {
  const email = `e2e-${Date.now()}@example.test`;
  const password = `Smoke-${Date.now()}-test!`;
  const registered = await request.post(`${API}/auth/register`, { data: { role: "RENTER", full_name: "Smoke Tester", email, password } });
  expect(registered.ok(), await registered.text()).toBeTruthy();
  const headers = { Authorization: `Bearer ${(await registered.json()).data.access_token}` };

  const asked = await request.post(`${API}/pin/code`, { headers });
  expect(asked.ok(), await asked.text()).toBeTruthy();
  const { challenge_id } = (await asked.json()).data;
  let code = "";
  await expect
    .poll(async () => {
      const found = await (await request.get(`${MAIL}/api/v2/search?kind=to&query=${encodeURIComponent(email)}`)).json();
      const bodies: string[] = found.items.map((m: { Content: { Body: string } }) => m.Content.Body);
      code = bodies.map((b) => /(?<![\w#-])\d{6}(?![\w-])/.exec(b)?.[0]).find(Boolean) ?? "";
      return code;
    })
    .not.toBe("");
  const saved = await request.put(`${API}/pin`, { headers, data: { challenge_id, code, pin: PIN } });
  expect(saved.ok(), await saved.text()).toBeTruthy();
  return { email, password };
}

async function enterPIN(page: Page) {
  const dialog = page.getByRole("dialog", { name: "Enter your PIN" });
  await dialog.getByLabel("6-digit PIN").fill(PIN);
  await dialog.getByRole("button", { name: "Continue" }).click();
}

test("login, explore, booking, lanjutkan pembayaran, QR check-in", async ({ page, request }) => {
  const customer = await newCustomer(request);

  // Tombol dan label dicari dalam bahasa Inggris.
  const origin = new URL(test.info().project.use.baseURL!).origin;
  await page.context().addCookies([{ name: "NEXT_LOCALE", value: "en", url: origin }]);
  await page.goto("/auth");
  await page.locator('input[name="identifier"]').fill(customer.email);
  await page.locator('input[name="password"]').fill(customer.password);
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await page.waitForURL("**/explore");

  await page.locator('a[href^="/spaces/"]').first().click();
  await page.waitForURL("**/spaces/*");
  const panel = page.getByRole("region", { name: "Booking" });
  // Hari paling awal bisa saja tutup atau penuh, jadi coba beberapa hari ke depan.
  const date = panel.getByLabel("Date");
  const slot = panel.getByRole("button", { name: /^Start at [^,]+$/ }).first();
  const first = new Date(await date.inputValue());
  for (let day = 1; day <= 14; day++) {
    if (await slot.waitFor({ timeout: 5_000 }).then(() => true, () => false)) break;
    await date.fill(new Date(first.getTime() + day * 86_400_000).toISOString().slice(0, 10));
  }
  await slot.click();
  await panel.getByRole("button", { name: "Lock slot & pay" }).click();
  await enterPIN(page);

  // Halaman pembayaran simulasi ditinggalkan dulu, lalu dilanjutkan dari daftar booking.
  await expect(page.getByRole("button", { name: "Simulate Payment Success" })).toBeVisible();
  await page.goto("/my-bookings");
  await page.getByRole("button", { name: /^Continue payment for / }).click();
  await enterPIN(page);
  await page.getByRole("button", { name: "Simulate Payment Success" }).click();

  await page.goto("/my-bookings");
  await page.getByRole("button", { name: /^Show the check-in QR for / }).click();
  await expect(page.getByRole("img", { name: /^Check-in QR for / })).toBeVisible();
});

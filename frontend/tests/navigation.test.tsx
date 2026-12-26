import { fireEvent, render as renderPlain, screen, waitFor, within } from "@testing-library/react";
import { beforeEach, expect, test, vi } from "vitest";
import { AdminShell } from "@/app/admin/AdminShell";
import { MyBalance } from "@/app/(site)/my-balance/MyBalance";
import { OwnerShell } from "@/app/owner/OwnerShell";
import { AccountMenu } from "@/components/AccountMenu";
import { NotificationBell } from "@/components/NotificationBell";
import { Providers } from "@/components/Providers";
import { SiteHeader } from "@/components/SiteHeader";
import { setSession } from "@/lib/api";
import type { Balance, User } from "@/lib/types";
import { customer, inLocale, MESSAGES, render, stubApi } from "./helpers";

const INBOX = { "GET /notifications": { unread_count: 0, notifications: [] }, "GET /conversations": [] };
const OWNER_API = {
  ...INBOX,
  "GET /owner/analytics": { total_views: 0, total_bookings: 0, active_bookings: 0, pending_cancellations: 0, spaces: [] },
  "GET /owner/finance": { totals: [{ currency: "IDR", total_revenue: 900000, pending_payout: 0, total_refunded: 160000 }], transactions: [] },
  "GET /owner/cancellations": [],
};
const goTo = (path: string) => window.history.replaceState(null, "", path);

beforeEach(() => {
  vi.stubGlobal("matchMedia", () => ({ matches: false, addListener() {}, removeListener() {}, addEventListener() {}, removeEventListener() {} }));
  // jsdom belum mendukung dialog modal.
  HTMLDialogElement.prototype.showModal = function () { this.open = true; };
  HTMLDialogElement.prototype.close = function () { this.open = false; };
});

/** Isi dropdown per grup: { "Customer": ["Booking saya", ...] }. */
function groups(user: Partial<User>) {
  stubApi({ "GET /admin/notifications": { count: 0, cancellations: [] } });
  const { container, unmount } = render(<AccountMenu user={{ ...customer.user, ...user }} />);
  fireEvent.click(screen.getByRole("button", { name: "Menu akun Raka" }));
  const out = Object.fromEntries(
    screen.getAllByRole("group").map((g) => [
      document.getElementById(g.getAttribute("aria-labelledby")!)!.textContent,
      [...g.querySelectorAll("a, button")].map((x) => x.getAttribute("href") ?? x.textContent),
    ]),
  );
  const links = [...container.querySelectorAll("a")].map((a) => a.getAttribute("href"));
  const heading = screen.getByText("Akun");
  unmount();
  return { out, links, heading };
}

test("dropdown akun dikelompokkan, tanpa Pesan dan Tiket bantuan", () => {
  const plain = groups({ role: "customer" });
  expect(plain.out).toEqual({ Customer: ["/my-bookings", "/my-balance"], "Space Owner": ["/owner/onboarding"], Akun: ["/profile", "Keluar"] });
  expect(plain.heading).toHaveClass("text-[11px]", "uppercase", "tracking-wider", "text-zinc-400");
  const upgraded = groups({ role: "customer", is_spaceowner: true });
  expect(upgraded.out).toEqual({ Customer: ["/my-bookings", "/my-balance"], Akun: ["/profile", "Keluar"] });
  const owner = groups({ role: "spaceowner", is_spaceowner: true });
  expect(owner.out).toEqual({ Akun: ["/profile", "Keluar"] });
  const admin = groups({ role: "superadmin", is_spaceowner: true });
  expect(admin.out).toEqual({ Admin: ["/admin"], Akun: ["/profile", "Keluar"] });
  for (const { links } of [plain, upgraded, owner, admin]) {
    expect(links).not.toContain("/messages");
    expect(links).not.toContain("/help/tickets");
  }
});

test("sidebar space owner dan admin sama-sama di sisi awal", async () => {
  goTo("/owner/finance");
  setSession({ ...customer, user: { ...customer.user, is_spaceowner: true } });
  stubApi({ ...OWNER_API, "GET /owner/cancellations": [{ id: "c1", status: "PENDING_OWNER" }] });
  const { unmount } = render(<Providers><OwnerShell>Isi</OwnerShell></Providers>);

  const nav = await screen.findByRole("navigation", { name: MESSAGES.id.owner.sections });
  expect(within(nav).getAllByRole("link").map((a) => a.getAttribute("href"))).toEqual(
    ["/owner/dashboard", "/owner/analytics", "/owner/spaces", "/owner/dashboard?tab=bookings", "/owner/checkin", "/owner/reviews", "/owner/vouchers", "/owner/finance", "/owner/profile"],
  );
  expect(within(nav).getByRole("link", { current: "page" })).toHaveTextContent("Keuangan & pajak");
  expect(screen.getByRole("heading", { level: 1, name: "Keuangan & pajak" })).toBeInTheDocument();
  expect(await within(nav).findByLabelText("1 perlu dijawab")).toBeInTheDocument();
  const aside = screen.getByRole("complementary");
  expect(aside).toHaveClass("glass-panel", "sticky");
  expect(aside.parentElement!.firstElementChild).toBe(aside);
  // Selain logo, isi sidebar hanya menu modul.
  expect(within(aside).getAllByRole("link")).toHaveLength(10);
  expect(within(aside).queryByRole("button")).not.toBeInTheDocument();

  fireEvent.click(screen.getByRole("button", { name: "Buka menu" }));
  const drawer = screen.getByRole("dialog", { name: MESSAGES.id.owner.sections });
  expect(drawer).toHaveClass("start-0");
  expect(drawer).not.toHaveClass("end-0");
  expect(within(drawer).queryByRole("link", { name: "Customer View" })).not.toBeInTheDocument();
  fireEvent.click(within(drawer).getByRole("link", { name: "Spaces saya" }));
  expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  unmount();

  goTo("/admin");
  setSession({ ...customer, user: { ...customer.user, role: "superadmin" } });
  stubApi({ ...INBOX, "GET /admin/notifications": { count: 0, cancellations: [] } });
  render(<Providers><AdminShell>Isi</AdminShell></Providers>);
  const left = await screen.findByRole("complementary");
  expect(left.parentElement!.firstElementChild).toBe(left);
  fireEvent.click(screen.getByRole("button", { name: "Buka menu" }));
  expect(screen.getByRole("dialog")).toHaveClass("start-0");
});

/** Tombol pindah mode harus tepat sebelum garis pemisah, lalu Pesan, lalu lonceng. */
function expectBesideMailbox(button: HTMLElement) {
  const divider = button.nextElementSibling!;
  expect(divider).toHaveClass("h-5", "w-px", "bg-zinc-300/60", "dark:bg-white/15", "mx-1");
  expect(divider.nextElementSibling).toBe(screen.getByRole("link", { name: "Pesan" }));
  expect(divider.nextElementSibling!.nextElementSibling).toContainElement(screen.getByRole("button", { name: "Notifikasi" }));
}

test.each<[string, Partial<User>, boolean]>([
  ["customer", { is_spaceowner: false }, false],
  ["customer yang juga space owner", { is_spaceowner: true }, true],
  ["superadmin", { role: "superadmin" }, true],
  ["co-admin", { role: "co_admin" }, true],
])("navbar publik: tombol Space Owner untuk %s", async (_name, user, shown) => {
  setSession({ ...customer, user: { ...customer.user, ...user } });
  stubApi({ ...INBOX, "GET /admin/notifications": { count: 0, cancellations: [] } });
  render(<Providers><SiteHeader /></Providers>);
  await screen.findByRole("link", { name: "Pesan" });
  const button = screen.queryByRole("link", { name: "Space Owner" });
  if (!shown) return expect(button).toBeNull();
  expect(button).toHaveAttribute("href", "/owner/dashboard");
  expect(button).toHaveClass("glass-pill");
  expectBesideMailbox(button!);
});

test("navbar publik: tamu tidak melihat tombol pindah mode", () => {
  render(<Providers><SiteHeader /></Providers>);
  expect(screen.queryByRole("link", { name: "Space Owner" })).not.toBeInTheDocument();
});

test.each(["/owner/dashboard", "/owner/analytics", "/owner/spaces", "/owner/spaces/new", "/owner/profile"])("top bar %s: Customer View mengarah ke /", async (path) => {
  goTo(path);
  setSession({ ...customer, user: { ...customer.user, is_spaceowner: true } });
  stubApi(OWNER_API);
  render(<Providers><OwnerShell>Isi</OwnerShell></Providers>);
  const button = await screen.findByRole("link", { name: "Customer View" });
  expect(button).toHaveAttribute("href", "/");
  expect(button.closest("header")).not.toBeNull();
  expectBesideMailbox(button);
});

const wallet: Balance = {
  balances: [{ currency: "IDR", balance: 1160000 }, { currency: "AUD", balance: 90 }],
  transactions: [
    { id: "t2", type: "BOOKING_DEBIT", amount: 40000, currency: "IDR", booking_id: null, description: "Kotak Hitam", balance_after: 1160000, created_at: "2026-12-02T03:00:00Z" },
    { id: "t1", type: "REFUND_CREDIT", amount: 1200000, currency: "IDR", booking_id: "b1", description: "Ruang Gema", balance_after: 1200000, created_at: "2026-12-01T03:00:00Z" },
  ],
};

test("saldo saya: angka, mutasi masuk dan keluar, dan link ke booking", async () => {
  setSession(customer);
  stubApi({ "GET /users/me/balance": wallet });
  render(<MyBalance />);
  const card = (await screen.findByRole("heading", { name: "Saldo saat ini" })).closest("section")!;
  expect(card).toHaveClass("glass-panel");
  expect(card).toHaveTextContent("Rp1.160.000");
  expect(card).toHaveTextContent("A$90");
  const [debit, refund] = screen.getAllByRole("listitem");
  expect(debit).toHaveTextContent("Pembayaran booking");
  expect(debit).toHaveTextContent("−Rp40.000");
  expect(within(debit).queryByRole("link")).not.toBeInTheDocument();
  expect(refund).toHaveTextContent("Refund booking");
  expect(refund).toHaveTextContent("+Rp1.200.000");
  expect(refund).toHaveTextContent("Saldo Rp1.200.000");
  expect(refund).toHaveTextContent("1 Des 2026");
  expect(within(refund).getByRole("link", { name: "Lihat booking Ruang Gema" })).toHaveAttribute("href", "/my-bookings#booking-b1");
});

test("saldo saya: riwayat kosong", async () => {
  setSession(customer);
  stubApi({ "GET /users/me/balance": { balances: [], transactions: [] } });
  render(<MyBalance />);
  expect(await screen.findByText(/Belum ada mutasi/)).toBeInTheDocument();
  expect(screen.getByText("Rp0")).toBeInTheDocument();
});

test("notifikasi refund diterjemahkan dan membuka saldo", async () => {
  setSession(customer);
  stubApi({
    "GET /notifications": {
      unread_count: 1,
      notifications: [{ id: "n1", type: "refund.credited", title: "Refund masuk ke saldo", body: "Rp1.160.000 dari Ruang Gema", link_url: "/my-balance", is_read: false, created_at: "2026-12-01T03:00:00Z" }],
    },
  });
  renderPlain(inLocale("en", <NotificationBell />));
  fireEvent.click(await screen.findByRole("button", { name: "Notifications, 1 unread" }));
  const link = await screen.findByRole("link", { name: /Refund added to your balance/ });
  expect(link).toHaveAttribute("href", "/my-balance");
  await waitFor(() => expect(link).toHaveTextContent("Rp1,160,000 from Ruang Gema"));
});

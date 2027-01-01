import { fireEvent, render as renderPlain, screen, waitFor, within } from "@testing-library/react";
import { beforeEach, expect, test, vi } from "vitest";
import { AdminShell } from "@/app/admin/AdminShell";
import { MyBalance } from "@/app/(site)/my-balance/MyBalance";
import { OwnerShell } from "@/app/owner/OwnerShell";
import { HomePromos } from "@/components/HomePromos";
import { MetroGrid } from "@/components/MetroGrid";
import { NotificationBell } from "@/components/NotificationBell";
import { Providers } from "@/components/Providers";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";
import { setSession } from "@/lib/api";
import type { Balance, Session, User } from "@/lib/types";
import { customer, inLocale, MESSAGES, render, stubApi, space } from "./helpers";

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

/** Membuka dropdown profil di navbar publik dan mengembalikan isinya per grup, dipisah garis. */
async function publicMenu(user: Partial<User>) {
  setSession({ ...customer, user: { ...customer.user, ...user } });
  stubApi({ ...INBOX, "GET /admin/notifications": { count: 0, cancellations: [] } });
  render(<Providers><SiteHeader /></Providers>);
  await screen.findByRole("link", { name: "Pesan" });
  expect(screen.queryByRole("link", { name: /Space Owner|Customer View|Admin Panel/ })).not.toBeInTheDocument();
  fireEvent.click(screen.getByRole("button", { name: "Menu akun Raka" }));
  return menuGroups();
}

function menuGroups() {
  const menu = document.getElementById("menu-akun")!;
  expect(menu).toHaveClass("glass-panel", "end-0");
  const [info, ...groups] = [...menu.children];
  expect(info).toHaveTextContent("raka@test.local");
  for (const g of groups) expect(g).toHaveClass("border-t");
  expect(groups[0]).toBe(screen.getByRole("group", { name: "Switch Mode" }));
  return groups.map((g) => [...g.querySelectorAll("a, button")].map((x) => (x instanceof HTMLAnchorElement ? `${x.textContent} ${x.getAttribute("href")}` : x.textContent)));
}

// Sama untuk semua akun dan semua layout.
const ACCOUNT = ["Booking saya /my-bookings", "Saldo saya /my-balance", "Dashboard talent /talent/dashboard", "Job saya /talent/jobs", "Profil & akun /profile", "Riwayat /history"];

test.each<[string, Partial<User>, string[]]>([
  ["customer", { is_spaceowner: false }, ["Upgrade ke Space Owner /become-spaceowner", "Customer View /explore"]],
  ["customer yang juga space owner", { is_spaceowner: true }, ["Space Owner /owner/spaces", "Customer View /explore"]],
  ["superadmin", { role: "superadmin" }, ["Admin Panel /admin", "Space Owner /owner/spaces", "Customer View /explore"]],
  ["co-admin", { role: "co_admin" }, ["Admin Panel /admin", "Space Owner /owner/spaces", "Customer View /explore"]],
])("navbar publik: pindah mode hanya di dropdown profil untuk %s", async (_name, user, modes) => {
  goTo("/explore");
  const account = user.role === "superadmin" || user.role === "co_admin" ? ACCOUNT.filter((a) => !a.includes("/talent/")) : ACCOUNT;
  expect(await publicMenu(user)).toEqual([modes, account, ["Keluar"]]);
  expect(screen.getByRole("link", { name: "Customer View" })).toHaveAttribute("aria-current", "true");
});

test("menu pindah mode menandai area admin yang sedang dibuka", async () => {
  goTo("/explore");
  await publicMenu({ role: "superadmin" });
  expect(screen.getByRole("link", { name: "Customer View" })).toHaveAttribute("aria-current", "true");
  expect(screen.getByRole("link", { name: "Admin Panel" })).not.toHaveAttribute("aria-current");
});

test("highlight berisi space rating tertinggi dan tidak diulang di tile", () => {
  setSession(null);
  const tile = (id: string, title: string) => ({ id: `t-${id}`, space_id: id, title_override: "", col_span: 1, row_span: 1, order_index: 0, is_visible: true, space: { ...space, id, title } });
  render(<MetroGrid tiles={[tile("a", "Ruang Terbaik"), tile("b", "Ruang Lain")]} highlights={[{ ...space, id: "a", title: "Ruang Terbaik", avg_rating: 4.9, review_count: 12 }]} />);
  const top = screen.getByRole("region", { name: "Rating tertinggi" });
  expect(within(top).getByText("Ruang Terbaik")).toBeInTheDocument();
  expect(screen.getAllByText("Ruang Terbaik")).toHaveLength(1);
  expect(within(top).queryByText("Ruang Lain")).not.toBeInTheDocument();
});

test("sorotan landing: terlaris, paling dilihat, lalu rating, tanpa pengulangan", () => {
  setSession(null);
  const named = (id: string, title: string) => ({ ...space, id, title });
  render(<MetroGrid tiles={[]} highlights={[named("a", "Satu"), named("c", "Tiga")]} booked={[named("a", "Satu")]} visited={[named("a", "Satu"), named("b", "Dua")]} />);
  expect(within(screen.getByRole("region", { name: "Paling banyak dibooking" })).getByText("Satu")).toBeInTheDocument();
  expect(within(screen.getByRole("region", { name: "Paling banyak dilihat" })).getByText("Dua")).toBeInTheDocument();
  expect(within(screen.getByRole("region", { name: "Rating tertinggi" })).getByText("Tiga")).toBeInTheDocument();
  expect(screen.getAllByText("Satu")).toHaveLength(1);
});

test("CTA landing page mengikuti status login", async () => {
  const cta = async (session: Session | null) => {
    setSession(session);
    const { unmount } = render(<MetroGrid tiles={[]} highlights={[]} />);
    const link = await screen.findByRole("link");
    const out = [link.textContent, link.getAttribute("href")];
    expect(link).not.toHaveClass("invisible");
    unmount();
    return out;
  };
  const as = (user: Partial<User>) => ({ ...customer, user: { ...customer.user, ...user } });
  expect(await cta(null)).toEqual(["Daftarkan Space Anda", "/register?intent=spaceowner"]);
  expect(await cta(customer)).toEqual(["Upgrade ke Space Owner", "/become-spaceowner"]);
  expect(await cta(as({ is_spaceowner: true }))).toEqual(["Buka Dashboard Space Owner", "/owner/spaces"]);
  expect(await cta(as({ role: "superadmin" }))).toEqual(["Buka Dashboard Space Owner", "/owner/spaces"]);
});

test("sidebar space owner dan admin sama-sama di sisi awal", async () => {
  goTo("/owner/finance");
  setSession({ ...customer, user: { ...customer.user, is_spaceowner: true } });
  stubApi({ ...OWNER_API, "GET /owner/cancellations": [{ id: "c1", status: "PENDING_OWNER" }] });
  const { unmount } = render(<Providers><OwnerShell>Isi</OwnerShell></Providers>);

  const nav = await screen.findByRole("navigation", { name: MESSAGES.id.owner.sections });
  expect(within(nav).getAllByRole("link").map((a) => a.getAttribute("href"))).toEqual(
    ["/owner/dashboard", "/owner/analytics", "/owner/spaces", "/owner/addons", "/owner/dashboard?tab=bookings", "/owner/checkin", "/owner/events", "/owner/reviews", "/owner/vouchers", "/owner/finance", "/owner/profile"],
  );
  expect(within(nav).getByRole("link", { current: "page" })).toHaveTextContent("Keuangan & pajak");
  expect(screen.getByRole("heading", { level: 1, name: "Keuangan & pajak" })).toBeInTheDocument();
  expect(await within(nav).findByLabelText("1 perlu dijawab")).toBeInTheDocument();
  const aside = screen.getByRole("complementary");
  expect(aside).toHaveClass("glass-panel", "sticky");
  expect(aside.parentElement!.firstElementChild).toBe(aside);
  // Selain logo, isi sidebar hanya menu modul.
  expect(within(aside).getAllByRole("link")).toHaveLength(12);
  expect(within(aside).queryByRole("button")).not.toBeInTheDocument();

  fireEvent.click(screen.getByRole("button", { name: "Buka menu" }));
  const drawer = screen.getByRole("dialog", { name: MESSAGES.id.owner.sections });
  expect(drawer).toHaveClass("start-0");
  expect(drawer).not.toHaveClass("end-0");
  expect(within(drawer).queryByRole("link", { name: /Customer View/ })).not.toBeInTheDocument();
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

test("Blog hanya ditautkan dari footer", async () => {
  setSession(null);
  const { unmount } = render(<Providers><SiteHeader /></Providers>);
  expect(screen.getByRole("link", { name: "Explore" })).toHaveAttribute("href", "/explore");
  expect(document.querySelector('a[href="/blog"]')).toBeNull();
  unmount();
  render(<SiteFooter />);
  expect(screen.getByRole("link", { name: "Blog" })).toHaveAttribute("href", "/blog");
});

test("navbar publik: tamu tidak melihat menu pindah mode", () => {
  render(<Providers><SiteHeader /></Providers>);
  expect(screen.queryByRole("link", { name: /Space Owner/ })).not.toBeInTheDocument();
  expect(screen.queryByRole("button", { name: /^Menu akun/ })).not.toBeInTheDocument();
});

test.each(["/owner/dashboard", "/owner/spaces/new", "/owner/profile"])("top bar %s: Customer View hanya di dropdown profil", async (path) => {
  goTo(path);
  setSession({ ...customer, user: { ...customer.user, is_spaceowner: true } });
  stubApi(OWNER_API);
  render(<Providers><OwnerShell>Isi</OwnerShell></Providers>);
  const trigger = await screen.findByRole("button", { name: "Menu akun Raka" });
  expect(screen.queryByRole("link", { name: /Customer View/ })).not.toBeInTheDocument();
  fireEvent.click(trigger);
  expect(menuGroups()).toEqual([["Space Owner /owner/spaces", "Customer View /explore"], ACCOUNT, ["Keluar"]]);
  expect(screen.getByRole("link", { name: "Space Owner" })).toHaveAttribute("aria-current", "true");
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

test("ajakan event mengarah sesuai akun", async () => {
  const target = async (session: Session | null) => {
    setSession(session);
    const { unmount } = render(<HomePromos />);
    const out = (await screen.findByRole("link", { name: /Ajukan event/ })).getAttribute("href");
    expect(screen.getByRole("link", { name: /Daftar jadi talent/ })).toHaveAttribute("href", "/talent/register");
    unmount();
    return out;
  };
  expect(await target(null)).toBe("/register?intent=spaceowner");
  expect(await target(customer)).toBe("/become-spaceowner");
  expect(await target({ ...customer, user: { ...customer.user, is_spaceowner: true } })).toBe("/owner/events");
});

import { fireEvent, render as renderPlain, screen, waitFor, within } from "@testing-library/react";
import { beforeEach, expect, test, vi } from "vitest";
import { AdminShell } from "@/app/admin/AdminShell";
import { OwnerShell } from "@/app/owner/OwnerShell";
import type { ProfileMode } from "@/components/profile/ModeSummary";
import { ProfileSettings } from "@/components/profile/ProfileSettings";
import { Providers } from "@/components/Providers";
import { getSession, setSession } from "@/lib/api";
import type { Profile, User } from "@/lib/types";
import { customer, inLocale, MESSAGES, render, router, stubApi } from "./helpers";

const SHELL_API = {
  "GET /conversations": [], "GET /notifications": { unread_count: 0, notifications: [] },
  "GET /admin/notifications": { count: 0, cancellations: [] }, "GET /owner/cancellations": [],
};
const login = (user: Partial<User>) => setSession({ ...customer, user: { ...customer.user, ...user } });
const goTo = (path: string) => window.history.replaceState(null, "", path);
const admin = <Providers><AdminShell>Isi</AdminShell></Providers>;
const owner = <Providers><OwnerShell>Isi</OwnerShell></Providers>;

beforeEach(() => {
  vi.stubGlobal("matchMedia", () => ({ matches: false, addListener() {}, removeListener() {}, addEventListener() {}, removeEventListener() {} }));
  // jsdom belum mendukung dialog modal.
  HTMLDialogElement.prototype.showModal = function () { this.open = true; };
  HTMLDialogElement.prototype.close = function () { this.open = false; };
});

test.each([
  ["admin", admin, "/admin", { role: "co_admin" }, "Co-Admin", "Admin", "Lihat website", ["/admin", "/owner/spaces", "/explore"], "/admin"],
  ["owner", owner, "/owner/profile", { is_spaceowner: true }, "Space Owner", "Space Owner", null, ["/owner/spaces", "/explore"], "/owner/spaces"],
  // Badge mengikuti mode yang dibuka, bukan role akunnya.
  ["owner", owner, "/owner/profile", { role: "superadmin" }, "Space Owner", "Space Owner", null, ["/admin", "/owner/spaces", "/explore"], "/owner/spaces"],
] as const)("top bar %s: bahasa, tema, dan menu akun", async (mode, ui, path, user, sidebarBadge, badge, exit, modes, current) => {
  const label = mode === "owner" ? "Profil toko" : "Ringkasan";
  goTo(path);
  login(user);
  stubApi(SHELL_API);
  const { container } = render(ui);
  const aside = await screen.findByRole("complementary");
  expect(container.querySelector("[data-mode]")).toHaveAttribute("data-mode", mode);
  expect(aside).toHaveTextContent(sidebarBadge);
  expect(aside.parentElement!.firstElementChild).toBe(aside);
  if (exit) expect(within(aside).getByRole("link", { name: exit })).toHaveAttribute("href", "/");
  expect(within(aside).getByRole("link", { current: "page" })).toHaveAttribute("href", path);

  const bar = within(screen.getByRole("banner"));
  expect(bar.getByRole("heading", { level: 1, name: label })).toBeInTheDocument();
  expect(bar.getByRole("button", { name: "Ganti mode terang atau gelap" })).toBeInTheDocument();
  fireEvent.click(bar.getByRole("button", { name: "Bahasa, Bahasa Indonesia" }));
  expect(within(bar.getByRole("group", { name: "Bahasa" })).getAllByRole("button").map((b) => b.textContent)).toEqual(["Bahasa Indonesia", "English"]);

  fireEvent.click(bar.getByRole("button", { name: "Menu akun Raka" }));
  const menu = document.getElementById("menu-akun")!;
  expect(menu).toHaveTextContent("raka@test.local");
  expect(within(menu).getByText(badge, { selector: ".badge-brand" })).toBeInTheDocument();
  expect(within(menu).getAllByRole("link").map((a) => a.getAttribute("href"))).toEqual([...modes, "/my-bookings", "/my-balance", ...((modes as readonly string[]).includes("/admin") ? [] : ["/talent/dashboard", "/talent/jobs"]), "/profile", "/history"]);
  expect(within(menu).getAllByRole("link", { current: true }).map((a) => a.getAttribute("href"))).toEqual([current]);
  fireEvent.keyDown(document, { key: "Escape" });
  expect(document.getElementById("menu-akun")).toBeNull();
});

test("keluar dari menu akun admin menuju / tanpa lewat login admin", async () => {
  goTo("/admin");
  login({ role: "superadmin" });
  stubApi({ ...SHELL_API, "POST /auth/logout": null });
  const assign = vi.fn();
  vi.stubGlobal("location", { ...window.location, pathname: "/admin", protocol: "http:", assign });
  render(admin);
  fireEvent.click(await screen.findByRole("button", { name: "Menu akun Raka" }));
  fireEvent.click(within(document.getElementById("menu-akun")!).getByRole("button", { name: "Keluar" }));
  await waitFor(() => expect(assign).toHaveBeenCalledWith("/"));
  expect(getSession()).toBeNull();
  expect(router.replace).not.toHaveBeenCalled();
  window.dispatchEvent(new Event("pageshow"));
});

test("di ponsel bahasa dan tema ada di drawer", async () => {
  goTo("/owner/profile");
  login({ is_spaceowner: true });
  stubApi(SHELL_API);
  render(owner);
  fireEvent.click(await screen.findByRole("button", { name: "Buka menu" }));
  const drawer = within(screen.getByRole("dialog"));
  expect(drawer.getByRole("button", { name: /^Bahasa,/ })).toBeInTheDocument();
  expect(drawer.getByRole("button", { name: "Ganti mode terang atau gelap" })).toBeInTheDocument();
});

const base: Profile = {
  id: "u1", name: "Raka Putra", username: null, email: "raka@test.local", location: "Bandung", phone: "0812 3456 7890", role: "customer",
  is_active: true, is_verified: true, created_at: "2026-01-01T00:00:00Z", is_spaceowner: false, display_name: null, owner_display_name: null, owner_contact_phone: null, owner_contact_email: null, avatar_url: null,
  phone_verified: false, profile_completed: true, has_password: true, kyc_status: null, password_expires_at: null, registered_country: null,
};

/** Membuka profil dan mengembalikan kartu identitasnya. */
async function open(mode: ProfileMode, profile: Partial<Profile>, routes: Record<string, unknown> = {}, brand = "Raka Putra") {
  const p = { ...base, ...profile };
  login({ role: p.role, is_spaceowner: p.is_spaceowner });
  const api = stubApi({ "GET /users/me": p, ...routes });
  render(<ProfileSettings mode={mode} />);
  const card = (await screen.findByRole("heading", { level: 2, name: brand })).closest("section")!;
  // Identitas akun dikelola di profil customer atau admin, tidak di profil space owner.
  for (const name of [/^Nama asli/, /^Email(?! Kontak)/, "No. telepon", "Lokasi"]) expect(screen.queryAllByLabelText(name)).toHaveLength(mode === "owner" ? 0 : 1);
  expect(screen.getByRole("button", { name: "Tambah Foto Profil" })).toBeInTheDocument();
  expect(screen.queryAllByRole("heading", { name: "Ganti password" })).toHaveLength(mode === "owner" ? 0 : 1);
  return { card, api };
}

test("profil customer: saldo dan status verifikasi", async () => {
  const { card } = await open("customer", {}, { "GET /users/me/balance": { balances: [{ currency: "IDR", balance: 1160000 }], transactions: [] } });
  await waitFor(() => expect(card).toHaveTextContent("Rp1.160.000"));
  expect(within(card).getByText("Customer")).toHaveClass("badge-brand");
  expect(within(card).getByText("Terverifikasi")).toHaveClass("badge-success");
  expect(within(card).getByText("Belum diverifikasi")).toHaveClass("badge-warning");
  expect(within(card).getByRole("link", { name: "Lihat saldo" })).toHaveAttribute("href", "/my-balance");
  expect(screen.queryByLabelText(/^Nama Toko/)).not.toBeInTheDocument();
});

test("profil space owner: brand, status KYC, dan rekening utama", async () => {
  const account = { id: "b1", bank_name: "Bank Uji", account_number: "••••1111", account_holder_name: "Raka", is_primary: false };
  const { card } = await open("owner", { is_spaceowner: true, owner_display_name: "Studio Raka", kyc_status: "PENDING" },
    { "GET /bank-accounts/me": [account, { ...account, id: "b2", account_number: "••••2222", is_primary: true }] }, "Studio Raka");
  await waitFor(() => expect(card).toHaveTextContent("Bank Uji ••••2222"));
  expect(card).not.toHaveTextContent("Raka Putra");
  expect(within(card).getByText("Space Owner")).toHaveClass("badge-brand");
  expect(within(card).getByText("Sedang diperiksa")).toHaveClass("badge-warning");
  expect(within(card).getByRole("link")).toHaveAttribute("href", "/owner/onboarding");
  expect(screen.getByLabelText(/^Nama Toko/)).toHaveValue("Studio Raka");
});

test("admin di area space owner tidak meminta data rekening", async () => {
  const { card, api } = await open("owner", { role: "superadmin" }, {}, "LockinSpace Official");
  expect(card).toHaveTextContent("Tidak diperlukan");
  expect(card).not.toHaveTextContent("Rekening bank");
  expect(api).toHaveBeenCalledOnce();
});

test("profil admin: masa berlaku password co_admin dan status KTP", async () => {
  const { card } = await open("admin", { role: "co_admin", kyc_status: "VERIFIED", password_expires_at: new Date(Date.now() + 9.5 * 86_400_000).toISOString() });
  expect(within(card).getByText("Admin")).toHaveClass("badge-brand");
  expect(card).toHaveTextContent("(10 hari lagi)");
  expect(within(card).getByText("Terverifikasi")).toHaveClass("badge-success");
});

test("profil superadmin: tanpa masa berlaku dan tanpa KTP", async () => {
  const { card } = await open("admin", { role: "superadmin" });
  expect(card).toHaveTextContent("Tanpa batas waktu");
  expect(card).toHaveTextContent("Tidak diperlukan");
});

test("mengganti password memuat ulang masa berlakunya", async () => {
  const { api } = await open("admin", { role: "co_admin" }, { "PATCH /users/me/password": { ...customer, user: { ...customer.user, role: "co_admin" } } });
  for (const [label, value] of [["Password saat ini", "lama-lama-1"], [/^Password baru/, "baru-baru-1"], ["Konfirmasi password baru", "baru-baru-1"]] as const) {
    fireEvent.change(screen.getByLabelText(label), { target: { value } });
  }
  fireEvent.submit(screen.getByRole("button", { name: "Ganti password" }).closest("form")!);
  expect(await screen.findByText("Password diganti.")).toBeInTheDocument();
  await waitFor(() => expect(api.mock.calls.filter(([url]) => url.endsWith("/users/me"))).toHaveLength(2));
});

test("menu akun mengikuti ketujuh bahasa", async () => {
  goTo("/admin");
  login({ role: "superadmin" });
  stubApi(SHELL_API);
  for (const locale of Object.keys(MESSAGES) as (keyof typeof MESSAGES)[]) {
    const { unmount } = renderPlain(inLocale(locale, admin));
    fireEvent.click(await screen.findByRole("button", { name: MESSAGES[locale].nav.accountMenu.replace("{name}", "Raka") }));
    expect(screen.getByRole("link", { name: MESSAGES[locale].meta.profile })).toHaveAttribute("href", "/profile");
    unmount();
  }
});

import { fireEvent, render as renderPlain, screen, waitFor, within } from "@testing-library/react";
import type { ReactNode } from "react";
import { beforeEach, expect, test, vi } from "vitest";
import { AdminShell } from "@/app/admin/AdminShell";
import { InviteAdmin } from "@/app/admin/invitations/InviteAdmin";
import { Messages } from "@/app/(site)/messages/Messages";
import { Providers } from "@/components/Providers";
import { SiteChrome } from "@/components/SiteChrome";
import { getSession, setSession } from "@/lib/api";
import type { ConversationView, Role } from "@/lib/types";
import { customer, inLocale, MESSAGES, render, router, stubApi } from "./helpers";

const NO_NOTIFICATIONS = { unread_count: 0, notifications: [] };
const ADMIN_API = { "GET /conversations": [], "GET /notifications": NO_NOTIFICATIONS, "GET /admin/notifications": { count: 2, cancellations: [] } };
const talks = [{ id: "c1", unread_count: 2 }, { id: "c2", unread_count: 1 }, { id: "c3", unread_count: 0 }].map(
  (c) => ({ ...c, other_name: "Dimas", space_title: "Ruang Gema", space_slug: "ruang-gema", other_active: true, last_message: "Halo", last_message_at: null }) as unknown as ConversationView,
);

const login = (role: Role) => setSession({ ...customer, user: { ...customer.user, role } });
const goTo = (path: string) => window.history.replaceState(null, "", path);
const app = (children: ReactNode) => (
  <Providers>
    <SiteChrome>{children}</SiteChrome>
  </Providers>
);
const admin = (
  <Providers>
    <AdminShell>Isi halaman</AdminShell>
  </Providers>
);
const sidebar = () => screen.findByRole("navigation", { name: "Menu admin" });

beforeEach(() => {
  vi.stubGlobal("matchMedia", () => ({ matches: false, addListener() {}, removeListener() {}, addEventListener() {}, removeEventListener() {} }));
  // jsdom belum mendukung dialog modal.
  HTMLDialogElement.prototype.showModal = function () {
    this.open = true;
  };
  HTMLDialogElement.prototype.close = function () {
    this.open = false;
  };
});

test("halaman admin memakai sidebar, tanpa navbar dan footer publik", async () => {
  goTo("/admin/spaces");
  login("superadmin");
  stubApi(ADMIN_API);
  render(admin);

  const nav = await sidebar();
  const operations = nav.querySelector("details")!;
  const links = [...nav.querySelectorAll("a")];
  const paths = (inside: boolean) => links.filter((a) => operations.contains(a) === inside).map((a) => a.getAttribute("href"));
  expect(paths(false)).toEqual(["/admin", "/admin/users", "/admin/verifications", "/admin/invitations", "/admin/history", "/admin/logs", "/admin/metrics"]);
  expect(paths(true)).toEqual([
    "/admin/analytics", "/admin/highlights", "/admin/events", "/admin/banners", "/admin/spaces", "/admin/categories", "/admin/talents", "/admin/experiences", "/admin/communities", "/admin/cancellations", "/admin/vouchers", "/admin/payouts", "/admin/reports", "/admin/tax", "/admin/tickets", "/admin/blog", "/admin/careers", "/admin/pages",
  ]);
  expect(operations.querySelector("summary")).toHaveTextContent("Operasional");
  expect(operations.open).toBe(true); // Halaman yang dibuka ada di dalamnya.
  expect(within(nav).getByRole("link", { current: "page" })).toHaveAttribute("href", "/admin/spaces");
  expect(await within(nav).findByRole("link", { name: "Pembatalan & refund 2" })).toBeInTheDocument();
  expect(nav.closest("aside")).toHaveClass("glass-panel", "w-64", "shrink-0", "sticky");
  expect(screen.getByRole("complementary")).toHaveTextContent("Superadmin");
  expect(screen.getByRole("link", { name: "Lihat website" })).toHaveAttribute("href", "/");

  expect(screen.getByRole("heading", { level: 1, name: "Space" })).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Notifikasi" })).toBeInTheDocument();
  expect(screen.getByText("Isi halaman")).toBeInTheDocument();
  expect(screen.queryByRole("contentinfo")).not.toBeInTheDocument();
  expect(screen.queryByRole("navigation", { name: MESSAGES.id.nav.main })).not.toBeInTheDocument();
});

test("co-admin melihat labelnya tanpa menu undangan, lalu keluar tanpa dialihkan ke login admin", async () => {
  goTo("/admin");
  login("co_admin");
  stubApi({ ...ADMIN_API, "POST /auth/logout": null });
  const assign = vi.fn();
  vi.stubGlobal("location", { ...window.location, pathname: "/admin", protocol: "http:", assign });
  render(admin);
  const nav = await sidebar();
  expect(nav.innerHTML).not.toContain("/admin/invitations");
  expect([...nav.querySelectorAll("details a")].map((a) => a.getAttribute("href"))).toEqual(["/admin/logs", "/admin/metrics"]);
  expect(screen.getByRole("complementary")).toHaveTextContent("Co-Admin");
  fireEvent.click(screen.getByRole("button", { name: "Keluar" }));
  await waitFor(() => expect(assign).toHaveBeenCalledWith("/"));
  expect(getSession()).toBeNull();
  expect(router.replace).not.toHaveBeenCalled();
  window.dispatchEvent(new Event("pageshow"));
});

test("di ponsel sidebar dibuka dari tombol menu dan tertutup setelah memilih halaman", async () => {
  goTo("/admin");
  login("superadmin");
  stubApi(ADMIN_API);
  render(admin);
  fireEvent.click(await screen.findByRole("button", { name: "Buka menu" }));
  const drawer = screen.getByRole("dialog", { name: "Menu admin" });
  fireEvent.click(within(drawer).getByRole("link", { name: "Editor blog" }));
  expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
});

test("sesi admin yang berakhir di tengah jalan diarahkan ke login admin tanpa menampilkan isinya", async () => {
  goTo("/admin/users");
  login("customer");
  stubApi({});
  render(admin);
  await waitFor(() => expect(router.replace).toHaveBeenCalledWith("/admin/login"));
  expect(screen.queryByText("Isi halaman")).not.toBeInTheDocument();
});

test("undangan co-admin dikirim dan form dikosongkan", async () => {
  login("superadmin");
  const api = stubApi({ "POST /admin/invitations": {} });
  render(<InviteAdmin />);
  const email = await screen.findByLabelText("Email");
  fireEvent.change(email, { target: { value: "baru@test.local" } });
  fireEvent.submit(email.closest("form")!);
  await waitFor(() => expect(email).toHaveValue(""));
  expect(api.mock.calls[0][1]?.body).toBe('{"email":"baru@test.local"}');
});

test.each(["customer", "spaceowner"] as const)("ikon Pesan untuk %s menampilkan jumlah belum dibaca, di kiri lonceng", async (role) => {
  login(role);
  stubApi({ "GET /notifications": NO_NOTIFICATIONS, "GET /conversations": talks });
  render(app(null));
  const box = await screen.findByRole("link", { name: "Pesan, 3 belum dibaca" });
  expect(box).toHaveAttribute("href", "/messages");
  expect(box).toHaveAttribute("title", "Pesan");
  expect(box).toHaveTextContent("3");
  const bell = screen.getByRole("button", { name: "Notifikasi" });
  expect(box.compareDocumentPosition(bell) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
});

test("ikon Pesan tidak tampil untuk tamu", async () => {
  render(app(null));
  // Dua tautan Masuk: navbar web dan tab bar ponsel; CSS menampilkan salah satunya.
  expect(await screen.findAllByRole("link", { name: "Masuk" })).toHaveLength(2);
  expect(screen.queryByRole("link", { name: /^Pesan/ })).not.toBeInTheDocument();
});

test.each(["superadmin", "co_admin"] as const)("top bar %s: ikon Pesan dengan jumlah belum dibaca, tepat di sebelah lonceng", async (role) => {
  goTo("/admin/users");
  login(role);
  stubApi({ ...ADMIN_API, "GET /conversations": talks });
  render(admin);
  const box = await screen.findByRole("link", { name: "Pesan, 3 belum dibaca" });
  expect(box).toHaveAttribute("href", "/messages");
  expect(within(screen.getByRole("banner")).getByRole("link", { name: /^Pesan/ })).toBe(box);
  expect(box.nextElementSibling).toContainElement(screen.getByRole("button", { name: "Notifikasi" }));
});

test("percakapan yang sedang dibuka tidak dihitung sebagai belum dibaca", async () => {
  goTo("/messages?c=c1");
  login("customer");
  stubApi({ "GET /notifications": NO_NOTIFICATIONS, "GET /conversations": talks, "GET /conversations/c1/messages": { messages: [], has_more: false } });
  render(app(<Messages />));
  expect(await screen.findByRole("link", { name: "Pesan, 1 belum dibaca" })).toHaveAttribute("aria-current", "page");
});

test("label ikon Pesan mengikuti ketujuh bahasa", async () => {
  login("customer");
  stubApi({ "GET /notifications": NO_NOTIFICATIONS, "GET /conversations": [] });
  for (const locale of Object.keys(MESSAGES) as (keyof typeof MESSAGES)[]) {
    const { unmount } = renderPlain(inLocale(locale, app(null)));
    expect(await screen.findByRole("link", { name: MESSAGES[locale].nav.messages })).toHaveAttribute("href", "/messages");
    unmount();
  }
});

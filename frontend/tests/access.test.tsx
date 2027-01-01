import { act, fireEvent, render as renderPlain, screen, waitFor, within } from "@testing-library/react";
import type { ReactNode } from "react";
import { beforeEach, describe, expect, test, vi } from "vitest";
import MyBookingsPage from "@/app/(site)/my-bookings/page";
import MyBalancePage from "@/app/(site)/my-balance/page";
import MessagesPage from "@/app/(site)/messages/page";
import OwnerDashboardPage, { generateMetadata as ownerTitle } from "@/app/owner/dashboard/page";
import EditSpacePage from "@/app/owner/spaces/[id]/edit/page";
import NewSpacePage, { generateMetadata as newSpaceTitle } from "@/app/owner/spaces/new/page";
import OwnerFinancePage from "@/app/owner/finance/page";
import OwnerVouchersPage from "@/app/owner/vouchers/page";
import AdminAnalyticsPage from "@/app/admin/analytics/page";
import AdminLogsPage from "@/app/admin/logs/page";
import AdminMetricsPage from "@/app/admin/metrics/page";
import PayoutsPage from "@/app/admin/payouts/page";
import InvitationsPage from "@/app/admin/invitations/page";
import ReportsPage from "@/app/admin/reports/page";
import OwnerAnalyticsPage from "@/app/owner/analytics/page";
import OwnerCheckinPage from "@/app/owner/checkin/page";
import OwnerReviewsPage from "@/app/owner/reviews/page";
import VouchersPage from "@/app/admin/vouchers/page";
import MySpacesPage from "@/app/owner/spaces/page";
import AuthPage from "@/app/(site)/auth/page";
import BecomeSpaceownerPage from "@/app/(site)/become-spaceowner/page";
import OnboardingPage from "@/app/(site)/owner/onboarding/page";
import ProfilePage from "@/app/(site)/profile/page";
import AdminProfilePage from "@/app/admin/profile/page";
import OwnerProfilePage from "@/app/owner/profile/page";
import NewPostPage from "@/app/admin/blog/new/page";
import EditPostPage from "@/app/admin/blog/[id]/edit/page";
import TicketsPage from "@/app/(site)/help/tickets/page";
import OwnerLayout from "@/app/owner/layout";
import AdminLayout from "@/app/admin/layout";
import UsersPage, { generateMetadata as usersTitle } from "@/app/admin/users/page";
import KycPage from "@/app/admin/verifications/page";
import ForcePasswordChangePage, { generateMetadata as forcePasswordTitle } from "@/app/(site)/admin/force-password-change/page";
import VerifyIdentityPage from "@/app/(site)/admin/verify-identity/page";
import SiteForbidden from "@/app/(site)/forbidden";
import NotFound from "@/app/not-found";
import { ProfileDropdown } from "@/components/ProfileDropdown";
import { Providers } from "@/components/Providers";
import { getSession, setSession } from "@/lib/api";
import { logout } from "@/lib/logout";
import type { Session } from "@/lib/types";
import { onUnread } from "@/lib/unread";
import { customer, inLocale, jwt, render, router, stubApi } from "./helpers";

const cookie = vi.hoisted(() => ({ token: undefined as string | undefined }));
vi.mock("next/headers", () => ({ cookies: async () => ({ get: () => (cookie.token ? { value: cookie.token } : undefined) }) }));

/** auth-service palsu: hanya status yang menentukan token berlaku atau tidak. */
function visitor(claims: object | null, status = 204, gate?: string) {
  cookie.token = claims ? jwt(claims) : undefined;
  vi.stubEnv("AUTH_SERVICE_URL", "http://auth.test");
  const check = vi.fn(async () => new Response(null, { status, headers: gate ? { "X-Admin-Gate": gate } : {} }));
  vi.stubGlobal("fetch", check);
  return check;
}

const OwnerPage = () => OwnerDashboardPage({ searchParams: Promise.resolve({}) });
const EditPage = () => EditSpacePage({ params: Promise.resolve({ id: "s1" }) });

const guest = null;
const plain = { role: "customer" };
const upgraded = { role: "customer", is_spaceowner: true };
const owner = { role: "spaceowner", is_spaceowner: true };
const coAdmin = { role: "co_admin" };

describe("route guard", () => {
  const adminLayout = () => AdminLayout({ children: null as ReactNode });
  const ownerLayout = () => OwnerLayout({ children: null as ReactNode });
  test.each([
    ["guest membuka /admin/users", guest, UsersPage],
    ["co_admin membuka /admin/invitations", coAdmin, InvitationsPage],
    ["guest membuka /admin/vouchers", guest, VouchersPage],
    ["spaceowner membuka /admin/vouchers", owner, VouchersPage],
    ["customer membuka /admin/reports", plain, ReportsPage],
    ["spaceowner membuka /admin/reports", owner, ReportsPage],
    ["customer membuka /admin/metrics", plain, AdminMetricsPage],
    ["spaceowner membuka /admin/metrics", owner, AdminMetricsPage],
    ["customer membuka /admin/logs", plain, AdminLogsPage],
    ["spaceowner membuka /admin/logs", owner, AdminLogsPage],
    ["customer membuka /admin/analytics", plain, AdminAnalyticsPage],
    ["spaceowner membuka /admin/analytics", owner, AdminAnalyticsPage],
    ["spaceowner membuka /admin/payouts", owner, PayoutsPage],
    ["customer membuka /admin/users", plain, UsersPage],
    ["spaceowner membuka /admin/users", owner, UsersPage],
    ["guest membuka /admin/profile", guest, AdminProfilePage],
    ["customer membuka /admin/profile", plain, AdminProfilePage],
    ["spaceowner membuka /admin/profile", owner, AdminProfilePage],
    ["guest membuka /admin/blog/new", guest, NewPostPage],
    ["spaceowner membuka /admin/blog/p1/edit", owner, () => EditPostPage({ params: Promise.resolve({ id: "p1" }) })],
    ["guest membuka kerangka admin", guest, adminLayout],
    ["customer membuka kerangka admin", plain, adminLayout],
  ])("404: %s", async (_name, who, page) => {
    visitor(who);
    await expect(page()).rejects.toThrow("NOT_FOUND");
  });

  /** Halaman menolak dengan forbidden(), lalu Next.js menampilkan app/forbidden.tsx. */
  async function denied(who: object | null, page: () => Promise<unknown>, path: string) {
    vi.stubGlobal("matchMedia", () => ({ matches: false, addListener() {}, removeListener() {}, addEventListener() {}, removeEventListener() {} }));
    window.history.replaceState(null, "", path);
    visitor(who);
    await expect(page()).rejects.toThrow("FORBIDDEN");
    const screen403 = await SiteForbidden();
    stubApi({ "GET /notifications": { unread_count: 0, notifications: [] }, "GET /conversations": [] });
    render(<Providers>{screen403}</Providers>);
    expect(screen.getByText("403").parentElement).toHaveClass("glass-panel");
    expect(screen.getByRole("link", { name: "Kembali ke Beranda" })).toHaveAttribute("href", "/");
  }

  test.each([
    ["/profile", ProfilePage],
    ["/my-bookings", MyBookingsPage],
    ["/my-balance", MyBalancePage],
    ["/messages?c=c1", MessagesPage],
    ["/help/tickets", TicketsPage],
    ["/owner/dashboard", OwnerPage],
    ["/owner/spaces/new", NewSpacePage],
    ["/owner/profile", OwnerProfilePage],
    ["/owner/dashboard", ownerLayout],
  ])("403: guest membuka %s dan ditawari login", async (path, page) => {
    await denied(guest, page, path);
    expect(within(screen.getByText("403").parentElement!).getByRole("link", { name: "Masuk" })).toHaveAttribute("href", `/login?next=${encodeURIComponent(path)}`);
    expect(screen.queryByRole("link", { name: "Upgrade ke Space Owner" })).not.toBeInTheDocument();
  });

  test.each([
    ["/owner/dashboard", OwnerPage],
    ["/owner/spaces", MySpacesPage],
    ["/owner/vouchers", OwnerVouchersPage],
    ["/owner/finance", OwnerFinancePage],
    ["/owner/analytics", OwnerAnalyticsPage],
    ["/owner/checkin", OwnerCheckinPage],
    ["/owner/reviews", OwnerReviewsPage],
    ["/owner/spaces/new", NewSpacePage],
    ["/owner/spaces/s1/edit", EditPage],
    ["/owner/profile", OwnerProfilePage],
    ["/owner/dashboard", ownerLayout],
  ])("403: customer membuka %s dan ditawari jadi space owner", async (path, page) => {
    setSession(customer);
    await denied(plain, page, path);
    expect(screen.getByRole("heading", { name: "Halaman ini khusus Space Owner" })).toBeInTheDocument();
    const panel = within(screen.getByText("403").parentElement!);
    expect(panel.getByRole("link", { name: "Upgrade ke Space Owner" })).toHaveAttribute("href", `/become-spaceowner?next=${encodeURIComponent(path)}`);
    expect(panel.queryByRole("link", { name: "Masuk" })).not.toBeInTheDocument();
  });

  const adminPages = { password: () => ForcePasswordChangePage(), identity: () => VerifyIdentityPage() };
  test.each([
    ["PASSWORD_CHANGE_REQUIRED", UsersPage, "/admin/force-password-change"],
    ["PASSWORD_CHANGE_REQUIRED", adminLayout, "/admin/force-password-change"],
    ["PASSWORD_CHANGE_REQUIRED", adminPages.identity, "/admin/force-password-change"],
    ["KYC_REQUIRED", UsersPage, "/admin/verify-identity"],
    ["KYC_REQUIRED", adminPages.password, "/admin"],
    [undefined, adminPages.password, "/admin"],
    [undefined, AdminProfilePage, "/profile"],
    ["KYC_REQUIRED", ProfilePage, "/admin/verify-identity"],
    ["KYC_REQUIRED", AdminProfilePage, "/admin/verify-identity"],
  ])("co_admin dengan %s dialihkan (%#)", async (gate, page, to) => {
    visitor(coAdmin, 204, gate);
    await expect(page()).rejects.toThrow(`REDIRECT ${to}`);
  });

  test("halaman kewajiban co_admin terbuka saat dibutuhkan dan 404 untuk selain admin", async () => {
    visitor(coAdmin, 204, "PASSWORD_CHANGE_REQUIRED");
    await expect(adminPages.password()).resolves.toBeTruthy();
    visitor(coAdmin, 204, "KYC_REQUIRED");
    await expect(adminPages.identity()).resolves.toBeTruthy();
    for (const who of [guest, plain, owner]) {
      for (const page of [...Object.values(adminPages), forcePasswordTitle, KycPage]) {
        visitor(who);
        await expect(page()).rejects.toThrow("NOT_FOUND");
      }
    }
    visitor({ role: "superadmin" });
    await expect(adminPages.identity()).rejects.toThrow("REDIRECT /admin");
    await expect(UsersPage()).resolves.toBeTruthy();
  });

  test.each([
    ["superadmin membuka /admin/invitations", { role: "superadmin" }, InvitationsPage],
    ["co_admin membuka /admin/users", coAdmin, UsersPage],
    ["customer dengan is_spaceowner membuka /owner/dashboard", upgraded, OwnerPage],
    ["co_admin membuka /owner/dashboard", coAdmin, OwnerPage],
    ["spaceowner membuka /owner/spaces", owner, MySpacesPage],
    ["spaceowner membuka /owner/spaces/new", owner, NewSpacePage],
    ["customer dengan is_spaceowner membuka /owner/spaces/new", upgraded, NewSpacePage],
    ["superadmin membuka /owner/spaces/new", { role: "superadmin" }, NewSpacePage],
    ["co_admin membuka /owner/spaces/new", coAdmin, NewSpacePage],
    ["customer membuka /my-balance", plain, MyBalancePage],
    ["customer membuka /profile", plain, ProfilePage],
    ["customer dengan is_spaceowner membuka /owner/profile", upgraded, OwnerProfilePage],
    ["co_admin membuka /profile", coAdmin, ProfilePage],
  ])("%s boleh", async (_name, who, page) => {
    visitor(who);
    await expect(page()).resolves.toBeTruthy();
  });

  const upgradePage = () => BecomeSpaceownerPage({ searchParams: Promise.resolve({ next: "/owner/finance" }) });
  const registerHost = () => AuthPage({ searchParams: Promise.resolve({ mode: "register", role: "PROVIDER" }) });
  test.each([
    ["space owner membuka /become-spaceowner", upgraded, upgradePage, "/owner/spaces"],
    ["admin membuka /become-spaceowner", coAdmin, upgradePage, "/owner/spaces"],
    ["customer membuka /owner/onboarding", plain, OnboardingPage, "/become-spaceowner"],
    ["admin membuka /owner/onboarding", coAdmin, OnboardingPage, "/admin/verify-identity"],
    ["customer membuka pendaftaran space owner", plain, registerHost, "/become-spaceowner"],
    ["customer membuka /auth", plain, () => AuthPage({ searchParams: Promise.resolve({}) }), "/explore"],
    ["customer membuka /auth dengan tujuan", plain, () => AuthPage({ searchParams: Promise.resolve({ next: "/my-bookings" }) }), "/my-bookings"],
    ["tujuan ke situs lain", plain, () => AuthPage({ searchParams: Promise.resolve({ next: "//jahat.test" }) }), "/explore"],
    ["tujuan kembali ke /auth", plain, () => AuthPage({ searchParams: Promise.resolve({ next: "/auth?next=/auth" }) }), "/explore"],
  ])("%s dialihkan", async (_name, who, page, to) => {
    visitor(who);
    await expect(page()).rejects.toThrow(`REDIRECT ${to}`);
  });

  test("halaman upgrade untuk customer, verifikasi untuk space owner, dan 403 untuk tamu", async () => {
    visitor(plain);
    await expect(upgradePage()).resolves.toBeTruthy();
    visitor(upgraded);
    await expect(OnboardingPage()).resolves.toBeTruthy();
    visitor(guest);
    await expect(upgradePage()).rejects.toThrow("FORBIDDEN");
  });

  test("/auth tetap terbuka untuk tamu dan untuk hasil konfirmasi email", async () => {
    visitor(guest);
    await expect(AuthPage({ searchParams: Promise.resolve({}) })).resolves.toBeTruthy();
    visitor(plain);
    await expect(AuthPage({ searchParams: Promise.resolve({ verified: "1" }) })).resolves.toBeTruthy();
  });

  test("judul halaman tidak bocor lewat metadata", async () => {
    visitor(plain);
    await expect(usersTitle()).rejects.toThrow("NOT_FOUND");
    await expect(ownerTitle()).rejects.toThrow("FORBIDDEN");
    await expect(newSpaceTitle()).rejects.toThrow("FORBIDDEN");
  });

  test("token yang ditolak auth-service dianggap belum login, dan token rusak tidak dikirim", async () => {
    visitor({ role: "superadmin" }, 401);
    await expect(UsersPage()).rejects.toThrow("NOT_FOUND");
    const check = visitor(plain);
    cookie.token = "bukan jwt\n";
    await expect(ProfilePage()).rejects.toThrow("FORBIDDEN");
    expect(check).not.toHaveBeenCalled();
  });

  test("auth-service mati tidak membuka halaman", async () => {
    visitor({ role: "superadmin" }, 500);
    await expect(UsersPage()).rejects.toThrow("auth-service membalas 500");
  });
});

describe("logout()", () => {
  const assign = vi.fn();
  const reload = vi.fn();
  beforeEach(() => {
    // window.location di jsdom tidak bisa ditimpa per method.
    vi.stubGlobal("location", { ...window.location, protocol: "http:", assign, reload });
    assign.mockClear();
    reload.mockClear();
    // Modul mengingat bahwa browser sedang pindah halaman; pageshow menandai halamannya tampil lagi.
    window.dispatchEvent(new Event("pageshow"));
    setSession(null);
  });

  test("mencabut token, menghapus sesi, mereset pesan, lalu ke /", async () => {
    setSession(customer);
    const api = stubApi({ "POST /auth/logout": null });
    const unread = vi.fn();
    const off = onUnread(unread);
    await Promise.all([logout(), logout()]); // klik ganda
    off();
    expect(api).toHaveBeenCalledOnce();
    expect(api.mock.calls[0][1]).toMatchObject({ method: "POST", credentials: "include" }); // tokennya ada di cookie
    expect(getSession()).toBeNull();
    expect(unread).toHaveBeenCalledWith(0);
    expect(assign).toHaveBeenCalledExactlyOnceWith("/");
  });

  test("tetap keluar walau backend mati: cookie HttpOnly dihapus server Next.js", async () => {
    setSession(customer);
    const down = vi.fn().mockRejectedValue(new TypeError("fetch failed"));
    vi.stubGlobal("fetch", down);
    await logout();
    expect(down).toHaveBeenLastCalledWith("/api/session", { method: "DELETE" });
    expect(getSession()).toBeNull();
    expect(assign).toHaveBeenCalledWith("/");
  });

  test("tombol Keluar menampilkan proses dan tidak bisa diklik dua kali", async () => {
    setSession(customer);
    let finish = () => {};
    vi.stubGlobal("fetch", vi.fn(() => new Promise((resolve) => (finish = () => resolve(Response.json({ success: true, data: null }))))));
    render(<ProfileDropdown />);
    fireEvent.click(screen.getByRole("button", { name: "Menu akun Raka" }));
    fireEvent.click(screen.getByRole("button", { name: "Keluar" }));
    expect(screen.getByRole("button", { name: "Keluar…" })).toBeDisabled();
    await act(async () => finish());
    await waitFor(() => expect(assign).toHaveBeenCalledWith("/"));
    expect(router.replace).not.toHaveBeenCalled();
  });

  test.each([
    [401, null],
    [200, "u1"],
  ])("404 membuang data sesi hanya kalau backend menolak cookie-nya (%i)", async (status, left) => {
    vi.stubGlobal("matchMedia", () => ({ matches: false, addListener() {}, removeListener() {}, addEventListener() {}, removeEventListener() {} }));
    const fetchMock = vi.fn(async (url: string) =>
      url.endsWith("/users/me") ? Response.json({ success: status === 200, data: {}, error: null }, { status }) : Response.json({ success: true, data: url.endsWith("/conversations") ? [] : { unread_count: 0, notifications: [] } }),
    );
    vi.stubGlobal("fetch", fetchMock);
    setSession(customer);
    render(<Providers><NotFound /></Providers>);
    expect(screen.getByRole("link", { name: "Kembali ke halaman utama" })).toHaveAttribute("href", "/");
    await waitFor(() => expect(fetchMock.mock.calls.some(([url]) => url.endsWith("/users/me"))).toBe(true));
    await waitFor(() => expect(getSession()?.user.id ?? null).toBe(left));
  });
});

describe("data sesi di browser", () => {
  test("yang kedaluwarsa dianggap belum login", () => {
    setSession({ ...customer, expires_at: Date.now() - 1 });
    expect(getSession()).toBeNull();
  });

  test("token tidak pernah disimpan, walau backend mengirimnya", () => {
    setSession({ ...customer, access_token: "rahasia", refresh_token: "rahasia" } as Session);
    expect(JSON.stringify({ ...localStorage })).not.toContain("rahasia");
    expect(document.cookie).not.toContain("rahasia");
    expect(getSession()?.user.id).toBe("u1");
  });

  test("sesi versi lama yang memuat token dibuang", () => {
    localStorage.setItem("lockinspace.session", JSON.stringify({ ...customer, access_token: "lama" }));
    document.cookie = "lockinspace.token=lama; path=/";
    expect(getSession()).toBeNull();
    expect(localStorage).toHaveLength(0);
    expect(document.cookie).not.toContain("lama");
  });
});

import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { beforeEach, describe, expect, test, vi } from "vitest";
import { AdminAnalytics } from "@/app/admin/analytics/AdminAnalytics";
import { PayoutQueue } from "@/app/admin/payouts/PayoutQueue";
import { OwnerAnalytics } from "@/app/owner/analytics/OwnerAnalytics";
import { PayoutCard } from "@/app/owner/finance/PayoutCard";
import { CookieConsentBanner } from "@/components/CookieConsentBanner";
import { PrivacyRights } from "@/components/PrivacyRights";
import { DeleteAccount } from "@/components/profile/DeleteAccount";
import { getSession, setSession } from "@/lib/api";
import type { Analytics, OwnerPayouts, Payout, PlatformAnalytics } from "@/lib/types";
import { customer, render, stubApi } from "./helpers";

const toast = vi.hoisted(() => vi.fn());
vi.mock("@/app/owner/OwnerShell", () => ({ useOwner: () => ({ toast }) }));
vi.mock("@/app/admin/AdminShell", () => ({ useAdminToast: () => toast }));
// Gambarnya diperiksa di browser; di sini angka di tabelnya.
vi.mock("@/components/charts/plots", () => ({ default: () => null }));

const payout: Payout = {
  id: "p1", bank_name: "BCA", account_number: "••••••7890", account_holder: "Sari Dewi", currency: "IDR", amount: 250000, status: "PENDING",
  admin_note: null, processed_at: null, created_at: "2026-12-20T03:00:00Z", owner_id: "o1",
};
const mine: OwnerPayouts = {
  balances: [{ currency: "IDR", available: 900000 }],
  kyc_verified: true,
  bank_account: { bank_name: "BCA", account_number: "••••••7890", account_holder_name: "Sari Dewi", is_verified: true },
  payouts: [{ ...payout, status: "REJECTED", admin_note: "Nama rekening berbeda" }],
};
/** Isi request pertama dengan method itu. */
const sent = (mock: ReturnType<typeof stubApi>, method: string) => {
  const call = mock.mock.calls.find(([, init]) => init?.method === method);
  return call && JSON.parse(String(call[1]?.body));
};

beforeEach(() => {
  HTMLDialogElement.prototype.showModal = function () { this.open = true; };
  HTMLDialogElement.prototype.close = function () { this.open = false; };
  localStorage.clear();
  toast.mockClear();
  setSession(customer);
});

describe("tarik saldo", () => {
  test("Tarik Semua mengisi seluruh saldo, dan nominal di atas saldo tidak bisa dikirim", async () => {
    const api = stubApi({ "GET /owner/payouts": mine, "POST /owner/payouts": payout });
    render(<PayoutCard />);
    const amount = await screen.findByLabelText("Nominal (IDR)");
    const submit = screen.getByRole("button", { name: "Tarik saldo" });
    expect(submit).toBeDisabled();
    fireEvent.change(amount, { target: { value: "900001" } });
    expect(submit).toBeDisabled();
    expect(screen.getByText("Maksimal Rp900.000")).toBeVisible();
    fireEvent.click(screen.getByRole("button", { name: "Tarik Semua" }));
    expect(amount).toHaveValue("900.000");
    fireEvent.click(submit);
    await waitFor(() => expect(toast).toHaveBeenCalledWith("Payout Rp900.000 diajukan. Admin akan memprosesnya."));
    expect(sent(api, "POST")).toEqual({ amount: 900000, currency: "IDR" });
  });

  test("riwayat menampilkan status dan catatan admin", async () => {
    stubApi({ "GET /owner/payouts": mine });
    render(<PayoutCard />);
    const history = within(await screen.findByRole("region", { name: "Riwayat payout" }));
    expect(history.getByText("Ditolak")).toBeInTheDocument();
    expect(history.getByText("Nama rekening berbeda")).toBeInTheDocument();
  });

  test("tanpa rekening atau identitas terverifikasi tombolnya mati dan langkahnya dijelaskan", async () => {
    stubApi({ "GET /owner/payouts": { ...mine, kyc_verified: false, bank_account: null } });
    render(<PayoutCard />);
    fireEvent.click(await screen.findByRole("button", { name: "Tarik Semua" }));
    expect(screen.getByRole("button", { name: "Tarik saldo" })).toBeDisabled();
    expect(screen.getByText("Saldo bisa ditarik setelah identitasmu terverifikasi.")).toBeVisible();
    expect(screen.getByRole("link", { name: "Isi rekening bank" })).toHaveAttribute("href", "/owner/onboarding");
  });
});

test("admin tidak bisa memutuskan penarikannya sendiri", async () => {
  setSession({ ...customer, user: { ...customer.user, id: "adm", role: "superadmin" } });
  stubApi({ "GET /admin/payouts": [{ ...payout, owner_id: "adm" }] });
  render(<PayoutQueue />);
  expect(await screen.findByText("Ini penarikanmu sendiri, jadi harus diputuskan admin lain.")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Tolak" })).not.toBeInTheDocument();
});

test("admin menolak payout dengan alasan wajib", async () => {
  const api = stubApi({ "GET /admin/payouts": [{ ...payout, account_number: "1234567890", owner_name: "Studio Sari" }], "PATCH /admin/payouts/p1": payout });
  render(<PayoutQueue />);
  fireEvent.click(await screen.findByRole("button", { name: "Tolak" }));
  const dialog = within(screen.getByRole("dialog"));
  const reason = dialog.getByLabelText(/Alasan penolakan/);
  expect(reason).toBeRequired();
  fireEvent.change(reason, { target: { value: "Rekening tidak cocok" } });
  fireEvent.click(dialog.getByRole("button", { name: "Tolak" }));
  await waitFor(() => expect(toast).toHaveBeenCalledWith("Payout ditolak. Rp250.000 kembali ke saldo Studio Sari."));
  expect(sent(api, "PATCH")).toEqual({ status: "REJECTED", admin_note: "Rekening tidak cocok" });
});

describe("cookie dan hapus akun", () => {
  test.each([
    ["Terima Semua", "all"],
    ["Hanya Esensial", "essential"],
  ])("%s disimpan dan banner tidak tampil lagi", (button, saved) => {
    const { unmount } = render(<CookieConsentBanner />);
    expect(screen.getByRole("link", { name: "Baca kebijakan privasi" })).toHaveAttribute("href", "/info/privacy");
    fireEvent.click(screen.getByRole("button", { name: button }));
    expect(localStorage.getItem("lockinspace_cookie_consent")).toBe(saved);
    expect(screen.queryByRole("region", { name: "Cookie" })).toBeNull();
    unmount();
    render(<CookieConsentBanner />);
    expect(screen.queryByRole("region", { name: "Cookie" })).toBeNull();
  });

  test("pilihan cookie bisa diganti dari halaman privasi", () => {
    localStorage.setItem("lockinspace_cookie_consent", "all");
    render(<><PrivacyRights /><CookieConsentBanner /></>);
    expect(screen.getByRole("link", { name: "Buka penghapusan akun" })).toHaveAttribute("href", "/profile#delete-account");
    fireEvent.click(screen.getByRole("button", { name: "Ubah pilihan cookie" }));
    expect(screen.getByRole("region", { name: "Cookie" })).toBeVisible();
  });

  test("akun baru terhapus setelah password dan kata HAPUS diisi", async () => {
    const assign = vi.fn();
    vi.stubGlobal("location", { ...window.location, protocol: "http:", assign });
    const api = stubApi({ "POST /profile/delete-account": null });
    render(<DeleteAccount hasPassword />);
    fireEvent.click(screen.getByRole("button", { name: "Hapus akun" }));
    const submit = screen.getByRole("button", { name: "Hapus permanen" });
    fireEvent.change(screen.getByLabelText("Password saat ini"), { target: { value: "rahasia-uji" } });
    fireEvent.change(screen.getByLabelText(/Ketik HAPUS/), { target: { value: "hapus" } });
    expect(submit).toBeDisabled();
    fireEvent.change(screen.getByLabelText(/Ketik HAPUS/), { target: { value: "HAPUS" } });
    fireEvent.click(submit);
    await waitFor(() => expect(assign).toHaveBeenCalledWith("/"));
    expect(sent(api, "POST")).toEqual({ current_password: "rahasia-uji", confirm: "HAPUS" });
    expect(getSession()).toBeNull();
    vi.unstubAllGlobals();
  });

  test("akun tanpa password diminta baru saja login", () => {
    render(<DeleteAccount hasPassword={false} />);
    fireEvent.click(screen.getByRole("button", { name: "Hapus akun" }));
    expect(screen.queryByLabelText("Password saat ini")).toBeNull();
    expect(screen.getByText(/10 menit terakhir/)).toBeVisible();
  });
});

describe("analitik", () => {
  const months = ["2026-07", "2026-08", "2026-09", "2026-10", "2026-11", "2026-12"];
  test("owner melihat ringkasan, dan kartu yang belum ada datanya bilang begitu", async () => {
    const data: Analytics = {
      total_bookings: 3, active_bookings: 1, pending_cancellations: 0, total_views: 9, spaces: [],
      revenue: [{ currency: "IDR", this_month: 600000, months: months.map((month, i) => ({ month, revenue: i === 5 ? 600000 : 0 })) }],
      occupancy_percent: 12.5, booked_hours: 6,
      rooms: [{ room_id: "r1", name: "Studio A", space_title: "Ruang Gema", booked_hours: 6, open_hours: 48, occupancy_percent: 12.5 }],
      peak_hours: [{ hour: 8, bookings: 0 }, { hour: 9, bookings: 0 }],
    };
    stubApi({ "GET /owner/analytics": data });
    render(<OwnerAnalytics />);
    const revenue = within(await screen.findByRole("region", { name: "Pendapatan bulanan" }));
    expect(revenue.getByRole("row", { name: "Des Rp600.000", hidden: true })).toBeInTheDocument();
    expect(within(screen.getByRole("region", { name: "Okupansi per room" })).getByText("6 dari 48 jam")).toBeInTheDocument();
    expect(within(screen.getByRole("region", { name: "Jam paling ramai" })).getByText("Belum ada booking untuk dihitung.")).toBeVisible();
    expect(screen.getByText("6 jam")).toBeVisible();
    expect(screen.queryByRole("group", { name: "Mata uang" })).toBeNull();
  });

  test("admin berpindah mata uang tanpa angkanya dijumlahkan", async () => {
    const base: PlatformAnalytics = {
      currency: "IDR", gmv: 1000000, success: 4, cancelled: 1, voucher_subsidy: 50000, voucher_attempts: 4, voucher_success: 3, voucher_conversion_percent: 75,
      months: months.map((month) => ({ month, gmv: 0, success: 1, cancelled: 0 })),
      vouchers: [{ code: "HEMAT20", funded_by: "admin", attempts: 4, success: 3, conversion_percent: 75 }],
    };
    stubApi({ "GET /admin/analytics": [base, { ...base, currency: "AUD", gmv: 300, vouchers: [] }] });
    render(<AdminAnalytics />);
    expect(await screen.findByText("Rp1.000.000")).toBeVisible();
    expect(screen.getByText("4 sukses, 1 batal")).toBeVisible();
    expect(screen.getByText("Konversi 75%, 3 dari 4")).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "AUD" }));
    expect(screen.getByText("A$300")).toBeVisible();
    expect(screen.queryByText("Rp1.000.000")).toBeNull();
    expect(screen.getByText("Belum ada voucher yang dipakai.")).toBeVisible();
  });
});

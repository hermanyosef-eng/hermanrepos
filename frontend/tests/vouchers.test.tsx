import { fireEvent, render as renderPlain, screen, waitFor, within } from "@testing-library/react";
import { beforeEach, describe, expect, test, vi } from "vitest";
import { BookingPicker } from "@/app/(site)/spaces/[slug]/BookingPicker";
import { MyBookings } from "@/app/(site)/my-bookings/MyBookings";
import { VouchersAdmin } from "@/app/admin/vouchers/VouchersAdmin";
import { OwnerVouchers } from "@/app/owner/vouchers/OwnerVouchers";
import { FinanceReport } from "@/components/FinanceReport";
import { setSession } from "@/lib/api";
import type { CommissionTier, FinanceReport as Report, MyBooking, Voucher } from "@/lib/types";
import { voucherStatus } from "@/lib/vouchers";
import { availability, customer, inLocale, price, render, REGIONS, space, stubApi } from "./helpers";

const voucher: Voucher = {
  id: "v1", code: "HEMAT20", name: "Promo akhir tahun", discount_percent: 20, max_discount_amount: 50000, min_transaction: 100000, currency: "IDR",
  usage_limit: 10, used_count: 3, space_id: null, starts_at: null, ends_at: null, is_active: true, activations: 2, activated: false, is_public: false, description: "", terms: "", image_url: "", windows: [], min_hours: 0, room_ids: [],
};
type Handler = (init?: RequestInit) => unknown;

/** Seperti stubApi, tetapi jawabannya bisa bergantung pada isi request. Error ditulis sebagai { fail: kode }. */
function serve(routes: Record<string, Handler>) {
  const mock = vi.fn(async (input: string, init?: RequestInit) => {
    const key = `${init?.method ?? "GET"} ${new URL(input).pathname.replace("/api/v1", "")}`;
    if (!routes[key]) throw new Error(`Request tidak terduga: ${key}`);
    const data = routes[key](init) as { fail?: string };
    if (data instanceof Response) return data;
    if (data?.fail) return Response.json({ success: false, message: data.fail, data: null, error: { code: data.fail } }, { status: 422 });
    return Response.json({ success: true, message: "OK", data, error: null });
  });
  vi.stubGlobal("fetch", mock);
  return mock;
}
const bodyOf = (init?: RequestInit) => JSON.parse(String(init?.body));
const now = new Date();

beforeEach(() => {
  HTMLDialogElement.prototype.showModal = function () { this.open = true; };
  HTMLDialogElement.prototype.close = function () { this.open = false; };
  window.history.replaceState(null, "", "/");
  setSession(customer);
});

describe("checkout", () => {
  const discounted = { ...price, discount_amount: 70000, tax_amount: 30800, total_paid_amount: 315800, voucher_code: "HEMAT20" };
  const calculate: Handler = (init) => {
    const { voucher_code: code } = bodyOf(init);
    return code === "" ? price : code === "HEMAT20" ? discounted : { fail: "VOUCHER_EXPIRED" };
  };

  test("voucher mengubah rincian harga dan ikut terkirim saat booking", async () => {
    const assign = vi.fn();
    vi.stubGlobal("location", { ...window.location, search: "", assign });
    const booked = vi.fn();
    serve({
      "GET /spaces/s1/availability": () => availability,
      "POST /bookings/calculate": calculate,
      "POST /bookings": (init) => (booked(bodyOf(init)), { payment_url: "http://pay.test" }),
    });
    render(<BookingPicker space={space} />);
    fireEvent.click(await screen.findByRole("button", { name: "Mulai 09.00" }));
    const summary = await screen.findByRole("region", { name: "Rincian harga" });
    expect(summary).not.toHaveTextContent("Diskon voucher");

    fireEvent.change(screen.getByLabelText("Kode voucher"), { target: { value: "lama" } });
    fireEvent.click(screen.getByRole("button", { name: "Pakai" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("Voucher ini belum mulai atau sudah berakhir.");
    expect(screen.getByRole("button", { name: "Mulai 09.00" })).toHaveAttribute("aria-pressed", "true");

    await waitFor(() => expect(screen.getByRole("button", { name: "Pakai" })).toBeEnabled());
    fireEvent.change(screen.getByLabelText("Kode voucher"), { target: { value: " hemat20 " } });
    fireEvent.click(screen.getByRole("button", { name: "Pakai" }));
    expect(await screen.findByText("Voucher HEMAT20 dipakai")).toBeInTheDocument();
    expect(summary).toHaveTextContent("Diskon voucher−Rp70.000Biaya adminRp5.000Pajak (PPN 11%)Rp30.800Total bayarRp315.800");
    fireEvent.click(screen.getByRole("button", { name: "Kunci slot & bayar" }));
    await waitFor(() => expect(assign).toHaveBeenCalledWith("http://pay.test"));
    expect(booked).toHaveBeenCalledWith(expect.objectContaining({ voucher_code: "HEMAT20" }));
    expect(Object.keys(booked.mock.calls[0][0])).not.toContain("total_price");
  });

  test("kuota habis saat membayar: slot tetap, harga kembali tanpa voucher", async () => {
    serve({ "GET /spaces/s1/availability": () => availability, "POST /bookings/calculate": calculate, "POST /bookings": () => ({ fail: "VOUCHER_USED_UP" }) });
    render(<BookingPicker space={space} />);
    fireEvent.click(await screen.findByRole("button", { name: "Mulai 09.00" }));
    fireEvent.change(await screen.findByLabelText("Kode voucher"), { target: { value: "HEMAT20" } });
    fireEvent.click(screen.getByRole("button", { name: "Pakai" }));
    await screen.findByText("Voucher HEMAT20 dipakai");
    fireEvent.click(screen.getByRole("button", { name: "Kunci slot & bayar" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("Kuota voucher ini sudah habis.");
    expect(await screen.findByText("Rp393.500")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Mulai 09.00" })).toHaveAttribute("aria-pressed", "true");
  });
});

describe("owner", () => {
  beforeEach(() => setSession({ ...customer, user: { ...customer.user, is_spaceowner: true } }));

  test("membuat voucher sendiri dengan catatan pendapatan, dan mengaktifkan voucher platform", async () => {
    const saved = vi.fn();
    const platform = { ...voucher, id: "p1", code: "PLATFORM10" };
    // Jawaban berurutan: kode buatan sistem, lalu kode yang diketik ternyata sudah ada.
    const codes = [{ code: "K7MN2PQR", available: true }, { code: "HEMAT20", available: false }];
    const mock = serve({
      "GET /owner/vouchers/code": () => codes.shift(),
      "GET /provider/spaces": () => [space, { ...space, id: "s2", title: "Harbour", currency: "AUD" }],
      "GET /owner/vouchers/platform": () => [platform],
      "GET /owner/vouchers": () => [voucher],
      "POST /owner/vouchers": (init) => (saved(bodyOf(init)), voucher),
      "PUT /owner/vouchers/platform/p1": () => ((platform.activated = true), null),
    });
    render(<OwnerVouchers />);
    expect(await screen.findByRole("heading", { name: "HEMAT20" })).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Buat voucher" }));
    const form = screen.getByRole("dialog");
    expect(form).toHaveTextContent("pendapatanmu dipotong dulu");
    const codeInput = within(form).getByLabelText(/^Kode/);
    fireEvent.click(within(form).getByRole("button", { name: "Buat kode otomatis" }));
    await waitFor(() => expect(codeInput).toHaveValue("K7MN2PQR"));
    expect(within(form).getByText("Kode ini bisa dipakai.")).toBeInTheDocument();
    fireEvent.change(codeInput, { target: { value: "hemat20" } });
    fireEvent.blur(codeInput);
    expect(await within(form).findByText(/Kode ini sudah dipakai/)).toBeInTheDocument();
    fireEvent.change(codeInput, { target: { value: "SYD5" } });
    fireEvent.change(within(form).getByLabelText(/^Nama/), { target: { value: "Sydney" } });
    fireEvent.change(within(form).getByLabelText("Diskon (%)"), { target: { value: "12.5" } });
    // Ganti space tidak boleh menghapus isian yang sudah ada.
    fireEvent.change(within(form).getByLabelText("Kuota pemakaian"), { target: { value: "5" } });
    fireEvent.change(within(form).getByLabelText("Berlaku di"), { target: { value: "s2" } });
    expect(within(form).getByLabelText("Mata uang")).toBeDisabled();
    expect(within(form).getByLabelText("Mata uang")).toHaveValue("AUD");
    fireEvent.click(within(form).getByRole("button", { name: "Tambah hari dan jam" }));
    fireEvent.change(within(form).getByLabelText("Hari"), { target: { value: "3" } });
    fireEvent.change(within(form).getByLabelText("Sampai jam"), { target: { value: "13:00" } });
    fireEvent.change(within(form).getByLabelText(/^Minimal jam per booking/), { target: { value: "2" } });
    fireEvent.click(within(form).getByRole("button", { name: "Simpan" }));
    await waitFor(() => expect(saved).toHaveBeenCalled());
    expect(saved.mock.calls[0][0]).toEqual({ code: "SYD5", name: "Sydney", discount_percent: 12.5, free_addon_id: null, max_discount_amount: null, min_transaction: 0, usage_limit: 5,
      currency: "AUD", space_id: "s2", starts_at: null, ends_at: null, is_active: true, is_public: false, description: "", terms: "", image_url: "", windows: [{ days: [3], from: "09:00", to: "13:00" }], min_hours: 2, room_ids: [] });

    const use = screen.getByRole("switch", { name: "Pakai PLATFORM10 di space saya" });
    expect(use).toHaveAttribute("aria-checked", "false");
    fireEvent.click(use);
    await waitFor(() => expect(screen.getByRole("switch", { name: "Pakai PLATFORM10 di space saya" })).toHaveAttribute("aria-checked", "true"));
    expect(mock.mock.calls.some(([, init]) => init?.method === "PUT")).toBe(true);
  });

  const row: Report["transactions"][number] = { booking_id: "b1", invoice_number: "INV-ID-202612-0001", paid_at: "2026-12-05T03:00:00Z", space_title: "Ruang Gema", currency: "IDR", timezone: "Asia/Jakarta",
    subtotal_amount: 200000, addon_amount: 0, platform_discount: 0, owner_discount: 40000, admin_fee_amount: 5000, tax_amount: 17600, total_paid_amount: 182600, commission_rate: 20, commission_amount: 32000, cancel_penalty_amount: 0, owner_net_amount: 128000, refund_amount: 0, cancelled: false, payout_status: "READY" };
  const report = (month: number): Report => ({
    year: now.getFullYear(), month, transactions: [row],
    totals: [{ currency: "IDR", transactions: 1, subtotal_amount: 200000, addon_amount: 0, platform_discount: 0, owner_discount: 40000, admin_fee_amount: 5000, tax_amount: 17600, commission_amount: 32000, cancel_penalty_amount: 0, owner_net_amount: 128000, refunds: 2, refunded_amount: 90000 }],
    tiers: [{ currency: "IDR", revenue_30_days: 20000000, commission_rate: 20, min_monthly_revenue: 10000000, next: { currency: "IDR", min_monthly_revenue: 50000000, max_monthly_revenue: null, commission_rate: 15 } }],
  });

  test("laporan: tier aktif, kemajuan, angka bulan ini, dan unduhan sesuai bulan yang dipilih", async () => {
    URL.createObjectURL = vi.fn(() => "blob:csv");
    vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(() => undefined);
    const month = now.getMonth() + 1;
    const other = month === 1 ? 2 : 1;
    const mock = vi.fn(async (input: string) => {
      const q = new URL(input).searchParams;
      return q.get("format") ? new Response("csv") : Response.json({ success: true, message: "", data: report(Number(q.get("month"))), error: null });
    });
    vi.stubGlobal("fetch", mock);
    render(<FinanceReport role="owner" />);
    expect(await screen.findByRole("heading", { name: "Tier saat ini: 20%" })).toBeInTheDocument();
    expect(screen.getByRole("progressbar")).toHaveAttribute("aria-valuenow", "40");
    expect(screen.getByText("Rp30.000.000 lagi dan komisimu turun menjadi 15%.")).toBeInTheDocument();
    expect(screen.getByText("2 booking dibatalkan, Rp90.000 dikembalikan. Di atas hanya dihitung uang yang tidak dikembalikan.")).toBeInTheDocument();
    expect(screen.queryByText("Subsidi voucher")).not.toBeInTheDocument();
    const table = screen.getByRole("table");
    expect(within(table).getByText("Rp128.000")).toBeInTheDocument();
    fireEvent.change(screen.getByLabelText("Bulan"), { target: { value: String(other) } });
    await screen.findByRole("table");
    fireEvent.click(screen.getByRole("button", { name: "CSV" }));
    await waitFor(() => expect(mock.mock.calls.at(-1)![0]).toContain(`/owner/reports/finance?month=${other}&year=${now.getFullYear()}&format=csv&lang=id`));
  });

  test("laporan admin menampilkan GMV, subsidi, komisi, biaya admin, dan pajak", async () => {
    stubApi({ "GET /admin/reports/finance": { ...report(now.getMonth() + 1), tiers: undefined } });
    render(<FinanceReport role="admin" />);
    const terms = (await screen.findAllByRole("term")).map((x) => x.textContent);
    expect(terms).toEqual(["GMV", "Subsidi voucher", "Pendapatan komisi", "Biaya admin customer", "Total pajak"]);
    expect(screen.queryByRole("progressbar")).not.toBeInTheDocument();
  });
});

test("admin: tier komisi disimpan sebagai daftar batas bawah dan tarif", async () => {
  setSession({ ...customer, user: { ...customer.user, role: "superadmin" } });
  const tiers: CommissionTier[] = [
    { currency: "AUD", min_monthly_revenue: 0, max_monthly_revenue: 1000, commission_rate: 25 },
    { currency: "AUD", min_monthly_revenue: 1000, max_monthly_revenue: null, commission_rate: 20 },
  ];
  const saved = vi.fn();
  serve({
    "GET /admin/vouchers": () => [{ ...voucher, used_count: 10 }],
    "GET /admin/commission-tiers": () => tiers,
    "PUT /admin/commission-tiers": (init) => (saved(bodyOf(init)), tiers),
  });
  renderPlain(inLocale("id", <VouchersAdmin />, REGIONS.AU));
  expect(await screen.findByText("Kuota habis")).toBeInTheDocument();
  expect(screen.getByText("Dipakai 2 owner")).toBeInTheDocument();
  const form = await screen.findByRole("form", { name: "Tier komisi AUD" });
  expect(within(form).getAllByLabelText(/^Pendapatan mulai/)[0]).toHaveAttribute("readonly");
  fireEvent.change(within(form).getAllByLabelText("Komisi (%)")[1], { target: { value: "17.5" } });
  fireEvent.click(within(form).getByRole("button", { name: "Tambah tier" }));
  fireEvent.change(within(form).getAllByLabelText(/^Pendapatan mulai/)[2], { target: { value: "4000" } });
  fireEvent.change(within(form).getAllByLabelText("Komisi (%)")[2], { target: { value: "10" } });
  expect(form).toHaveTextContent("Sampai sebelum A$4.000");
  fireEvent.click(within(form).getByRole("button", { name: "Simpan" }));
  await waitFor(() =>
    expect(saved).toHaveBeenCalledWith({
      currency: "AUD",
      tiers: [{ min_monthly_revenue: 0, commission_rate: 25 }, { min_monthly_revenue: 1000, commission_rate: 17.5 }, { min_monthly_revenue: 4000, commission_rate: 10 }],
    }),
  );
});

test("co-admin hanya membaca tier komisi", async () => {
  setSession({ ...customer, user: { ...customer.user, role: "co_admin" } });
  serve({
    "GET /admin/vouchers": () => [],
    "GET /admin/commission-tiers": () => [{ currency: "AUD", min_monthly_revenue: 0, max_monthly_revenue: null, commission_rate: 25 }],
  });
  renderPlain(inLocale("id", <VouchersAdmin />, REGIONS.AU));
  const form = await screen.findByRole("form", { name: "Tier komisi AUD" });
  expect(within(form).getByLabelText("Komisi (%)")).toHaveAttribute("readonly");
  expect(within(form).queryByRole("button", { name: "Simpan" })).not.toBeInTheDocument();
  expect(screen.getByText("Hanya superadmin yang bisa mengubah tier ini.")).toBeInTheDocument();
});

test("status voucher", () => {
  const at = Date.parse("2026-12-26T00:00:00Z");
  const status = (changes: Partial<Voucher>) => voucherStatus({ ...voucher, ...changes }, at);
  expect(status({})).toBe("active");
  expect(status({ is_active: false })).toBe("inactive");
  expect(status({ used_count: 10 })).toBe("usedUp");
  expect(status({ usage_limit: null, used_count: 999 })).toBe("active");
  expect(status({ starts_at: "2026-12-27T00:00:00Z" })).toBe("scheduled");
  expect(status({ ends_at: "2026-12-26T00:00:00Z" })).toBe("expired");
});

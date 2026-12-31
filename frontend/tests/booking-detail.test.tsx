import { screen, within } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import { DetailModal } from "@/app/(site)/my-bookings/DetailModal";
import type { MyBooking } from "@/lib/types";
import { render } from "./helpers";

test("detail booking memuat rincian harga, add-on, dan tagihan susulan", async () => {
  HTMLDialogElement.prototype.showModal = function () {
    this.open = true;
  };
  HTMLDialogElement.prototype.close = function () {
    this.open = false;
  };
  const booking = {
    id: "b1", space_title: "Ruang Gema", status: "CONFIRMED", currency: "IDR", timezone: "Asia/Jakarta", duration_hours: 2,
    start_time: "2027-01-05T02:00:00Z", end_time: "2027-01-05T04:00:00Z", invoice_number: "INV-9", payment_method: "qris",
    subtotal_amount: 200000, discount_amount: 20000, voucher_code: "HEMAT", admin_fee_amount: 5000, tax_rate: 11, tax_amount: 23650,
    total_price: 228650, cancel_penalty_amount: 0, refund_amount: 0, space_slug: "ruang-gema", space_address: "Jl. Kemang",
    addons: [{ addon_id: "a", name: "Kopi", quantity: 2, unit_price: 10000, amount: 20000 }],
  } as unknown as MyBooking;
  const order = { id: "o1", kind: "ADDON", lines: [{ addon_id: "t", name: "Teh", quantity: 1, amount: 8000 }], total: 8880, status: "PAID", served_at: null };
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({ success: true, message: "", data: [order], error: null })));

  render(<DetailModal booking={booking} onClose={() => undefined} />);
  const dialog = within(screen.getByRole("dialog"));
  expect(dialog.getByText("Kopi × 2")).toBeInTheDocument();
  expect(dialog.getByText("Voucher HEMAT")).toBeInTheDocument();
  expect(dialog.getByText("INV-9")).toBeInTheDocument();
  expect(await dialog.findByText(/Teh × 1/)).toBeInTheDocument();
  expect(dialog.getByRole("link", { name: "Lihat halaman space" })).toHaveAttribute("href", "/spaces/ruang-gema");
});

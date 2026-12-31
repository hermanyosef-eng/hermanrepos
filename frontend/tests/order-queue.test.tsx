import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import { OrderQueue } from "@/app/owner/addons/OrderQueue";
import type { OwnerOrder } from "@/lib/types";
import { render } from "./helpers";

test("antrean pesanan: tandai selesai, dan tolak baru terkirim sesudah dikonfirmasi", async () => {
  const order: OwnerOrder = {
    id: "o1", booking_id: "b1", kind: "ADDON", lines: [{ addon_id: "a", name: "Kopi", quantity: 2, amount: 20000 }], addon_amount: 20000, rent_amount: 0,
    tax_amount: 2200, card_fee_amount: 0, total: 22200, currency: "IDR", status: "PAID", served_at: null, created_at: "2026-12-30T02:00:00Z",
    space_title: "Ruang Gema", start_time: "2026-12-31T02:00:00Z", end_time: "2026-12-31T04:00:00Z", timezone: "Asia/Jakarta", invoice_number: "INV-1",
  };
  const sent: string[] = [];
  vi.stubGlobal("fetch", vi.fn(async (input: string, init?: RequestInit) => {
    if (init?.method === "POST") sent.push(input.replace(/^.*\/api\/v1/, ""));
    return Response.json({ success: true, message: "", data: [order], error: null });
  }));
  HTMLDialogElement.prototype.showModal = function () {
    this.open = true;
  };
  HTMLDialogElement.prototype.close = function () {
    this.open = false;
  };
  render(<OrderQueue />);

  expect(await screen.findByText("Kopi × 2")).toBeInTheDocument();
  fireEvent.click(screen.getByRole("button", { name: "Tandai selesai" }));
  await waitFor(() => expect(sent).toEqual(["/owner/orders/o1/serve"]));

  await waitFor(() => expect(screen.getByRole("button", { name: "Tolak & refund" })).toBeEnabled());
  fireEvent.click(screen.getByRole("button", { name: "Tolak & refund" }));
  expect(sent).toHaveLength(1);
  fireEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Tolak & refund" }));
  await waitFor(() => expect(sent[1]).toBe("/owner/orders/o1/reject"));
});

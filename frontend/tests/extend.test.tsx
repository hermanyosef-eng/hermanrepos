import { fireEvent, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { ExtendModal } from "@/app/(site)/my-bookings/ExtendModal";
import type { MyBooking } from "@/lib/types";
import { render, stubApi } from "./helpers";

const booking = { id: "b1", room_id: "r1", space_title: "Studio A", end_time: "2027-02-01T04:00:00Z", timezone: "Asia/Jakarta", payment_method: "qris", currency: "IDR" } as MyBooking;
const charge = { total: 222000, tax_amount: 22000, currency: "IDR" };

function open(status: string, methods: string[] = ["qris", "va", "card", "balance"]) {
  const fetchMock = stubApi({
    "GET /packages/mine": [],
    "GET /bookings/methods": { methods },
    "POST /bookings/b1/extend/calculate": charge,
    "POST /bookings/b1/extend": { booking, charge: { status } },
  });
  const done = vi.fn();
  render(<ExtendModal booking={booking} onClose={() => undefined} onDone={done} />);
  return { fetchMock, done };
}

const submit = () => screen.getByRole("button", { name: /bayar/i });

// jsdom belum punya dialog modal.
beforeEach(() => {
  HTMLDialogElement.prototype.showModal = function () {
    this.open = true;
  };
  HTMLDialogElement.prototype.close = function () {
    this.open = false;
  };
});
afterEach(() => vi.unstubAllGlobals());

describe("tambah jam", () => {
  test("harga tampil sebelum bayar", async () => {
    open("PAID");
    expect(await screen.findByText(/222\.000/)).toBeTruthy();
  });

  test("tagihan yang dikembalikan tidak dianggap berhasil", async () => {
    const { done } = open("REFUNDED");
    await screen.findByText(/222\.000/);
    fireEvent.click(submit());
    expect(await screen.findByRole("alert")).toBeTruthy();
    expect(done).not.toHaveBeenCalled();
  });

  test("gateway asli memilih metodenya sendiri", async () => {
    const { fetchMock, done } = open("PAID", []);
    await vi.waitFor(() => expect(screen.queryAllByRole("radio")).toHaveLength(0));
    await screen.findByText(/222\.000/);
    fireEvent.click(submit());
    await vi.waitFor(() => expect(done).toHaveBeenCalled());
    const body = fetchMock.mock.calls.find(([url, init]) => url.endsWith("/extend") && init?.method === "POST")?.[1]?.body;
    expect(JSON.parse(String(body))).toEqual({ hours: 1, payment_method: "" });
  });
});

import { fireEvent, screen, waitFor } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import { BookingPicker } from "@/app/(site)/spaces/[slug]/BookingPicker";
import { setSession } from "@/lib/api";
import { availability, customer, price, render, space } from "./helpers";

test("booking yang dikirim ulang setelah koneksi putus memakai kunci yang sama, dan kunci baru setelah ditolak", async () => {
  setSession(customer);
  const assign = vi.fn();
  vi.stubGlobal("location", { ...window.location, search: "", assign });
  const keys: string[] = [];
  const reply = (data: unknown, status = 200, code?: string) => Response.json({ success: status < 300, message: "", data, error: code ? { code } : null }, { status });
  vi.stubGlobal("fetch", vi.fn(async (input: string, init?: RequestInit) => {
    if (input.includes("/availability")) return reply(availability);
    if (input.endsWith("/bookings/calculate")) return reply(price);
    if (input.includes("/vouchers/saved")) return reply([]);
    if (input.endsWith("/addons")) return reply([]);
    if (input.includes("/packages/")) return reply([]);
    keys.push(new Headers(init?.headers).get("Idempotency-Key") ?? "");
    if (keys.length === 1) throw new TypeError("koneksi putus");
    return keys.length === 2 ? reply(null, 409, "TOO_MANY_UNPAID") : reply({ payment_url: "http://pay.test" });
  }));
  render(<BookingPicker space={space} />);
  fireEvent.click(await screen.findByRole("button", { name: "Mulai 09.00" }));
  const pay = screen.getByRole("button", { name: "Kunci slot & bayar" });
  for (const n of [1, 2, 3]) {
    await waitFor(() => expect(pay).toBeEnabled());
    fireEvent.click(pay);
    await waitFor(() => expect(keys).toHaveLength(n));
  }
  await waitFor(() => expect(assign).toHaveBeenCalledWith("http://pay.test"));
  expect(keys[0]).toMatch(/^[0-9-]{16,64}$/);
  expect(keys[1]).toBe(keys[0]);
  expect(keys[2]).not.toBe(keys[0]);
});

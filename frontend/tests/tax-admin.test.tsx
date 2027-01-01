import { fireEvent, screen, waitFor } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import { TaxAdmin } from "@/app/admin/tax/TaxAdmin";
import { setSession } from "@/lib/api";
import { customer, render } from "./helpers";

test("saldo pajak tampil dan setoran terkirim", async () => {
  setSession({ ...customer, user: { ...customer.user, role: "superadmin" } });
  const sent: unknown[] = [];
  const totals = { currency: "IDR", collected: 50_000, returned: 11_000, remitted: 0 };
  vi.stubGlobal("fetch", vi.fn(async (_: string, init?: RequestInit) => {
    if (init?.method === "POST") sent.push(JSON.parse(String(init.body)));
    return Response.json({ success: true, message: "", data: { ppn_enabled: false, balances: [{ ...totals, outstanding: 39_000 }], periods: [{ ...totals, period: "2027-01" }], remittances: [] }, error: null });
  }));
  render(<TaxAdmin />);
  expect(await screen.findByText(/39\.000/)).toBeInTheDocument();
  fireEvent.change(screen.getByLabelText("Masa pajak"), { target: { value: "2027-01" } });
  fireEvent.change(screen.getByLabelText("Jumlah"), { target: { value: "39000" } });
  fireEvent.change(screen.getByLabelText("Tanggal setor"), { target: { value: "2027-01-10" } });
  fireEvent.change(screen.getByLabelText("Nomor bukti"), { target: { value: "NTPN-001" } });
  fireEvent.click(screen.getByRole("button", { name: "Simpan setoran" }));
  await waitFor(() => expect(sent).toEqual([{ currency: "IDR", period: "2027-01", amount: 39_000, paid_on: "2027-01-10", reference: "NTPN-001" }]));
});

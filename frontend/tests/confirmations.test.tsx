import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { beforeEach, expect, test, vi } from "vitest";
import { Overview } from "@/app/admin/Overview";
import { SpacesAdmin } from "@/app/admin/spaces/SpacesAdmin";
import { BankAccounts } from "@/components/BankAccounts";
import { CancelResponse } from "@/components/CancelResponse";
import { setSession } from "@/lib/api";
import { booking, customer, render, space, stubApi } from "./helpers";

beforeEach(() => {
  HTMLDialogElement.prototype.showModal = function () { this.open = true; };
  HTMLDialogElement.prototype.close = function () { this.open = false; };
  setSession({ ...customer, user: { ...customer.user, role: "superadmin" } });
});

test("pembatalan: jumlah refund tampil sebelum disetujui, dan baru dikirim setelah dikonfirmasi", async () => {
  const api = stubApi({ "POST /cancellations/c1/respond": null });
  const done = vi.fn();
  render(<CancelResponse id="c1" booking={{ ...booking, total_price: 393500, admin_fee_amount: 5000 }} onDone={done} />);
  fireEvent.click(screen.getByRole("button", { name: "Setujui pembatalan Ruang Gema" }));
  const dialog = screen.getByRole("dialog");
  expect(dialog).toHaveTextContent("Dikembalikan ke saldo customer");
  expect(dialog).toHaveTextContent("Rp388.500");
  expect(dialog).toHaveTextContent("Biaya admin Rp5.000 tidak dikembalikan.");
  expect(api).not.toHaveBeenCalled();
  fireEvent.click(within(dialog).getByRole("button", { name: "Tidak jadi" }));
  expect(screen.queryByRole("dialog")).not.toBeInTheDocument();

  fireEvent.click(screen.getByRole("button", { name: "Tolak pembatalan Ruang Gema" }));
  expect(screen.getByRole("dialog")).toHaveTextContent("Tidak ada uang yang dikembalikan");
  expect(api).not.toHaveBeenCalled();
  const reason = within(screen.getByRole("dialog")).getByRole("textbox", { name: /Alasan penolakan/ });
  expect(reason).toBeRequired();
  fireEvent.change(reason, { target: { value: "Studio sudah disiapkan" } });
  fireEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: /^Tolak/ }));
  await waitFor(() => expect(done).toHaveBeenCalledOnce());
  expect(api).toHaveBeenCalledWith(expect.any(String), expect.objectContaining({ body: '{"action":"reject","reason":"Studio sudah disiapkan"}' }));
  expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
});

test("daftar space admin: cari, saring status, dan pindah halaman di backend", async () => {
  const request = vi.fn(async (input: string) =>
    Response.json({ success: true, message: "OK", data: input.includes("tiles") ? [] : [space], error: null }, { headers: { "X-Total-Count": "45" } }),
  );
  vi.stubGlobal("fetch", request);
  render(<SpacesAdmin />);
  const spaceQueries = () => request.mock.calls.map(([url]) => url).filter((url) => url.includes("/admin/spaces?"));
  expect(await screen.findByText("Halaman 1 dari 3, 45 space")).toBeInTheDocument();
  fireEvent.click(screen.getByRole("button", { name: "Berikutnya" }));
  await waitFor(() => expect(spaceQueries().at(-1)).toContain("q=&status=&page=2"));
  fireEvent.click(screen.getByRole("button", { name: "Diturunkan" }));
  await waitFor(() => expect(spaceQueries().at(-1)).toContain("status=down&page=1"));
  fireEvent.change(screen.getByRole("searchbox"), { target: { value: "gema" } });
  await waitFor(() => expect(spaceQueries().at(-1)).toContain("q=gema&status=down&page=1"));
});

test("rekening tidak langsung terputus", async () => {
  const api = stubApi({ "DELETE /bank-accounts/k1": null });
  const changed = vi.fn(async () => undefined);
  const account = { id: "k1", bank_name: "BCA", account_number: "****1234", account_holder_name: "Ada", is_primary: true, is_verified: true };
  render(<BankAccounts country="ID" accounts={[account as never]} onChanged={changed} />);
  fireEvent.click(screen.getByRole("button", { name: "Putuskan BCA ****1234" }));
  expect(screen.getByRole("dialog")).toHaveTextContent("Ini satu-satunya rekeningmu");
  expect(api).not.toHaveBeenCalled();
  fireEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Putuskan rekening" }));
  await waitFor(() => expect(changed).toHaveBeenCalledOnce());
  expect(api).toHaveBeenCalledOnce();
});

test("menurunkan space butuh alasan; menyetujui tidak", async () => {
  const api = stubApi({
    "GET /admin/spaces": [space, { ...space, id: "s2", title: "Baru", is_active: false, is_available: false }],
    "GET /admin/landing-tiles": [],
    "PATCH /admin/spaces/s1": null,
    "PATCH /admin/spaces/s2": null,
  });
  render(<SpacesAdmin />);
  fireEvent.click(await screen.findByRole("button", { name: "Turunkan Ruang Gema" }));
  const dialog = screen.getByRole("dialog");
  const reason = within(dialog).getByRole("textbox", { name: /Alasan/ });
  expect(reason).toBeRequired();
  fireEvent.change(reason, { target: { value: "Fotonya bukan ruang ini" } });
  fireEvent.click(within(dialog).getByRole("button", { name: "Turunkan" }));
  await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
  expect(api).toHaveBeenCalledWith(expect.stringContaining("/admin/spaces/s1"), expect.objectContaining({ body: '{"is_active":false,"reason":"Fotonya bukan ruang ini"}' }));
  fireEvent.click(screen.getByRole("button", { name: "Setujui" }));
  await waitFor(() => expect(api).toHaveBeenCalledWith(expect.stringContaining("/admin/spaces/s2"), expect.objectContaining({ body: '{"is_active":true}' })));
});

test("ringkasan superadmin hanya memuat user dan sistem", async () => {
  stubApi({ "GET /admin/kyc": [{ id: "k1" }], "GET /admin/users": [{ role: "superadmin", is_active: true }, { role: "customer", is_active: false }] });
  render(<Overview />);
  expect(await screen.findByRole("link", { name: /Kelola user/ })).toHaveAttribute("href", "/admin/users");
  expect(screen.queryByRole("link", { name: /Payout/ })).not.toBeInTheDocument();
});

test("payout yang menunggu muncul di Perlu tindakan", async () => {
  setSession({ ...customer, user: { ...customer.user, role: "co_admin" } });
  const api = stubApi({
    "GET /admin/notifications": { count: 0, cancellations: [] }, "GET /admin/spaces": [], "GET /admin/tickets": [], "GET /admin/kyc": [],
    "GET /admin/payouts": [{ id: "p1" }, { id: "p2" }], "GET /admin/complaints": [], "GET /admin/users": [], "GET /admin/blog/posts": [],
  });
  render(<Overview />);
  const row = await screen.findByRole("link", { name: /Payout menunggu diproses/ });
  expect(row).toHaveTextContent("2");
  expect(row).toHaveAttribute("href", "/admin/payouts");
  expect(api).toHaveBeenCalledWith(expect.stringContaining("/admin/payouts?status=PENDING"), expect.anything());
});

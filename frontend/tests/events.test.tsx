import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import EventsPage from "@/app/(site)/events/page";
import EventPage from "@/app/(site)/events/[slug]/page";
import { TicketBox } from "@/components/TicketBox";
import { eventDays } from "@/lib/eventDates";
import { EventManager } from "@/components/EventManager";
import { setSession } from "@/lib/api";
import { eventWhen, getEvent, getEvents, type LockinEvent } from "@/lib/events";
import { customer, render } from "./helpers";

const event: LockinEvent = {
  id: "e1", slug: "open-mic", title: "Open Mic", description: "Datang dan tampil.", start: "2027-01-09T19:00", end: "2027-01-09T21:00",
  timezone: "Asia/Jakarta", currency: "IDR", sales_start: "", sales_end: "", tickets: [], venue: "Lantai 2", space_name: "Kemang Hub", city: "Jakarta", youtube: "aqz-KE-bpKQ", space_slug: "kemang-creative-hub", pinned: true, image: "",
};

const stub = (data: unknown, status = 200) => {
  const mock = vi.fn(async (_input: string, _init?: RequestInit) => Response.json({ success: status < 300, message: "", data, error: status < 300 ? null : { code: "NOT_FOUND" } }, { status }));
  vi.stubGlobal("fetch", mock);
  return mock;
};
const list = async (params: { page?: string; date?: string } = {}) => render(await EventsPage({ searchParams: Promise.resolve(params) }));

test("jadwal ditulis menurut jam acara, bukan zona server", () => {
  expect(eventWhen(event, "id")).toMatch(/9 Jan 2027.*19\.00.*21\.00 WIB$/);
  expect(eventWhen({ ...event, end: event.start, timezone: "Asia/Makassar" }, "id")).toMatch(/19\.00 WITA$/);
});

test("daftar event: sematan dan nomor halaman yang membawa tanggal", async () => {
  const mock = stub({ events: [event], total_pages: 3 });
  await list({ page: "2", date: "2027-01-09" });
  expect(String(mock.mock.calls[0][0])).toContain("/events?page=2&date=2027-01-09");
  expect(screen.getByRole("link", { name: /Open Mic/ })).toHaveAttribute("href", "/events/open-mic");
  expect(screen.getByText("Disematkan")).toBeInTheDocument();
  const nav = screen.getByRole("navigation", { name: "Halaman" });
  expect(within(nav).getByRole("link", { name: "2" })).toHaveAttribute("aria-current", "page");
  expect(within(nav).getByRole("link", { name: "3" })).toHaveAttribute("href", "/events?date=2027-01-09&page=3");
});

test("detail: deskripsi sebagai teks dan tombol ke space", async () => {
  stub(event);
  render(await EventPage({ params: Promise.resolve({ slug: "open-mic" }) }));
  expect(screen.getByRole("link", { name: "Lihat space" })).toHaveAttribute("href", "/spaces/kemang-creative-hub");
  expect(screen.getByText("Datang dan tampil.")).toBeInTheDocument();
  expect(screen.getByTitle("Open Mic")).toHaveAttribute("src", "https://www.youtube-nocookie.com/embed/aqz-KE-bpKQ");
});

test("event yang tidak ada berbeda dari server yang tidak menjawab", async () => {
  stub(null, 404);
  await expect(getEvent("lama")).resolves.toBeUndefined();
  vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("fetch failed")));
  await expect(getEvents()).resolves.toBeNull();
});

test("admin menyetujui pengajuan", async () => {
  setSession({ ...customer, user: { ...customer.user, role: "superadmin" } });
  const mock = stub([{ ...event, status: "PENDING", organizer_role: "spaceowner", reject_note: "" }]);
  render(<EventManager admin />);
  fireEvent.click(await screen.findByRole("button", { name: "Setujui" }));
  await waitFor(() => expect(mock.mock.calls.some(([url, init]) => String(url).endsWith("/admin/events/e1/approve") && init?.method === "POST")).toBe(true));
});

test("lama acara dan pembelian tiket", async () => {
  expect(eventDays("2027-02-05T10:00", "2027-02-07T22:00")).toBe(3);
  expect(eventDays("2027-02-05T21:00", "2027-02-06T02:00")).toBe(1);
  HTMLDialogElement.prototype.showModal = function () {
    this.open = true;
  };
  HTMLDialogElement.prototype.close = function () {
    this.open = false;
  };
  setSession(customer);
  const tickets = [
    { id: "t1", name: "Reguler", price: 50000, quota: 10, sold: 7, day: "", open: true },
    { id: "t2", name: "Nanti", price: 0, quota: 10, sold: 0, day: "2027-01-09", open: false },
  ];
  const mock = stub({ codes: [] });
  render(<TicketBox tickets={tickets} currency="IDR" />);
  expect(screen.getByText("Sisa 3")).toBeInTheDocument();
  expect(screen.getByText("Tidak sedang dijual")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Ambil tiket Nanti" })).not.toBeInTheDocument();
  fireEvent.click(screen.getByRole("button", { name: "Ambil tiket Reguler" }));
  fireEvent.change(screen.getByLabelText("Jumlah"), { target: { value: "2" } });
  expect(screen.getByText("Total Rp100.000, tanpa biaya admin")).toBeInTheDocument();
  fireEvent.click(screen.getByRole("button", { name: "Bayar" }));
  await waitFor(() => expect(mock.mock.calls.some(([url, init]) => String(url).endsWith("/admissions/t1/buy") && String(init?.body).includes('"quantity":2'))).toBe(true));
});

test("space owner melampirkan beberapa dokumen dan melihat bagi hasil", async () => {
  setSession({ ...customer, user: { ...customer.user, is_spaceowner: true } });
  const mock = vi.fn(async (input: string, init?: RequestInit) => {
    const data = String(input).endsWith("/terms") ? { commission_pct: 20 } : init?.method === "POST" ? {} : [];
    return Response.json({ success: true, message: "", data, error: null });
  });
  vi.stubGlobal("fetch", mock);
  render(<EventManager admin={false} />);
  expect(await screen.findByText("Bagian LockinSpace 20% dari penjualan tiket")).toBeInTheDocument();
  const input = screen.getByLabelText("Dokumen pendukung (wajib)");
  expect(input).toBeRequired();
  fireEvent.change(input, { target: { files: [new File(["a"], "proposal.pdf"), new File(["b"], "izin.pdf")] } });
  fireEvent.submit(input.closest("form")!);
  await waitFor(() => {
    const sent = mock.mock.calls.find(([, init]) => init?.method === "POST")?.[1]?.body as FormData;
    expect(sent.getAll("documents")).toHaveLength(2);
  });
});

test("pemindai tiket menandai yang sudah masuk, dan admin membatalkan event", async () => {
  setSession({ ...customer, user: { ...customer.user, role: "superadmin" } });
  const published = { ...event, status: "PUBLISHED", organizer_role: "spaceowner", reject_note: "", commission_pct: 20, tickets: [{ id: "t1", name: "Reguler", price: 1, quota: 10, sold: 4, day: "", open: true }] };
  const mock = vi.fn(async (input: string, init?: RequestInit) => {
    const url = String(input);
    const data = url.endsWith("/scan")
      ? { event_title: "Open Mic", type_name: "Reguler", timezone: "Asia/Jakarta", already_scanned: true, scanned_at: "2027-01-09T12:00:00Z" }
      : url.endsWith("/terms") ? { commission_pct: 20 } : init?.method === "POST" ? null : [published];
    return Response.json({ success: true, message: "", data, error: null });
  });
  vi.stubGlobal("fetch", mock);
  render(<EventManager admin />);
  expect(await screen.findByText("Reguler: 4 dari 10 terambil")).toBeInTheDocument();
  fireEvent.click(screen.getByRole("button", { name: "Scan tiket event" }));
  fireEvent.change(screen.getByLabelText("Atau ketik kode tiket"), { target: { value: "abc" } });
  fireEvent.click(screen.getByRole("button", { name: "Periksa" }));
  expect(await screen.findByText(/Sudah masuk hari ini jam 19/)).toBeInTheDocument();
  fireEvent.change(screen.getByLabelText("Alasan pembatalan"), { target: { value: "Batal" } });
  fireEvent.click(screen.getByRole("button", { name: "Batalkan dan refund semua", hidden: true }));
  await waitFor(() => expect(mock.mock.calls.some(([url]) => String(url).endsWith("/admin/events/e1/cancel"))).toBe(true));
});

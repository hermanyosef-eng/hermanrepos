import { fireEvent, render as renderPlain, screen, waitFor, within } from "@testing-library/react";
import { beforeEach, describe, expect, test, vi } from "vitest";
import { MyBookings } from "@/app/(site)/my-bookings/MyBookings";
import { BookingsTab } from "@/app/owner/dashboard/BookingsTab";
import { CalendarSync } from "@/app/owner/spaces/[id]/rooms/CalendarSync";
import { PolicyNote } from "@/components/PolicyNote";
import { setSession } from "@/lib/api";
import { dateIn } from "@/lib/hours";
import type { MyBooking, Transaction } from "@/lib/types";
import { availability, booking, customer, inLocale, render, space } from "./helpers";

type Reply = object | null | Response;
const fail = (status: number, code: string) => Response.json({ success: false, message: code, data: null, error: { code } }, { status });

function serve(routes: Record<string, (init?: RequestInit) => Reply>) {
  const mock = vi.fn(async (input: string, init?: RequestInit) => {
    const key = `${init?.method ?? "GET"} ${new URL(input).pathname.replace("/api/v1", "")}`;
    if (!routes[key]) throw new Error(`Request tidak terduga: ${key}`);
    const data = routes[key](init);
    return data instanceof Response ? data : Response.json({ success: true, message: "OK", data, error: null });
  });
  vi.stubGlobal("fetch", mock);
  return mock;
}
const bodyOf = (init?: RequestInit) => JSON.parse(String(init?.body));
const list = (...items: Partial<MyBooking>[]) => () => items.map((x) => ({ ...booking, ...x }));

beforeEach(() => {
  HTMLDialogElement.prototype.showModal = function () { this.open = true; };
  HTMLDialogElement.prototype.close = function () { this.open = false; };
  setSession(customer);
});

test("invoice bisa diunduh, juga untuk booking batal, dan penolakannya tampil sebagai pesan", async () => {
  URL.createObjectURL = vi.fn(() => "blob:pdf");
  const click = vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(function (this: HTMLAnchorElement) {
    expect(this.download).toBe("INV-ID-202612-0001.pdf");
  });
  let answer: () => Reply = () => new Response(new Blob(["%PDF-"]));
  const mock = serve({
    "GET /bookings/me": list(
      { id: "A" },
      { id: "B", space_title: "Belum Bayar", status: "PENDING_PAYMENT", invoice_number: null, cancel_quote: null, can_reschedule: false },
      { id: "C", space_title: "Batal", status: "CANCELLED", cancel_quote: null, can_reschedule: false, refund_amount: 175000, cancel_penalty_amount: 175000 },
    ),
    "GET /bookings/A/receipt": () => answer(),
  });
  render(<MyBookings />);
  const button = await screen.findByRole("button", { name: "Download Invoice (PDF) untuk Ruang Gema" });
  expect(button.closest("li")).toHaveTextContent("Terkonfirmasi");
  expect(screen.queryByRole("button", { name: /Invoice.*Belum Bayar/ })).not.toBeInTheDocument();
  const cancelled = screen.getByRole("button", { name: /Invoice.*Batal/ }).closest("li")!;
  expect(cancelled).toHaveTextContent("Dikembalikan ke saldomu: Rp175.000");
  expect(cancelled).toHaveTextContent("Denda pembatalan: Rp175.000");
  expect(within(cancelled).queryByRole("link", { name: /Google Calendar/ })).not.toBeInTheDocument();
  fireEvent.click(button);
  await waitFor(() => expect(click).toHaveBeenCalledOnce());
  const [url, init] = mock.mock.calls.at(-1)!;
  expect(url).toContain("/bookings/A/receipt?lang=id");
  expect(init?.credentials).toBe("include");
  answer = () => fail(422, "BOOKING_UNPAID");
  await waitFor(() => expect(button).toBeEnabled());
  fireEvent.click(button);
  expect(await screen.findByRole("alert")).toHaveTextContent("Invoice tersedia setelah booking dibayar.");
});

test("booking yang belum dibayar bisa dilanjutkan, selama slotnya masih ditahan", async () => {
  const assign = vi.fn();
  vi.stubGlobal("location", { ...window.location, assign });
  const unpaid = { status: "PENDING_PAYMENT", invoice_number: null, cancel_quote: null, can_reschedule: false } as const;
  serve({
    "GET /bookings/me": list({ ...unpaid, payable_until: new Date(Date.now() + 600_000).toISOString() }, { ...unpaid, id: "b2", space_title: "Terlambat" }),
    "GET /bookings/b1/payment": () => ({ payment_url: "http://pay.test/checkout/PAY-1" }),
  });
  render(<MyBookings />);
  const button = await screen.findByRole("button", { name: "Lanjutkan pembayaran Ruang Gema" });
  expect(button.closest("li")).toHaveTextContent(/Bayar sebelum .+, atau slotnya dilepas\./);
  expect(screen.getByRole("timer")).toHaveTextContent(/^Sisa (10:00|09:5\d)$/);
  expect(screen.queryByRole("button", { name: "Lanjutkan pembayaran Terlambat" })).not.toBeInTheDocument();
  expect(screen.getByText("Waktu bayarnya sudah habis dan slotnya dilepas.")).toBeInTheDocument();
  fireEvent.click(button);
  await waitFor(() => expect(assign).toHaveBeenCalledWith("http://pay.test/checkout/PAY-1"));
});

test("tombol bayar hilang saat hitung mundurnya habis", async () => {
  serve({ "GET /bookings/me": list({ status: "PENDING_PAYMENT", invoice_number: null, cancel_quote: null, can_reschedule: false, payable_until: new Date(Date.now() + 1500).toISOString() }) });
  render(<MyBookings />);
  expect(await screen.findByRole("button", { name: "Lanjutkan pembayaran Ruang Gema" })).toBeInTheDocument();
  expect(await screen.findByText("Waktu bayarnya sudah habis dan slotnya dilepas.", undefined, { timeout: 4000 })).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Lanjutkan pembayaran Ruang Gema" })).not.toBeInTheDocument();
});

test("aksi tambahan ada di balik Lainnya", async () => {
  serve({ "GET /bookings/me": list({}) });
  render(<MyBookings />);
  const more = await screen.findByRole("button", { name: "Aksi lain untuk Ruang Gema" });
  const menu = more.nextElementSibling!;
  expect(menu).toHaveClass("max-sm:hidden");
  expect(menu).not.toContainElement(screen.getByRole("button", { name: /QR/ }));
  for (const name of [/^Reschedule/, /Invoice/, /\.ics/, /^Batalkan/]) expect(menu).toContainElement(screen.getByRole("button", { name }));
  fireEvent.click(more);
  expect(more).toHaveAttribute("aria-expanded", "true");
  expect(menu).not.toHaveClass("max-sm:hidden");
  fireEvent.keyDown(document, { key: "Escape" });
  expect(more).toHaveAttribute("aria-expanded", "false");
});

test("kalender: link Google berisi jadwal, dan .ics terunduh", async () => {
  URL.createObjectURL = vi.fn(() => "blob:ics");
  const click = vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(() => undefined);
  serve({ "GET /bookings/me": list({}), "GET /bookings/b1/calendar.ics": () => new Response("BEGIN:VCALENDAR") });
  render(<MyBookings />);
  const link = new URL((await screen.findByRole("link", { name: "Tambah Ruang Gema ke Google Calendar" })).getAttribute("href")!);
  expect(link.origin).toBe("https://calendar.google.com");
  expect(Object.fromEntries(link.searchParams)).toMatchObject({ text: "Ruang Gema", dates: "20300107T020000Z/20300107T040000Z", location: "Jl. Uji 1, Jakarta", ctz: "Asia/Jakarta" });
  fireEvent.click(screen.getByRole("button", { name: /\.ics/ }));
  await waitFor(() => expect(click).toHaveBeenCalledOnce());
});

describe("reschedule", () => {
  test("lewat batas: tombolnya mati dan alasannya tertulis", async () => {
    serve({ "GET /bookings/me": list({ can_reschedule: false, reschedule_deadline_days: 2 }, { id: "b2", space_title: "Dipindah", reschedule_count: 1 }) });
    render(<MyBookings />);
    const button = await screen.findByRole("button", { name: "Reschedule Ruang Gema" });
    expect(button).toBeDisabled();
    expect(button).toHaveAccessibleDescription("Reschedule paling lambat 2 hari sebelum jadwal.");
    expect(screen.getByRole("button", { name: "Batalkan booking Ruang Gema" })).toBeEnabled();
    expect(screen.getByText("Jadwal diubah")).toBeInTheDocument();
  });

  test("memilih jadwal baru; slot yang keburu diambil memuat ulang pilihan jam", async () => {
    let taken = true;
    const sent = vi.fn();
    const mock = serve({
      "GET /bookings/me": list({}),
      "GET /spaces/s1/availability": () => ({ ...availability, slots: [{ start_time: "2030-01-08T02:00:00Z", end_time: "2030-01-08T04:00:00Z", available: true }] }),
      "POST /bookings/b1/reschedule": (init) => {
        sent(bodyOf(init));
        return taken ? fail(409, "SLOT_TAKEN") : null;
      },
    });
    render(<MyBookings />);
    fireEvent.click(await screen.findByRole("button", { name: "Reschedule Ruang Gema" }));
    const dialog = screen.getByRole("dialog");
    const date = within(dialog).getByLabelText("Tanggal");
    expect(date).toHaveAttribute("min", dateIn("Asia/Jakarta", 1));
    expect(within(dialog).getByRole("button", { name: "Pindahkan jadwal" })).toBeDisabled();
    fireEvent.change(date, { target: { value: "2030-01-08" } });
    await waitFor(() => expect(mock.mock.calls.at(-1)![0]).toContain("room_id=r1&date=2030-01-08&duration=2&except_booking=b1"));
    fireEvent.click(await within(dialog).findByRole("button", { name: "Mulai 09.00" }));
    fireEvent.click(within(dialog).getByRole("button", { name: "Pindahkan jadwal" }));
    expect(await within(dialog).findByRole("alert")).toHaveTextContent("Jam ini sudah dibooking orang lain");
    taken = false;
    fireEvent.click(await within(dialog).findByRole("button", { name: "Mulai 09.00" }));
    fireEvent.click(within(dialog).getByRole("button", { name: "Pindahkan jadwal" }));
    expect(await screen.findByText(/^Booking Ruang Gema dipindah ke Selasa, 8 Januari/)).toBeInTheDocument();
    expect(sent).toHaveBeenLastCalledWith({ start_time: "2030-01-08T02:00:00Z" });
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });
});

test("batal: rincian tampil dulu, dan hanya angka yang tampil yang disetujui", async () => {
  let quote = booking.cancel_quote!;
  const sent = vi.fn();
  serve({
    "GET /bookings/me": () => [{ ...booking, cancel_quote: quote }],
    "POST /bookings/b1/cancel": (init) => {
      sent(bodyOf(init));
      if (quote.is_late) return quote;
      quote = { ...quote, days_before: 2, is_late: true, cancel_penalty_amount: 175000, refund_amount: 213500 };
      return fail(409, "BOOKING_CHANGED");
    },
  });
  render(<MyBookings />);
  fireEvent.click(await screen.findByRole("button", { name: "Batalkan booking Ruang Gema" }));
  const dialog = screen.getByRole("dialog");
  const values = () => Array.from(dialog.querySelectorAll("dd"), (x) => x.textContent);
  expect(values()).toEqual(["Rp393.500", "Rp5.000", "Rp0", "Rp388.500"]);
  expect(dialog).toHaveTextContent("Kamu masih bisa batal tanpa denda.");
  expect(dialog).toHaveTextContent("Termasuk pajak Rp38.500");
  expect(dialog).not.toHaveTextContent("jadwal awal");
  expect(sent).not.toHaveBeenCalled();
  fireEvent.click(within(dialog).getByRole("button", { name: "Batalkan booking" }));
  // Hari berganti selama modal terbuka: dendanya baru, jadi harus disetujui lagi.
  expect(await within(dialog).findByRole("alert")).toHaveTextContent("Periksa lagi sebelum melanjutkan");
  await waitFor(() => expect(values()).toEqual(["Rp393.500", "Rp5.000", "Rp175.000", "Rp213.500"]));
  expect(dialog).toHaveTextContent("50% dari harga sewa, untuk pemilik space");
  fireEvent.click(within(dialog).getByRole("button", { name: "Batalkan booking" }));
  expect(await screen.findByText("Booking Ruang Gema dibatalkan. Rp213.500 masuk ke saldomu.")).toBeInTheDocument();
  expect(sent.mock.calls).toEqual([[{ refund_amount: 388500 }], [{ refund_amount: 213500 }]]);
});

test("sudah pernah dipindah: tidak bisa lagi, dan denda dijelaskan dari jadwal awal", async () => {
  serve({ "GET /bookings/me": list({ reschedule_count: 1, can_reschedule: false, original_start_at: "2029-12-20T02:00:00Z" }) });
  render(<MyBookings />);
  const button = await screen.findByRole("button", { name: "Reschedule Ruang Gema" });
  expect(button).toBeDisabled();
  expect(button).toHaveAccessibleDescription("Booking ini sudah pernah di-reschedule satu kali.");
  fireEvent.click(screen.getByRole("button", { name: "Batalkan booking Ruang Gema" }));
  expect(screen.getByRole("dialog")).toHaveTextContent(/Denda dihitung dari jadwal awal, Kamis, 20 Desember/);
});

test("kebijakan space terbaca sebelum booking, juga dalam bahasa Arab", () => {
  const { rerender } = render(<PolicyNote policy={space} />);
  expect(screen.getByRole("region", { name: "Kebijakan Reschedule & Pembatalan" })).toHaveTextContent("Batal tanpa denda paling lambat 3 hari sebelum jadwal. Setelah itu kena denda 50% dari harga sewa.");
  rerender(<PolicyNote policy={{ ...space, late_cancel_penalty_percent: 0 }} />);
  expect(screen.getByRole("region")).toHaveTextContent("Batal tanpa denda kapan saja sebelum mulai.");
  const arabic = renderPlain(inLocale("ar", <PolicyNote policy={{ ...space, cancel_free_days_before: 2 }} />));
  expect(arabic.container).toHaveTextContent("يومين");
});

test("owner: menyalin URL iCal, lalu menggantinya saat bocor", async () => {
  const writeText = vi.fn().mockResolvedValue(undefined);
  vi.stubGlobal("navigator", { ...window.navigator, clipboard: { writeText } });
  const sent = vi.fn();
  serve({ "POST /rooms/s1/calendar-token": (init) => (sent(bodyOf(init)), { token: bodyOf(init).rotate ? "baru" : "lama" }) });
  render(<CalendarSync room={space.rooms[0]} />);
  fireEvent.click(screen.getByRole("button", { name: "Copy iCal Sync URL Ruang Gema" }));
  const dialog = await screen.findByRole("dialog");
  await waitFor(() => expect(dialog).toHaveTextContent("URL sudah disalin."));
  expect(writeText).toHaveBeenLastCalledWith(expect.stringMatching(/^http.*\/api\/v1\/rooms\/s1\/calendar\.ics\?token=lama$/));
  writeText.mockRejectedValue(new Error("ditolak"));
  fireEvent.click(within(dialog).getByRole("button", { name: "Buat URL baru" }));
  await waitFor(() => expect(within(dialog).getByRole("textbox")).toHaveDisplayValue(/token=baru$/));
  expect(dialog).toHaveTextContent("URL lama tidak berlaku lagi. Browser menolak menyalin.");
  expect(sent.mock.calls).toEqual([[{ rotate: false }], [{ rotate: true }]]);
});

test("owner: booking yang batal dengan denda tidak muncul lagi di daftar booking", () => {
  const row: Transaction = { booking_id: "b1", space_title: "Aktif", customer_name: "Raka", start_time: booking.start_time, end_time: booking.end_time, duration_hours: 2, amount: 1, currency: "IDR", timezone: "Asia/Jakarta", payment_ref: null, cancel_penalty_amount: 0, payout_status: "HELD", cancellation_status: null };
  render(<BookingsTab transactions={[row, { ...row, booking_id: "b2", space_title: "Kena Denda", cancel_penalty_amount: 5, payout_status: "READY" }]} cancellations={[]} onChanged={async () => undefined} />);
  expect(screen.getByText(/Aktif/)).toBeInTheDocument();
  expect(screen.queryByText(/Kena Denda/)).not.toBeInTheDocument();
});

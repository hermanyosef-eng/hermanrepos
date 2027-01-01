import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import EventsPage from "@/app/(site)/events/page";
import EventPage from "@/app/(site)/events/[slug]/page";
import { EventManager } from "@/components/EventManager";
import { setSession } from "@/lib/api";
import { eventWhen, getEvent, getEvents, type LockinEvent } from "@/lib/events";
import { customer, render } from "./helpers";

const event: LockinEvent = {
  id: "e1", slug: "open-mic", title: "Open Mic", description: "Datang dan tampil.", start: "2027-01-09T19:00", end: "2027-01-09T21:00",
  timezone: "Asia/Jakarta", venue: "Lantai 2", space_name: "Kemang Hub", city: "Jakarta", youtube: "aqz-KE-bpKQ", space_slug: "kemang-creative-hub", pinned: true, image: "",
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

import { screen, within } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import EventsPage from "@/app/(site)/events/page";
import EventPage from "@/app/(site)/events/[slug]/page";
import { eventWhen, getEvent, getEvents, type LockinEvent } from "@/lib/events";
import { render } from "./helpers";

// lib/content membaca alamatnya saat dimuat, jadi harus diisi sebelum import.
vi.hoisted(() => {
  process.env.CMS_PROVIDER = "payload";
  process.env.PAYLOAD_INTERNAL_URL = "http://cms.test";
});

const event: LockinEvent = {
  slug: "open-mic", title: "Open Mic", excerpt: "Ringkas", html: "<p>Detail</p><script>alert(1)</script>", start: "2027-01-09T19:00", end: "2027-01-09T21:00",
  timezone: "Asia/Jakarta", venue: "Lantai 2", space_name: "Kemang Hub", city: "Jakarta", photos: ["http://cms.test/a.jpg"], youtube: "aqz-KE-bpKQ", space_slug: "kemang-creative-hub", link: "https://tiket.test/a", pinned: true, image: "",
};

const stub = (body: unknown, status = 200) => {
  const mock = vi.fn(async () => Response.json(body, { status }));
  vi.stubGlobal("fetch", mock);
  return mock;
};
const list = async (params: { page?: string; date?: string } = {}) => render(await EventsPage({ searchParams: Promise.resolve(params) }));

test("jadwal ditulis menurut jam acara, bukan zona server", () => {
  expect(eventWhen(event, "id")).toMatch(/9 Jan 2027.*19\.00.*21\.00 WIB$/);
  expect(eventWhen({ ...event, end: event.start, timezone: "Asia/Makassar" }, "id")).toMatch(/19\.00 WITA$/);
});

test("daftar event: endpoint cms, sematan, dan nomor halaman yang membawa tanggal", async () => {
  const mock = stub({ events: [event], total_pages: 3 });
  await list({ page: "2", date: "2027-01-09" });
  expect(mock).toHaveBeenCalledWith("http://cms.test/api/public/events?page=2&date=2027-01-09", expect.anything());
  expect(screen.getByRole("link", { name: /Open Mic/ })).toHaveAttribute("href", "/events/open-mic");
  expect(screen.getByText("Disematkan")).toBeInTheDocument();
  const nav = screen.getByRole("navigation", { name: "Halaman" });
  expect(within(nav).getByRole("link", { name: "2" })).toHaveAttribute("aria-current", "page");
  expect(within(nav).getByRole("link", { name: "1" })).toHaveAttribute("href", "/events?date=2027-01-09");
  expect(within(nav).getByRole("link", { name: "3" })).toHaveAttribute("href", "/events?date=2027-01-09&page=3");
});

test("tanggal yang bukan tanggal diabaikan, dan Payload mati berbeda dari tidak ada event", async () => {
  const mock = stub({ events: [], total_pages: 0 });
  await list({ date: "besok", page: "-4" });
  expect(mock).toHaveBeenCalledWith("http://cms.test/api/public/events?page=1", expect.anything());
  expect(screen.getByRole("status")).toHaveTextContent("Belum ada event.");
  document.body.innerHTML = "";
  vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("fetch failed")));
  await list();
  expect(screen.getByRole("status")).toHaveTextContent("Event belum bisa dimuat");
});

test("detail: isi disaring, tombol ke space dan link pendaftaran", async () => {
  stub(event);
  expect((await getEvent("open-mic"))?.html).toBe("<p>Detail</p>");
  render(await EventPage({ params: Promise.resolve({ slug: "open-mic" }) }));
  expect(screen.getByRole("link", { name: "Lihat space" })).toHaveAttribute("href", "/spaces/kemang-creative-hub");
  expect(screen.getByRole("link", { name: "Daftar atau beli tiket" })).toHaveAttribute("rel", "noopener noreferrer");
  expect(document.querySelector("script")).toBeNull();
  expect(screen.getByText("Kemang Hub, Jakarta")).toBeInTheDocument();
  expect(screen.getByTitle("Open Mic")).toHaveAttribute("src", "https://www.youtube-nocookie.com/embed/aqz-KE-bpKQ");
});

test("event yang sudah lewat tidak ditemukan; tanpa service cms daftar dianggap tidak bisa dimuat", async () => {
  stub({ code: "not_found" }, 404);
  await expect(getEvent("lama")).resolves.toBeUndefined();
  await expect(getEvents()).resolves.toBeNull();
});

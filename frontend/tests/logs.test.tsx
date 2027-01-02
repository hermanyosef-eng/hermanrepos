import { act, fireEvent, render as renderPlain, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { SystemLogs, type LogEntry } from "@/app/admin/logs/SystemLogs";
import { setSession } from "@/lib/api";
import { customer, inLocale, MESSAGES, render, stubApi } from "./helpers";

const LOGS: LogEntry[] = [
  { time: "2026-12-27T03:04:05.123Z", level: "ERROR", msg: "panic", service: "booking-service", request_id: "REQ77", method: "POST", path: "/api/v1/bookings", status: 500, latency_ms: 12, ip: "203.0.113.9", error: "panic: indeks", stack: "goroutine 1 [running]" },
  { time: "2026-12-27T03:04:04Z", level: "WARN", msg: "consumer RabbitMQ terputus", service: "auth-service" },
];

beforeEach(() => {
  vi.stubGlobal("ResizeObserver", class { observe() {} disconnect() {} });
  setSession({ ...customer, user: { ...customer.user, role: "superadmin" } });
});
afterEach(() => vi.useRealTimers());

const urls = (mock: ReturnType<typeof stubApi>) => mock.mock.calls.map(([url]) => new URL(url).searchParams.toString());

test("menampilkan log, detail, dan stack trace tanpa tombol yang mengubah log", async () => {
  const fetchMock = stubApi({ "GET /admin/logs": LOGS });
  render(<SystemLogs />);
  expect(screen.getByText("Log sistem bersifat read-only dan tidak dapat dihapus dari halaman ini.")).toBeInTheDocument();

  const [panic, warn] = await screen.findAllByRole("listitem");
  expect(panic).toHaveTextContent("POST /api/v1/bookings 500");
  expect(within(panic).getByText("ERROR")).toHaveClass("badge-danger");
  expect(within(warn).getByText("WARN")).toHaveClass("badge-warning");
  expect(within(panic).getByText("booking-service")).toHaveClass("badge-shape", "bg-fuchsia-500/15");
  expect(within(warn).getByText("auth-service")).toHaveClass("bg-violet-500/15");
  expect(warn).toHaveTextContent("consumer RabbitMQ terputus");

  expect(screen.queryByText("goroutine 1 [running]")).not.toBeInTheDocument();
  fireEvent.click(within(panic).getByRole("button", { expanded: false }));
  expect(within(panic).getByText("goroutine 1 [running]").tagName).toBe("PRE");
  expect(within(panic).getByText(/"request_id": "REQ77"/)).toHaveAttribute("dir", "ltr");

  expect(screen.queryByRole("button", { name: /hapus|bersihkan|edit/i })).not.toBeInTheDocument();
  expect(fetchMock.mock.calls.every(([, init]) => (init?.method ?? "GET") === "GET")).toBe(true);
});

test("level, pencarian, dan tanggal dikirim sebagai filter", async () => {
  const fetchMock = stubApi({ "GET /admin/logs": [] });
  render(<SystemLogs />);
  expect(await screen.findByText("Tidak ada log yang cocok.")).toBeInTheDocument();
  expect(urls(fetchMock)).toEqual(["service=all&level=ERROR"]);

  fireEvent.click(within(screen.getByRole("group", { name: "Level" })).getByRole("button", { name: "Semua" }));
  const services = within(screen.getByRole("group", { name: "Service" }));
  expect(services.getAllByRole("button").map((b) => b.textContent)).toEqual(["Semua", "api-gateway", "auth-service", "space-service", "booking-service", "inbox-service"]);
  fireEvent.click(services.getByRole("button", { name: "booking-service" }));
  fireEvent.change(screen.getByLabelText("Tanggal"), { target: { value: "2026-12-27" } });
  fireEvent.change(screen.getByRole("searchbox", { name: "Cari log" }), { target: { value: "REQ77" } });
  await waitFor(() => expect(urls(fetchMock).at(-1)).toBe("service=booking-service&level=ALL&q=REQ77&date=2026-12-27"));

  const before = fetchMock.mock.calls.length;
  fireEvent.click(screen.getByRole("button", { name: "Refresh" }));
  await waitFor(() => expect(fetchMock.mock.calls.length).toBe(before + 1));
});

test("refresh otomatis setiap 15 detik hanya saat dinyalakan", async () => {
  vi.useFakeTimers();
  const fetchMock = stubApi({ "GET /admin/logs": LOGS });
  render(<SystemLogs />);
  await act(() => vi.advanceTimersByTimeAsync(31_000));
  expect(fetchMock).toHaveBeenCalledTimes(1);
  fireEvent.click(screen.getByRole("switch", { name: "Refresh otomatis setiap 15 detik" }));
  await act(() => vi.advanceTimersByTimeAsync(30_000));
  expect(fetchMock).toHaveBeenCalledTimes(3);
});

test("tampil dalam bahasa Arab", async () => {
  stubApi({ "GET /admin/logs": LOGS });
  renderPlain(inLocale("ar", <SystemLogs />));
  expect(screen.getByText(MESSAGES.ar.logs.readOnly)).toBeInTheDocument();
  expect(await screen.findByText("POST /api/v1/bookings 500")).toHaveAttribute("dir", "ltr");
});

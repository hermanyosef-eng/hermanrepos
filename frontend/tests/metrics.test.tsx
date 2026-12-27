import { act, fireEvent, render as renderPlain, screen, within } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { SystemMetrics } from "@/app/admin/metrics/SystemMetrics";
import type { EndpointStats, Metrics, MetricsPoint } from "@/app/admin/metrics/types";
import { setSession } from "@/lib/api";
import { customer, inLocale, MESSAGES, render, stubApi } from "./helpers";

// Gambarnya diperiksa di browser; di sini angka di tabelnya.
vi.mock("@/components/charts/plots", () => ({ default: () => null }));

const endpoint = (path: string, change: Partial<EndpointStats> = {}): EndpointStats => ({ method: "GET", path, hits: 40, client_errors: 0, server_errors: 0, avg_ms: 12.5, p95_ms: 30, ...change });
const point = (at: string, change: Partial<MetricsPoint> = {}): MetricsPoint => ({ at, rps: 2, rps_4xx: 0.5, rps_5xx: 0, avg_ms: 12, p95_ms: 48, heap_mb: 21.5, goroutines: 90, ...change });
const runtime = { uptime_seconds: 97_200, goroutines: 90, heap_alloc_mb: 21.5, sys_mb: 60, gc_count: 14 };
const db = { status: "OK", ping_ms: 1.5, open: 4, in_use: 1, idle: 3, max: 10 } as const;
const DATA: Metrics = {
  generated_at: "2026-12-27T03:04:05Z", uptime_seconds: 97_200, window_seconds: 300,
  http_summary: { total_requests: 900, status_2xx: 880, status_3xx: 0, status_4xx: 15, status_5xx: 5, rps: 2.4, error_rate_percent: 1.25, client_error_rate_percent: 3, avg_ms: 12.4, p95_ms: 48, p99_ms: 110 },
  runtime, db_health: db,
  services: [{ name: "api-gateway", status: "OK", runtime, db: null }, { name: "auth-service", status: "OK", runtime, db: { ...db, status: "DOWN" } }, { name: "space-service", status: "DOWN", runtime: null, db: { ...db, status: "UNKNOWN" } }],
  top_endpoints: [endpoint("/api/v1/spaces"), endpoint("*", { method: "*" })],
  slowest_endpoints: [endpoint("/api/v1/bookings/:id/receipt", { p95_ms: 900 })],
  failing_endpoints: [],
  timeseries: [point("2026-12-27T03:03:45Z", { avg_ms: null, p95_ms: null, rps: 0, rps_4xx: 0 }), point("2026-12-27T03:04:00Z")],
};

beforeEach(() => {
  vi.stubGlobal("ResizeObserver", class { observe() {} disconnect() {} });
  setSession({ ...customer, user: { ...customer.user, role: "superadmin" } });
});
afterEach(() => vi.useRealTimers());

const region = (name: string) => within(screen.getAllByRole("region", { name })[0]);

test("KPI, grafik, endpoint, dan kondisi service", async () => {
  stubApi({ "GET /admin/metrics": DATA });
  render(<SystemMetrics />);
  expect(await screen.findAllByText("1 hari 3 jam")).toHaveLength(3);
  expect(screen.getByText("Database: OK, ping 1,5 ms")).toBeInTheDocument();
  expect(screen.getByText("2,4")).toBeInTheDocument();
  expect(screen.getByText("1,25% error server (5xx), 3% ditolak (4xx)")).toHaveClass("text-rose-700");
  expect(screen.getByText("Rata-rata 12,4 ms, P99 110 ms")).toBeInTheDocument();

  const latency = region("Latency jawaban").getAllByRole("row", { hidden: true });
  expect(latency[1]).toHaveTextContent("––"); // tanpa request bukan 0 ms
  expect(latency[2]).toHaveTextContent("48 ms12 ms");

  const services = region("Service");
  expect(services.getByText("Database: Mati")).toHaveClass("badge-danger");
  expect(services.getByText("Mati")).toHaveClass("badge-danger");
  expect(services.getAllByText("1 dipakai, 3 idle, maks 10")).toHaveLength(1);

  const endpoints = region("Endpoint teratas");
  expect(endpoints.getByText("/api/v1/spaces")).toHaveAttribute("dir", "ltr");
  expect(endpoints.getByText("Endpoint lainnya")).toBeInTheDocument();
  fireEvent.click(endpoints.getByRole("button", { name: "Paling lambat" }));
  expect(endpoints.getByText("900 ms")).toBeInTheDocument();
  fireEvent.click(endpoints.getByRole("button", { name: "Paling banyak error" }));
  expect(endpoints.getByText("Belum ada request yang gagal.")).toBeInTheDocument();
});

test("refresh otomatis setiap 10 detik, bisa dijeda, dan bisa dipanggil langsung", async () => {
  vi.useFakeTimers();
  const fetchMock = stubApi({ "GET /admin/metrics": DATA });
  render(<SystemMetrics />);
  await act(() => vi.advanceTimersByTimeAsync(20_500));
  expect(fetchMock).toHaveBeenCalledTimes(3);
  fireEvent.click(screen.getByRole("button", { name: "Jeda refresh otomatis" }));
  await act(() => vi.advanceTimersByTimeAsync(30_000));
  expect(fetchMock).toHaveBeenCalledTimes(3);
  fireEvent.click(screen.getByRole("button", { name: "Refresh sekarang" }));
  await act(() => vi.advanceTimersByTimeAsync(0));
  expect(fetchMock).toHaveBeenCalledTimes(4);
  expect(screen.getByRole("button", { name: "Lanjutkan refresh otomatis" })).toBeInTheDocument();
});

test("tampil dalam bahasa Arab, dan sebelum ada titik grafik", async () => {
  stubApi({ "GET /admin/metrics": { ...DATA, timeseries: [] } });
  renderPlain(inLocale("ar", <SystemMetrics />));
  expect(await screen.findByText(MESSAGES.ar.metrics.window)).toBeInTheDocument();
  expect(screen.getAllByText(MESSAGES.ar.metrics.noSamples)).toHaveLength(4);
});

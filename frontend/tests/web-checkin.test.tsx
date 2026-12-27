import { act, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { beforeEach, describe, expect, test, vi } from "vitest";
import SelfCheckinPage from "@/app/(site)/checkin/[code]/page";
import { SelfCheckin } from "@/app/(site)/checkin/[code]/SelfCheckin";
import { CheckinSettings } from "@/app/owner/spaces/[id]/checkin/CheckinSettings";
import SpaceCheckinPage from "@/app/owner/spaces/[id]/checkin/page";
import { wrapText } from "@/app/owner/spaces/[id]/checkin/poster";
import { StaffPortal } from "@/app/staff/checkin/[code]/StaffPortal";
import { withEnglish } from "@/i18n/fallback";
import { getSession, setSession } from "@/lib/api";
import type { CheckinSettings as Settings, CheckinTicket, SelfCheckin as Info, StaffBooking, StaffDay } from "@/lib/types";
import { customer, jwt, MESSAGES, render, stubApi } from "./helpers";

const cookie = vi.hoisted(() => ({ token: undefined as string | undefined }));
vi.mock("next/headers", () => ({ cookies: async () => ({ get: () => (cookie.token ? { value: cookie.token } : undefined) }) }));

const CODE = "a1b2c3d4e5f6";
const ticket: CheckinTicket = {
  booking_id: "b1", invoice_number: "INV-1", space_title: "Studio B", start_time: "2030-01-07T02:00:00Z", end_time: "2030-01-07T04:00:00Z",
  duration_hours: 2, timezone: "Asia/Jakarta", status: "CONFIRMED", checked_in_at: null,
};
const info: Info = { space_title: "Ruang Gema", timezone: "Asia/Jakarta", booking: ticket, next_start_time: null, opens_at: null };

/** Menjawab setiap request dengan status dan isi yang ditentukan test. */
function answer(handler: (key: string, init?: RequestInit) => { status?: number; code?: string; details?: string[]; data?: unknown }) {
  const calls = vi.fn(async (input: string, init?: RequestInit) => {
    const { status = 200, code, details, data = null } = handler(`${init?.method ?? "GET"} ${new URL(input).pathname.replace("/api/v1", "")}`, init);
    return Response.json({ success: !code, message: "", data, error: code ? { code, details } : null }, { status });
  });
  vi.stubGlobal("fetch", calls);
  return calls;
}

beforeEach(() => {
  sessionStorage.clear();
  cookie.token = undefined;
});

describe("check-in customer lewat QR di lokasi", () => {
  test("tanpa login diarahkan ke login lalu kembali ke halaman ini", async () => {
    await expect(SelfCheckinPage({ params: Promise.resolve({ code: CODE }) })).rejects.toThrow(`/auth?next=${encodeURIComponent(`/checkin/${CODE}`)}`);
  });

  test("konfirmasi mencatat kedatangan", async () => {
    stubApi({ [`GET /checkin/${CODE}`]: info, [`POST /checkin/${CODE}`]: { ...ticket, status: "CHECKED_IN", checked_in_at: "2030-01-07T01:50:00Z", already_checked_in: false } });
    render(<SelfCheckin code={CODE} />);
    expect(await screen.findByRole("heading", { name: "Selamat datang di Ruang Gema" })).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Konfirmasi Check-in Sekarang" }));
    expect(await screen.findByRole("heading", { name: "Kamu sudah check-in di Ruang Gema" })).toBeInTheDocument();
    expect(screen.getByText(/08\.50 WIB/)).toBeInTheDocument();
    expect(screen.queryByRole("button")).not.toBeInTheDocument();
  });

  test("belum waktunya: menunjukkan kapan check-in dibuka, tanpa tombol", async () => {
    stubApi({ [`GET /checkin/${CODE}`]: { ...info, booking: null, next_start_time: "2030-01-07T02:00:00Z", opens_at: "2030-01-07T01:00:00Z" } });
    render(<SelfCheckin code={CODE} />);
    expect(await screen.findByRole("heading", { name: /Belum ada booking/ })).toBeInTheDocument();
    expect(screen.getByText(/09\.00 WIB/)).toBeInTheDocument();
    expect(screen.getByText(/08\.00 WIB/)).toBeInTheDocument();
    expect(screen.queryByRole("button")).not.toBeInTheDocument();
  });

  test("tanpa booking sama sekali, dan QR yang tidak dikenal", async () => {
    stubApi({ [`GET /checkin/${CODE}`]: { ...info, booking: null } });
    const { unmount } = render(<SelfCheckin code={CODE} />);
    expect(await screen.findByText(/akun yang dipakai saat booking/)).toBeInTheDocument();
    unmount();
    answer(() => ({ status: 404, code: "CHECKIN_CODE_UNKNOWN" }));
    render(<SelfCheckin code="salah" />);
    expect(await screen.findByRole("alert")).toHaveTextContent("Scan ulang QR di lokasi");
  });
});

describe("portal staf", () => {
  const row: StaffBooking = {
    id: "b1", booking_code: "INV-1", room_name: "Studio B", customer_display_name: "Sari R.", start_at: "2030-01-07T02:00:00Z", end_at: "2030-01-07T04:00:00Z",
    status: "CONFIRMED", checked_in_at: null,
  };
  const day: StaffDay = { space_title: "Ruang Gema", timezone: "Asia/Jakarta", bookings: [row, { ...row, id: "b2", customer_display_name: "", status: "COMPLETED" }] };
  const session = { token: "token-staf", expires_at: new Date(Date.now() + 3600_000).toISOString() };
  const base = `/staff/checkin/${CODE}`;
  const enterPin = async (pin: string) => {
    fireEvent.change(await screen.findByLabelText("PIN 6 digit"), { target: { value: pin } });
    fireEvent.click(screen.getByRole("button", { name: "Buka Daftar Booking" }));
  };

  test("PIN salah ditolak, dan kolomnya hanya menerima 6 angka", async () => {
    answer(() => ({ status: 401, code: "STAFF_PIN_WRONG" }));
    render(<StaffPortal code={CODE} />);
    const input = await screen.findByLabelText("PIN 6 digit");
    fireEvent.change(input, { target: { value: "12a34" } });
    expect(input).toHaveValue("1234");
    expect(screen.getByRole("button", { name: "Buka Daftar Booking" })).toBeDisabled();
    await enterPin("0000019");
    expect(await screen.findByRole("alert")).toHaveTextContent("PIN salah");
    expect(input).toHaveValue("");
    expect(sessionStorage).toHaveLength(0);
  });

  test("daftar hari ini lalu check-in dengan token staf", async () => {
    const calls = answer((key) => {
      if (key === `POST ${base}/verify`) return { data: session };
      if (key === `GET ${base}/bookings`) return { data: day };
      if (key === `POST ${base}/bookings/b1`) return { data: { ...row, status: "CHECKED_IN", checked_in_at: "2030-01-07T01:55:00Z" } };
      throw new Error(key);
    });
    render(<StaffPortal code={CODE} />);
    await enterPin("482913");
    expect(await screen.findByRole("heading", { name: "Ruang Gema" })).toBeInTheDocument();
    expect(screen.getByText("2 booking hari ini")).toBeInTheDocument();
    expect(screen.getAllByText("09.00 – 11.00")).toHaveLength(2);
    const buttons = screen.getAllByRole("button", { name: /^Check-in / });
    expect(buttons).toHaveLength(1); // yang sudah selesai tidak punya tombol
    fireEvent.click(buttons[0]!);
    const card = screen.getByRole("heading", { name: "Sari R." }).closest("li")!;
    expect(await within(card).findByText("Tiba 08.55")).toBeInTheDocument();
    for (const [url, init] of calls.mock.calls.slice(1)) {
      expect(new Headers(init?.headers).get("Authorization"), url).toBe("Bearer token-staf");
    }
  });

  test("PIN diganti: sesi staf berakhir, login akun di browser yang sama tetap", async () => {
    setSession(customer);
    sessionStorage.setItem(`lockinspace.staff.${CODE}`, JSON.stringify(session));
    answer(() => ({ status: 401, code: "STAFF_SESSION" }));
    render(<StaffPortal code={CODE} />);
    expect(await screen.findByRole("alert")).toHaveTextContent("Sesi staf sudah berakhir");
    expect(screen.getByLabelText("PIN 6 digit")).toBeInTheDocument();
    expect(sessionStorage).toHaveLength(0);
    expect(getSession()).not.toBeNull();
  });

  test("sesi yang sudah lewat 8 jam tidak dipakai", async () => {
    sessionStorage.setItem(`lockinspace.staff.${CODE}`, JSON.stringify({ ...session, expires_at: "2020-01-01T00:00:00Z" }));
    const calls = answer(() => ({}));
    render(<StaffPortal code={CODE} />);
    expect(await screen.findByLabelText("PIN 6 digit")).toBeInTheDocument();
    expect(calls).not.toHaveBeenCalled();
  });
});

describe("pengaturan check-in owner", () => {
  const settings: Settings = {
    space_title: "Ruang Gema", checkin_code: CODE, staff_pin_set: false, staff_pin_updated_at: null,
    customer_url: `https://app.test/checkin/${CODE}`, staff_url: `https://app.test/staff/checkin/${CODE}`,
  };
  beforeEach(() => act(() => setSession({ ...customer, user: { ...customer.user, role: "spaceowner", is_spaceowner: true } })));

  test("halamannya hanya untuk space owner", async () => {
    cookie.token = jwt({ role: "customer" });
    vi.stubEnv("AUTH_SERVICE_URL", "http://auth.test");
    vi.stubGlobal("fetch", vi.fn(async () => new Response(null, { status: 204 })));
    await expect(SpaceCheckinPage({ params: Promise.resolve({ id: "s1" }) })).rejects.toThrow("FORBIDDEN");
  });

  test("menampilkan QR, kedua link, lalu membuat, mengganti, dan mematikan PIN", async () => {
    let current = settings;
    const sent: unknown[] = [];
    answer((key, init) => {
      if (key === "POST /owner/spaces/s1/staff-pin") {
        const body = JSON.parse(String(init?.body)) as { pin?: string; disable?: boolean };
        sent.push(body);
        current = { ...settings, staff_pin_set: !body.disable, staff_pin_updated_at: body.disable ? null : "2026-12-27T03:00:00Z" };
      }
      return { data: current };
    });
    render(<CheckinSettings id="s1" />);
    expect(await screen.findByLabelText("Link check-in customer")).toHaveValue(settings.customer_url);
    expect(screen.getByLabelText("Link portal staf")).toHaveValue(settings.staff_url);
    expect(screen.getByRole("img", { name: "QR check-in untuk Ruang Gema" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Cetak Poster" })).toBeEnabled();
    expect(screen.getByRole("button", { name: "Download Poster" })).toBeEnabled();
    expect(screen.queryByRole("button", { name: "Nonaktifkan portal" })).not.toBeInTheDocument();

    fireEvent.change(screen.getByLabelText("PIN 6 digit"), { target: { value: "482913" } });
    fireEvent.click(screen.getByRole("button", { name: "Simpan PIN" }));
    fireEvent.change(await screen.findByLabelText("PIN baru"), { target: { value: "730164" } });
    fireEvent.click(screen.getByRole("button", { name: "Reset PIN" }));
    await waitFor(() => expect(screen.getByLabelText("PIN baru")).toHaveValue(""));
    fireEvent.click(screen.getByRole("button", { name: "Nonaktifkan portal" }));
    expect(await screen.findByText("Nonaktif")).toBeInTheDocument();
    expect(sent).toEqual([{ pin: "482913" }, { pin: "730164" }, { disable: true }]);
  });

  test("PIN yang mudah ditebak dijelaskan alasannya", async () => {
    answer((key) => (key.startsWith("POST") ? { status: 422, code: "VALIDATION", details: ["PIN ini mudah ditebak. Jangan pakai angka yang sama semua atau berurutan"] } : { data: settings }));
    render(<CheckinSettings id="s1" />);
    fireEvent.change(await screen.findByLabelText("PIN 6 digit"), { target: { value: "123456" } });
    fireEvent.click(screen.getByRole("button", { name: "Simpan PIN" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("mudah ditebak");
  });
});

test("nama space yang panjang dipecah per kata di poster", () => {
  expect(wrapText("Ruang Gema  Studio Musik", (l) => l.length <= 11)).toEqual(["Ruang Gema", "Studio", "Musik"]);
});

test("teks yang belum diterjemahkan memakai bahasa Inggris", () => {
  expect(withEnglish({ a: "A", b: { c: "C", d: "D" } }, { a: "X", b: { d: "Y" } })).toEqual({ a: "X", b: { c: "C", d: "Y" } });
  expect(MESSAGES.fr.webCheckin.confirm).toBe(MESSAGES.en.webCheckin.confirm);
  expect(MESSAGES.fr.common.signIn).not.toBe(MESSAGES.en.common.signIn);
});

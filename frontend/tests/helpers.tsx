import { render as renderPlain, type RenderOptions } from "@testing-library/react";
import { NextIntlClientProvider } from "next-intl";
import type { ReactElement } from "react";
import { vi } from "vitest";
import { RegionConfigProvider } from "@/components/RegionConfig";
import type { AppLocale } from "@/i18n/config";
import { withEnglish } from "@/i18n/fallback";
import type { RegionConfig } from "@/lib/region-config";
import ar from "../messages/ar.json";
import de from "../messages/de.json";
import en from "../messages/en.json";
import fr from "../messages/fr.json";
import id from "../messages/id.json";
import ja from "../messages/ja.json";
import zh from "../messages/zh.json";
import ms from "../messages/ms.json";
import zhTW from "../messages/zh-TW.json";
import regionAU from "./fixtures/region-AU.json";
import regionGlobal from "./fixtures/region-global.json";
import regionJP from "./fixtures/region-JP.json";
import type { Availability, MyBooking, Price, Session, Space } from "@/lib/types";

/** Router palsu yang dipakai semua komponen di test. */
export const router = { push: vi.fn(), replace: vi.fn(), refresh: vi.fn() };

/** Seperti di i18n/request.ts: teks yang belum diterjemahkan memakai bahasa Inggris. */
export const MESSAGES: Record<AppLocale, typeof en> = {
  en,
  id,
  ms: withEnglish(en, ms),
  "zh-TW": withEnglish(en, zhTW),
  ja: withEnglish(en, ja),
  zh: withEnglish(en, zh),
  fr: withEnglish(en, fr),
  de: withEnglish(en, de),
  ar: withEnglish(en, ar),
};

/** Isi GET /config/public, ditulis dan dijaga tetap sama oleh TestConfigPublic di auth-service. */
export const REGIONS = { AU: regionAU, JP: regionJP, global: regionGlobal } as Record<"AU" | "JP" | "global", RegionConfig>;

/** Tanpa region, ketiga negara aktif, jadi test bisa memakai akun dari negara mana pun. */
export const inLocale = (locale: AppLocale, ui: ReactElement, region: RegionConfig = REGIONS.global) => (
  <NextIntlClientProvider locale={locale} messages={MESSAGES[locale]} timeZone="Asia/Jakarta">
    <RegionConfigProvider config={region}>{ui}</RegionConfigProvider>
  </NextIntlClientProvider>
);

/** render dengan teks bahasa Indonesia. */
export function render(ui: ReactElement, options?: RenderOptions) {
  const result = renderPlain(inLocale("id", ui), options);
  return { ...result, rerender: (next: ReactElement) => result.rerender(inLocale("id", next)) };
}

/** Menjawab request API dari tabel "METHOD /path". Request yang tidak terdaftar membuat test gagal. */
export function stubApi(routes: Record<string, unknown>) {
  const fetchMock = vi.fn(async (input: string, init?: RequestInit) => {
    const url = new URL(input);
    const key = `${init?.method ?? "GET"} ${url.pathname.replace("/api/v1", "")}`;
    if (!(key in routes)) throw new Error(`Request tidak terduga: ${key}`);
    return Response.json({ success: true, message: "OK", data: routes[key], error: null });
  });
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

/** Jawaban POST /bookings/calculate: 2 jam Rp175.000 tanpa voucher. */
export const price: Price = {
  subtotal_amount: 350000,
  discount_amount: 0,
  admin_fee_amount: 5000,
  tax_rate: 11,
  tax_amount: 38500,
  total_paid_amount: 393500,
  voucher_code: null,
};

export const customer: Session = {
  expires_in: 3600,
  user: { id: "u1", full_name: "Raka", username: null, email: "raka@test.local", role: "customer", is_verified: true, is_spaceowner: false, display_name: null, owner_display_name: null, avatar_url: null, created_at: "2026-01-01T00:00:00Z" },
} as Session;

export const space: Space = {
  id: "s1",
  provider_id: "o1",
  category_id: "k1",
  category_name: "Studio Musik",
  category_slug: "music-studio",
  title: "Ruang Gema",
  slug: "ruang-gema",
  description: "Studio latihan band.",
  area_sqm: 30,
  max_capacity: 8,
  price_per_hour: 175000,
  currency: "IDR",
  min_duration_hours: 1,
  buffer_minutes: 0,
  duration_step_hours: 1,
  reschedule_deadline_days: 1,
  cancel_free_days_before: 3,
  late_cancel_penalty_percent: 50,
  location_city: "Jakarta",
  address: "Jl. Uji 1",
  country: "ID",
  province_state: "",
  regency_district: "",
  subdistrict: "",
  postal_code: "",
  po_box: "",
  rooms: [
    {
      id: "s1", space_id: "s1", name: "Ruang Gema", category: "music-studio", category_name: "Studio Musik", category_icon: "music", description: "", area_sqm: 30, capacity: 8,
      price_per_hour: 175000, min_duration_hours: 1, duration_step_hours: 1, buffer_minutes: 0, is_active: true,
    },
  ],
  host_display_name: "",
  contact_phone: "",
  avg_rating: 0,
  review_count: 0,
  is_active: true,
  approved_at: "2026-01-02T00:00:00Z",
  is_paused: false,
  is_available: true,
  media: [],
  timezone: "Asia/Jakarta",
  operating_hours: [{ day_of_week: 1, open_time: "09:00", close_time: "12:00" }],
  latitude: -6.2615,
  longitude: 106.8106,
  google_maps_url: "",
};

/** Booking lunas 2 jam yang masih jauh: bebas denda dan bisa dipindah. */
export const booking: MyBooking = {
  id: "b1",
  space_id: "s1",
  room_id: "r1",
  space_title: "Ruang Gema",
  space_slug: "ruang-gema",
  space_address: "Jl. Uji 1, Jakarta",
  space_available: true,
  space_serving: true,
  host_contact: null,
  start_time: "2030-01-07T02:00:00Z",
  end_time: "2030-01-07T04:00:00Z",
  duration_hours: 2,
  total_price: 393500,
  currency: "IDR",
  timezone: "Asia/Jakarta",
  invoice_number: "INV-ID-202612-0001",
  status: "CONFIRMED",
  checked_in_at: null,
  payable_until: null,
  admin_fee_amount: 5000,
  can_review: false,
  cancellation: null,
  reschedule_deadline_days: 1,
  cancel_free_days_before: 3,
  late_cancel_penalty_percent: 50,
  can_reschedule: true,
  cancel_quote: { days_before: 10, is_late: false, cancel_penalty_amount: 0, refund_amount: 388500, admin_fee_amount: 5000, tax_amount: 38500 },
  original_start_at: "2030-01-07T02:00:00Z",
  reschedule_count: 0,
  cancel_penalty_amount: 0,
  refund_amount: 0,
};

// 02.00 UTC adalah 09.00 WIB.
export const availability: Availability = {
  date: "2030-01-07",
  timezone: "Asia/Jakarta",
  is_closed: false,
  open_time: "09:00",
  close_time: "12:00",
  duration_hours: 1,
  total_price: 175000,
  currency: "IDR",
  slots: [
    { start_time: "2030-01-07T02:00:00Z", end_time: "2030-01-07T03:00:00Z", available: true },
    { start_time: "2030-01-07T03:00:00Z", end_time: "2030-01-07T04:00:00Z", available: false, reason: "BOOKED" },
    { start_time: "2030-01-07T04:00:00Z", end_time: "2030-01-07T05:00:00Z", available: false, reason: "PAST" },
  ],
};

/** XMLHttpRequest palsu. Test menentukan sendiri progress dan jawabannya. */
export class FakeXHR {
  static sent: FakeXHR[] = [];
  upload: { onprogress?: (e: Partial<ProgressEvent>) => void; onload?: () => void } = {};
  onload?: () => void;
  onerror?: () => void;
  onabort?: () => void;
  status = 0;
  responseText = "";
  url = "";
  withCredentials = false;
  headers: Record<string, string> = {};
  open(_method: string, url: string) {
    this.url = url;
  }
  setRequestHeader(key: string, value: string) {
    this.headers[key] = value;
  }
  send() {
    FakeXHR.sent.push(this);
  }
  abort() {
    this.onabort?.();
  }
  progress(loaded: number, total: number) {
    this.upload.onprogress?.({ lengthComputable: true, loaded, total });
  }
  reply(status: number, data: unknown, code?: string) {
    this.upload.onload?.();
    this.status = status;
    this.responseText = JSON.stringify({ success: !code, message: "", data, error: code ? { code } : null });
    this.onload?.();
  }
}

export function stubXHR() {
  FakeXHR.sent = [];
  vi.stubGlobal("XMLHttpRequest", FakeXHR);
  return FakeXHR.sent;
}

/** JWT tanpa tanda tangan yang sah; cukup untuk kode yang hanya membaca isinya. */
export const jwt = (claims: object) => `h.${btoa(JSON.stringify(claims)).replace(/=+$/, "").replace(/\+/g, "-").replace(/\//g, "_")}.s`;

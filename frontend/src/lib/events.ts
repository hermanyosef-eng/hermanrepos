import { ApiError } from "./api";
import { zoneLabel } from "./hours";
import type { Currency } from "./money";
import type { EventSession, TicketType } from "./types";
import { visitorApi } from "./visitor";

// Khusus server. Event disimpan di booking-service: dibuat space owner (disetujui admin) atau admin.

export interface LockinEvent {
  community_id?: string;
  id: string;
  slug: string;
  title: string;
  description: string;
  city: string;
  venue: string;
  latitude?: number | null;
  longitude?: number | null;
  space_name: string;
  space_slug: string;
  /** Jam setempat acara, "2027-01-10T19:00". */
  start: string;
  end: string;
  timezone: string;
  youtube: string;
  image: string;
  pinned: boolean;
  currency: Currency;
  sales_start: string;
  sales_end: string;
  tickets: TicketType[];
  sessions?: EventSession[];
}

export interface EventList {
  events: LockinEvent[];
  total_pages: number;
}

/** null berarti daftar tidak bisa dibaca, berbeda dari daftar yang memang kosong. */
export async function getEvents({ page = 1, date = "", perPage }: { page?: number; date?: string; perPage?: number } = {}): Promise<EventList | null> {
  const query = new URLSearchParams({ page: String(page) });
  if (date) query.set("date", date);
  if (perPage) query.set("per_page", String(perPage));
  return visitorApi<EventList>(`/events?${query}`).catch(() => null);
}

/** undefined berarti tidak ada atau sudah lewat; null berarti tidak bisa dibaca. */
export async function getEvent(slug: string): Promise<LockinEvent | undefined | null> {
  try {
    return await visitorApi<LockinEvent>(`/events/${encodeURIComponent(slug)}`);
  } catch (err) {
    return err instanceof ApiError && err.status === 404 ? undefined : null;
  }
}

/** Jadwal di zona waktu acara, misalnya "Sab, 9 Jan 2027, 19.00–21.00 WIB". Tidak bergantung pada zona server. */
export function eventWhen(e: Pick<LockinEvent, "start" | "end" | "timezone">, locale: string): string {
  const format = new Intl.DateTimeFormat(locale, { weekday: "short", day: "numeric", month: "short", year: "numeric", hour: "2-digit", minute: "2-digit", timeZone: "UTC" });
  const from = new Date(`${e.start}:00Z`);
  const to = new Date(`${e.end || e.start}:00Z`);
  return `${to > from ? format.formatRange(from, to) : format.format(from)} ${zoneLabel(e.timezone)}`;
}

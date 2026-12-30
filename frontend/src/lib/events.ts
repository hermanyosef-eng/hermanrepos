import { zoneLabel } from "./hours";
import { baseURL as wpURL, cleanHtml } from "./wordpress";

// Khusus server. Event hanya ditulis di WordPress (wordpress/mu-plugins/lockin-events.php). Tanpa
// CMS_PROVIDER=wordpress, halamannya memberi tahu bahwa event belum tersedia.
const baseURL = wpURL?.replace(/\/wp\/v2\/?$/, "/lockin/v1");

export interface LockinEvent {
  slug: string;
  title: string;
  excerpt: string;
  html: string;
  /** Jam setempat acara, "2027-01-10T19:00". */
  start: string;
  end: string;
  timezone: string;
  venue: string;
  space_slug: string;
  link: string;
  pinned: boolean;
  image: string;
}

export interface EventList {
  events: LockinEvent[];
  total_pages: number;
}

async function wp<T>(path: string): Promise<T | "missing" | null> {
  if (!baseURL) return null;
  try {
    const res = await fetch(`${baseURL}${path}`, { cache: "no-store", signal: AbortSignal.timeout(3000) });
    if (res.status === 404) return "missing";
    return res.ok ? ((await res.json()) as T) : null;
  } catch (err) {
    console.warn("WordPress tidak bisa dihubungi:", err instanceof Error ? err.message : err);
    return null;
  }
}

const clean = (e: LockinEvent): LockinEvent => ({ ...e, html: cleanHtml(e.html) });

/** null berarti WordPress tidak bisa dibaca, berbeda dari daftar yang memang kosong. */
export async function getEvents({ page = 1, date = "", perPage }: { page?: number; date?: string; perPage?: number } = {}): Promise<EventList | null> {
  const query = new URLSearchParams({ page: String(page) });
  if (date) query.set("date", date);
  if (perPage) query.set("per_page", String(perPage));
  const list = await wp<EventList>(`/events?${query}`);
  // 404 di daftar berarti pluginnya tidak terpasang.
  return list && list !== "missing" ? { ...list, events: list.events.map(clean) } : null;
}

/** undefined berarti tidak ada atau sudah lewat; null berarti WordPress tidak bisa dibaca. */
export async function getEvent(slug: string): Promise<LockinEvent | undefined | null> {
  const event = await wp<LockinEvent>(`/events/${encodeURIComponent(slug)}`);
  if (event === "missing") return undefined;
  return event && clean(event);
}

/** Jadwal di zona waktu acara, misalnya "Sab, 9 Jan 2027, 19.00–21.00 WIB". Tidak bergantung pada zona server. */
export function eventWhen(e: Pick<LockinEvent, "start" | "end" | "timezone">, locale: string): string {
  const format = new Intl.DateTimeFormat(locale, { weekday: "short", day: "numeric", month: "short", year: "numeric", hour: "2-digit", minute: "2-digit", timeZone: "UTC" });
  const from = new Date(`${e.start}:00Z`);
  const to = new Date(`${e.end || e.start}:00Z`);
  return `${to > from ? format.formatRange(from, to) : format.format(from)} ${zoneLabel(e.timezone)}`;
}

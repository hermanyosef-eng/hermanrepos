import type { MyBooking } from "./types";

const stamp = (iso: string) => new Date(iso).toISOString().replace(/[-:]|\.\d{3}/g, "");

/** Halaman "buat acara" Google Calendar dengan jadwal booking yang sudah terisi. */
export function googleCalendarUrl(b: MyBooking): string {
  const query = new URLSearchParams({
    action: "TEMPLATE",
    text: b.space_title,
    dates: `${stamp(b.start_time)}/${stamp(b.end_time)}`,
    details: b.invoice_number ?? "",
    location: b.space_address,
    ctz: b.timezone,
  });
  return `https://calendar.google.com/calendar/render?${query}`;
}

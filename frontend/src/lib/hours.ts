import type { OperatingHours } from "./types";

/** Singkatan yang tidak berganti sepanjang tahun. Zona lain memakai nama kota, karena singkatannya berubah saat daylight saving. */
const SHORT: Record<string, string> = { "Asia/Jakarta": "WIB", "Asia/Makassar": "WITA", "Asia/Jayapura": "WIT", "Asia/Tokyo": "JST" };

export const zoneLabel = (tz: string) => SHORT[tz] ?? tz.slice(tz.lastIndexOf("/") + 1).replaceAll("_", " ");

/** Urutan tampil Senin sampai Minggu; angkanya mengikuti backend (0 = Minggu). */
export const DAYS = [1, 2, 3, 4, 5, 6, 0];

export const isAllDay = (h: { open_time?: string | null; close_time?: string | null }) => h.open_time === "00:00" && h.close_time === "24:00";

/** Tanggal YYYY-MM-DD di zona waktu space (atau zona browser kalau kosong), digeser sejumlah hari. */
export const dateIn = (timeZone: string | undefined, plusDays = 0) =>
  new Date(Date.now() + plusDays * 86_400_000).toLocaleDateString("en-CA", { timeZone });

/** Jam operasional untuk tanggal YYYY-MM-DD; undefined berarti tutup. */
export const hoursOn = (hours: OperatingHours[], date: string) =>
  hours.find((h) => h.day_of_week === new Date(`${date}T00:00:00Z`).getUTCDay());

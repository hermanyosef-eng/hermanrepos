import type { OperatingHours } from "./types";

const ZONES = {
  ID: [
    { value: "Asia/Jakarta", label: "WIB" },
    { value: "Asia/Makassar", label: "WITA" },
    { value: "Asia/Jayapura", label: "WIT" },
  ],
  // Nama kota, karena singkatannya berganti saat daylight saving.
  AU: ["Sydney", "Melbourne", "Brisbane", "Adelaide", "Darwin", "Perth", "Hobart"].map((label) => ({ value: `Australia/${label}`, label })),
  JP: [{ value: "Asia/Tokyo", label: "JST" }],
};

export const zonesOf = (country: keyof typeof ZONES) => ZONES[country];

/** Pilihan zona waktu di negara yang sama dengan tz. */
export const zonesLike = (tz: string) => Object.values(ZONES).find((zones) => zones.some((z) => z.value === tz)) ?? ZONES.ID;

/** Urutan tampil Senin sampai Minggu; angkanya mengikuti backend (0 = Minggu). */
export const DAYS = [1, 2, 3, 4, 5, 6, 0];

export const zoneLabel = (tz: string) => zonesLike(tz).find((z) => z.value === tz)?.label ?? tz;

export const isAllDay = (h: { open_time?: string | null; close_time?: string | null }) => h.open_time === "00:00" && h.close_time === "24:00";

/** Tanggal YYYY-MM-DD di zona waktu space, digeser sejumlah hari. */
export const dateIn = (timeZone: string, plusDays = 0) =>
  new Date(Date.now() + plusDays * 86_400_000).toLocaleDateString("en-CA", { timeZone });

/** Jam operasional untuk tanggal YYYY-MM-DD; undefined berarti tutup. */
export const hoursOn = (hours: OperatingHours[], date: string) =>
  hours.find((h) => h.day_of_week === new Date(`${date}T00:00:00Z`).getUTCDay());

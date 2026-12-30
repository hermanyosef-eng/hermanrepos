// Zona yang dipakai tidak mengenal daylight saving, jadi selisihnya tetap.
export const ZONES = [
  { label: "WIB (Jakarta)", value: "Asia/Jakarta", offset: 7 },
  { label: "WITA (Makassar)", value: "Asia/Makassar", offset: 8 },
  { label: "WIT (Jayapura)", value: "Asia/Jayapura", offset: 9 },
  { label: "Kuala Lumpur", value: "Asia/Kuala_Lumpur", offset: 8 },
  { label: "Singapura", value: "Asia/Singapore", offset: 8 },
];

const HOUR = 3_600_000;
const offsetOf = (zone: string) => ZONES.find((z) => z.value === zone)?.offset ?? 7;

/** Jam setempat acara, "2027-01-10T19:00". */
export const localTime = (iso: string, zone: string) => new Date(Date.parse(iso) + offsetOf(zone) * HOUR).toISOString().slice(0, 16);

/**
 * Turunan jadwal untuk pencarian: hari pertama dan terakhir menurut zona acara, dan waktu event
 * hilang dari website, yaitu tengah malam sesudah hari terakhirnya.
 */
export function schedule(start: string, end: string | null | undefined, zone: string) {
  const last = end && end > start ? end : start;
  const dayFrom = localTime(start, zone).slice(0, 10);
  const dayTo = localTime(last, zone).slice(0, 10);
  return {
    dayFrom: `${dayFrom}T00:00:00.000Z`,
    dayTo: `${dayTo}T00:00:00.000Z`,
    expiresAt: new Date(Date.parse(`${dayTo}T00:00:00Z`) + (24 - offsetOf(zone)) * HOUR).toISOString(),
  };
}

export const slugify = (title: string) =>
  title
    .normalize("NFKD")
    .replace(/[\u0300-\u036f]/g, "")
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .slice(0, 100)
    .replace(/^-|-$/g, "");

import type { Space } from "./types";

export const COUNTRIES = ["ID", "AU", "JP"] as const;
export type Country = (typeof COUNTRIES)[number];

/** State Australia dan zona waktu ibu kotanya. Daftarnya sama dengan yang diterima backend. */
export const AU_STATES = {
  NSW: "Australia/Sydney",
  VIC: "Australia/Melbourne",
  QLD: "Australia/Brisbane",
  WA: "Australia/Perth",
  SA: "Australia/Adelaide",
  TAS: "Australia/Hobart",
  ACT: "Australia/Sydney",
  NT: "Australia/Darwin",
} as const;

export const isState = (s: string): s is keyof typeof AU_STATES => s in AU_STATES;

/** Zona waktu provinsi di Indonesia; aturannya sama dengan backend. */
export function zoneOfProvince(name: string): string {
  if (/\b(maluku|papua)\b/i.test(name)) return "Asia/Jayapura";
  return /\b(bali|nusa tenggara|ntb|ntt|sulawesi|gorontalo|kalimantan (selatan|timur|utara))\b/i.test(name) ? "Asia/Makassar" : "Asia/Jakarta";
}

type Address = Pick<Space, "country" | "address" | "province_state" | "regency_district" | "subdistrict" | "postal_code" | "po_box">;

/** Alamat dalam urutan yang lazim di negaranya. Space lama hanya punya alamat jalan. */
export function fullAddress(s: Address): string {
  const line = (...parts: string[]) => parts.filter(Boolean).join(" ");
  const parts = {
    ID: [s.address, s.subdistrict, s.regency_district, line(s.province_state, s.postal_code)],
    AU: [s.address, line(s.regency_district, s.province_state, s.postal_code)],
    JP: [line(s.postal_code && `〒${s.postal_code}`, s.province_state + s.regency_district, s.address)],
  }[s.country];
  return [...parts, s.po_box].filter(Boolean).join(", ");
}

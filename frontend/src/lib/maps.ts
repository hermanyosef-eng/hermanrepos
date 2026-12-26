import { fullAddress } from "./address";
import type { Space } from "./types";

export interface Point {
  lat: number;
  lng: number;
}

const NUMBER = String.raw`(-?\d{1,3}(?:\.\d+)?)`;
const PAIR = new RegExp(String.raw`^\s*${NUMBER}\s*,\s*${NUMBER}\s*$`);
// Urutan penting: !3d!4d adalah titik tempatnya, sedangkan @ hanya tengah layar peta.
const IN_URL = [
  new RegExp(`!3d${NUMBER}!4d${NUMBER}`),
  new RegExp(`[?&](?:q|query|ll|destination)=${NUMBER}(?:,|%2C)\\+?${NUMBER}`, "i"),
  new RegExp(`@${NUMBER},${NUMBER}`),
];

function point(lat: number, lng: number): Point | null {
  return Number.isFinite(lat) && Number.isFinite(lng) && Math.abs(lat) <= 90 && Math.abs(lng) <= 180 ? { lat, lng } : null;
}

/** Membaca "-6.2, 106.8" seperti yang disalin dari Google Maps. */
export function parsePair(text: string): Point | null {
  const m = PAIR.exec(text);
  return m && point(Number(m[1]), Number(m[2]));
}

/** Link pendek (maps.app.goo.gl) tidak memuat koordinat, jadi hasilnya null. */
export function parseMapsUrl(url: string): Point | null {
  for (const re of IN_URL) {
    const m = re.exec(url);
    if (m) return point(Number(m[1]), Number(m[2]));
  }
  return null;
}

/** Tautan yang disimpan bersama titik pilihan owner. */
export const mapsUrl = ({ lat, lng }: Point) => `https://www.google.com/maps?q=${lat},${lng}`;

export function embedUrl({ lat, lng }: Point): string {
  const key = process.env.NEXT_PUBLIC_GOOGLE_MAPS_API_KEY;
  return key
    ? `https://www.google.com/maps/embed/v1/place?key=${encodeURIComponent(key)}&q=${lat},${lng}&zoom=15`
    : `https://maps.google.com/maps?q=${lat},${lng}&z=15&output=embed`;
}

export const spacePoint = (s: Pick<Space, "latitude" | "longitude">): Point | null => (s.latitude === null || s.longitude === null ? null : { lat: s.latitude, lng: s.longitude });

export function mapsLink(s: Space): string {
  if (s.google_maps_url) return s.google_maps_url;
  const p = spacePoint(s);
  return `https://www.google.com/maps/search/?api=1&query=${encodeURIComponent(p ? `${p.lat},${p.lng}` : fullAddress(s))}`;
}

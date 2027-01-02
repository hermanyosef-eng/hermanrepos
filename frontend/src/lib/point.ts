/** "-6.9147, 107.6024" seperti yang disalin dari aplikasi peta. */
export const POINT_PATTERN = "\\s*-?\\d{1,2}(\\.\\d+)?\\s*,\\s*-?\\d{1,3}(\\.\\d+)?\\s*";

export interface Point {
  latitude: number | null;
  longitude: number | null;
}

export function parsePoint(text: string): Point {
  const [latitude, longitude] = text.split(",").map((part) => (part.trim() === "" ? NaN : Number(part)));
  return Number.isFinite(latitude) && Number.isFinite(longitude) ? { latitude, longitude } : { latitude: null, longitude: null };
}

export const pointText = (p?: Partial<Point>) => (p?.latitude != null && p.longitude != null ? `${p.latitude}, ${p.longitude}` : "");

export const mapUrl = (p: Partial<Point>) => (pointText(p) ? `https://www.google.com/maps?q=${p.latitude},${p.longitude}` : null);

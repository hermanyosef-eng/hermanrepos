import type { City } from "./types";

export const SORTS = ["newest", "price_asc", "price_desc", "capacity_asc", "capacity_desc", "rating_desc"] as const;
/** Pilihan rating minimum. */
export const RATINGS = [1, 2, 3, 4, 5];
/** Pilihan durasi minimum dalam jam. */
export const DURATIONS = [1, 2, 3, 4, 8];
export type Sort = (typeof SORTS)[number];

/** Nama kuncinya sama dengan parameter GET /spaces dan alamat halaman Explore. Nol atau kosong berarti tidak disaring. */
export interface Filters {
  q: string;
  category: string;
  city: string;
  min_price: number;
  max_price: number;
  min_duration: number;
  min_capacity: number;
  min_rating: number;
  sort: Sort;
}

export const EMPTY_FILTERS: Filters = { q: "", category: "", city: "", min_price: 0, max_price: 0, min_duration: 0, min_capacity: 0, min_rating: 0, sort: "newest" };

const KEYS = Object.keys(EMPTY_FILTERS) as (keyof Filters)[];

export const isFiltered = (f: Filters) => KEYS.some((k) => f[k] !== EMPTY_FILTERS[k]);

/** Hanya memuat filter yang diubah, supaya alamat halaman tetap pendek. */
export const toQuery = (f: Filters) => new URLSearchParams(KEYS.filter((k) => f[k] !== EMPTY_FILTERS[k]).map((k) => [k, String(f[k])]));

/** Membaca alamat halaman. Nilai yang tidak dikenal diabaikan, karena siapa pun bisa mengetik alamatnya. */
export function fromParams(params: Record<string, string | string[] | undefined>, cities: City[]): Filters {
  const text = (key: keyof Filters) => {
    const value = params[key];
    return typeof value === "string" ? value : "";
  };
  const number = (key: keyof Filters, max: number) => Math.min(Math.max(Math.trunc(Number(text(key))) || 0, 0), max);
  // Rentang yang terbalik ditukar.
  const prices = [number("min_price", MAX_PRICE), number("max_price", MAX_PRICE)];
  if (prices[1] && prices[1] < prices[0]!) prices.reverse();
  return {
    q: text("q"),
    category: text("category"),
    city: cities.find((c) => c.name.toLowerCase() === text("city").toLowerCase())?.name ?? "",
    min_price: prices[0]!,
    max_price: prices[1]!,
    // Angka di antara dua pilihan, misalnya dari link lama, dibulatkan ke pilihan di bawahnya.
    min_duration: DURATIONS.filter((d) => d <= number("min_duration", 24)).at(-1) ?? 0,
    min_capacity: number("min_capacity", MAX_CAPACITY),
    min_rating: number("min_rating", 5),
    sort: SORTS.find((s) => s === text("sort")) ?? "newest",
  };
}

export const MAX_PRICE = 1_000_000_000;
export const MAX_CAPACITY = 100;

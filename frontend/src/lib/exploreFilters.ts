import { COUNTRIES, type Country } from "./address";
import { CURRENCY_OF, type Currency } from "./money";
import type { City } from "./types";

export const SORTS = ["newest", "price_asc", "price_desc", "capacity_asc", "capacity_desc"] as const;
export type Sort = (typeof SORTS)[number];

/** Nama kuncinya sama dengan parameter GET /spaces dan alamat halaman Explore. Nol atau kosong berarti tidak disaring. */
export interface Filters {
  q: string;
  category: string;
  city: string;
  /** Seluruh negara; kosong kalau sebuah kota dipilih. */
  country: Country | "";
  min_price: number;
  max_price: number;
  min_duration: number;
  min_capacity: number;
  sort: Sort;
}

export const EMPTY_FILTERS: Filters = { q: "", category: "", city: "", country: "", min_price: 0, max_price: 0, min_duration: 0, min_capacity: 0, sort: "newest" };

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
  const city = cities.find((c) => c.name.toLowerCase() === text("city").toLowerCase())?.name ?? "";
  return {
    q: text("q"),
    category: text("category"),
    city,
    country: city ? "" : (COUNTRIES.find((c) => c === text("country")) ?? ""),
    min_price: number("min_price", MAX_PRICE),
    max_price: number("max_price", MAX_PRICE),
    min_duration: number("min_duration", MAX_DURATION),
    min_capacity: number("min_capacity", MAX_CAPACITY),
    sort: SORTS.find((s) => s === text("sort")) ?? "newest",
  };
}

/** Mata uang rentang harga. Tanpa lokasi berarti Rupiah, sama seperti backend. */
export const currencyOf = (f: Pick<Filters, "city" | "country">, cities: City[]): Currency =>
  CURRENCY_OF[f.country || (cities.find((c) => c.name === f.city)?.country ?? "ID")];

export const MAX_PRICE = 1_000_000_000;
export const MAX_DURATION = 12;
export const MAX_CAPACITY = 200;

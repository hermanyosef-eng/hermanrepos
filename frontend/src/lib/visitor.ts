import { headers } from "next/headers";
import { cache } from "react";
import { api } from "./api";
import type { Region } from "./types";

/** Daftarnya sama dengan api-gateway dan space-service. */
const COUNTRY_HEADERS = ["cf-ipcountry", "x-vercel-ip-country", "x-geo-country"];

/**
 * Asal pengunjung untuk diteruskan ke backend, yang selain itu hanya melihat alamat server ini.
 * Header-nya hanya dipercaya kalau frontend berada di belakang proxy, karena siapa pun bisa mengirimnya.
 */
async function visitorHeaders(): Promise<Record<string, string>> {
  if (process.env.TRUST_PROXY_HEADERS !== "true") return {};
  const incoming = await headers();
  const out: Record<string, string> = {};
  for (const name of COUNTRY_HEADERS) {
    const value = incoming.get(name);
    if (value) out[name] = value;
  }
  // Alamat terakhir ditulis proxy terdekat; yang di depannya bisa dikarang pengunjung.
  const ip = incoming.get("x-forwarded-for")?.split(",").at(-1)?.trim();
  if (ip) out["x-forwarded-for"] = ip;
  return out;
}

/** GET dari server component untuk data yang berbeda per negara pengunjung. */
export const visitorApi = async <T>(path: string) => api<T>(path, { headers: await visitorHeaders() });

/** Negara dan mata uang pengunjung, atau null kalau backend tidak menjawab. */
export const getRegion = cache(() => visitorApi<Region>("/geo/me").catch(() => null));

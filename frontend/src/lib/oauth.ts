import { ApiError, baseURL } from "./api";

export type OAuthProvider = "google" | "apple";

const KEY = "lockinspace.oauth";

interface Pending {
  verifier: string;
  next?: string;
}

const hex = (bytes: Uint8Array) => [...bytes].map((b) => b.toString(16).padStart(2, "0")).join("");

/**
 * Membuka halaman login provider. Rahasia acaknya tetap di tab ini dan hanya hash-nya yang dikirim, jadi kode yang
 * kembali tidak bisa ditukar dengan sesi oleh browser lain.
 */
export async function startOAuth(provider: OAuthProvider, next?: string): Promise<void> {
  // crypto.subtle hanya ada di HTTPS dan localhost.
  if (!crypto.subtle) throw new ApiError("", 0, [], "OAUTH_FAILED");
  const verifier = hex(crypto.getRandomValues(new Uint8Array(32)));
  const challenge = hex(new Uint8Array(await crypto.subtle.digest("SHA-256", new TextEncoder().encode(verifier))));
  sessionStorage.setItem(KEY, JSON.stringify({ verifier, next } satisfies Pending));
  window.location.assign(`${baseURL}/auth/oauth/${provider}?challenge=${challenge}`);
}

/** Login yang dimulai tab ini. Hanya bisa diambil sekali. */
export function takePendingOAuth(): Pending | null {
  const raw = sessionStorage.getItem(KEY);
  sessionStorage.removeItem(KEY);
  return raw ? (JSON.parse(raw) as Pending) : null;
}

import { GATE_EVENT, GATE_PAGES, isGate } from "./adminGate";
import { ROLES } from "./roles";
import { tokenExpiry, writeTokenCookie } from "./sessionCookie";
import type { Session, User } from "./types";

interface Envelope<T> {
  success: boolean;
  message: string;
  data: T;
  error: { code: string; details?: string[] } | null;
}

export class ApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
    readonly details: string[] = [],
    /** Kode dari backend, atau NETWORK, SERVER, UNKNOWN. Diterjemahkan di lib/errorText.ts. */
    readonly code = "",
  ) {
    super(message);
  }
}

// Di server (SSR dalam Docker) gateway dijangkau lewat nama service, bukan localhost.
export const baseURL =
  (typeof window === "undefined" ? process.env.INTERNAL_API_URL : undefined) ?? process.env.NEXT_PUBLIC_API_URL;

interface Options {
  method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
  body?: unknown;
  token?: string;
  signal?: AbortSignal;
}

export async function api<T>(path: string, { method = "GET", body, token, signal }: Options = {}): Promise<T> {
  let res: Response;
  try {
    res = await fetch(baseURL + path, {
      method,
      signal,
      cache: "no-store",
      headers: {
        ...(body !== undefined && !(body instanceof FormData) && { "Content-Type": "application/json" }),
        ...(token && { Authorization: `Bearer ${token}` }),
      },
      body: body instanceof FormData ? body : body === undefined ? undefined : JSON.stringify(body),
    });
  } catch (err) {
    if (signal?.aborted) throw err;
    throw new ApiError("Server tidak bisa dihubungi.", 0, [], "NETWORK");
  }
  return unwrap<T>(res.status, await res.json().catch(() => null));
}

/** Mengambil data dari balasan backend, atau melempar ApiError. body null berarti bukan JSON. */
export function unwrap<T>(status: number, body: unknown): T {
  const json = body as Envelope<T> | null;
  const code = json?.error?.code;
  if (status === 403 && isGate(code) && typeof window !== "undefined") {
    window.dispatchEvent(new CustomEvent(GATE_EVENT, { detail: GATE_PAGES[code] }));
  }
  if (status < 200 || status >= 300 || !json) {
    throw new ApiError(json?.message ?? "Server sedang bermasalah.", status, json?.error?.details, json?.error?.code ?? "SERVER");
  }
  return json.data;
}

export function toApiError(err: unknown): ApiError {
  return err instanceof ApiError ? err : new ApiError("Terjadi kesalahan.", 0, [], "UNKNOWN");
}

// Sesi disimpan di localStorage selama tahap scaffolding. Sebelum production, pindahkan ke cookie httpOnly.
const SESSION_KEY = "lockinspace.session";

export function getSession(): Session | null {
  try {
    const raw = localStorage.getItem(SESSION_KEY);
    const session = raw ? (JSON.parse(raw) as Session) : null;
    if (!session) return null;
    const exp = tokenExpiry(session.access_token);
    // Sesi dari versi lama memakai nama role yang sudah tidak berlaku di backend.
    const valid = ROLES.includes(session.user.role) && (exp === null || exp * 1000 > Date.now());
    return valid ? session : null;
  } catch {
    return null;
  }
}

/** Menyamakan data user di navbar setelah profilnya berubah. */
export function patchSessionUser(changes: Partial<User>) {
  const s = getSession();
  if (s) setSession({ ...s, user: { ...s.user, ...changes } });
}

export function setSession(session: Session | null) {
  if (session) localStorage.setItem(SESSION_KEY, JSON.stringify(session));
  else localStorage.removeItem(SESSION_KEY);
  writeTokenCookie(session?.access_token ?? null);
  window.dispatchEvent(new Event("lockinspace:session"));
}

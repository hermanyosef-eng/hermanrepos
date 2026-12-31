import { toWeb } from "./mobile";
import { GATE_EVENT, GATE_PAGES, isGate } from "./adminGate";
import { ROLES } from "./roles";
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

/** Hanya ada di server: api-gateway tidak membatasi halaman yang dirender Next.js. Nilainya tidak pernah masuk ke bundle browser. */
const ssrToken = typeof window === "undefined" ? process.env.SSR_TOKEN : undefined;

interface Options {
  method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
  body?: unknown;
  signal?: AbortSignal;
  headers?: Record<string, string>;
}

async function send(path: string, { method = "GET", body, signal, headers }: Options): Promise<Response> {
  try {
    return await fetch(baseURL + path, {
      method,
      signal,
      cache: "no-store",
      credentials: "include", // Cookie login HttpOnly dikirim browser, bukan dipasang dari sini.
      headers: { ...(body !== undefined && !(body instanceof FormData) && { "Content-Type": "application/json" }), ...(ssrToken && { "X-SSR-Token": ssrToken }), ...headers },
      body: body instanceof FormData ? body : body === undefined ? undefined : JSON.stringify(body),
    });
  } catch (err) {
    if (signal?.aborted) throw err;
    throw new ApiError("Server tidak bisa dihubungi.", 0, [], "NETWORK");
  }
}

type PinPrompt = () => Promise<string | null>;
let askPin: PinPrompt | null = null;

/** Dipasang PinDialog. Mengembalikan fungsi untuk melepasnya. */
export function onPinRequired(prompt: PinPrompt) {
  askPin = prompt;
  return () => {
    if (askPin === prompt) askPin = null;
  };
}

export async function api<T>(path: string, options: Options = {}): Promise<T> {
  const once = async (extra?: Record<string, string>) => {
    const res = await send(path, extra ? { ...options, headers: { ...options.headers, ...extra } } : options);
    return unwrap<T>(res.status, await res.json().catch(() => null));
  };
  try {
    return await once();
  } catch (err) {
    if (toApiError(err).code !== "PIN_REQUIRED" || !askPin) throw err;
    const token = await askPin();
    if (!token) throw err;
    return once({ "X-PIN-Token": token });
  }
}

/** Data satu halaman beserta jumlah semua hasilnya dari header X-Total-Count; 0 kalau backend tidak mengirimnya. */
export async function apiCounted<T>(path: string, options: Options = {}): Promise<{ data: T; total: number }> {
  const res = await send(path, options);
  const data = unwrap<T>(res.status, await res.json().catch(() => null));
  return { data, total: Number(res.headers.get("X-Total-Count") ?? 0) };
}

/** Satu halaman dari daftar yang panjang, dengan jumlah semua hasilnya. */
export async function apiPage<T>(path: string, options: Options = {}): Promise<{ items: T[]; total: number }> {
  const { data, total } = await apiCounted<T[]>(path, options);
  return { items: data, total: total || data.length };
}

/** Mengambil data dari balasan backend, atau melempar ApiError. body null berarti bukan JSON. */
export function unwrap<T>(status: number, body: unknown): T {
  const json = body as Envelope<T> | null;
  const code = json?.error?.code;
  if (status === 403 && isGate(code) && typeof window !== "undefined") {
    window.dispatchEvent(new CustomEvent(GATE_EVENT, { detail: GATE_PAGES[code] }));
  }
  if (status === 401 && (code === "SESSION_REPLACED" || code === "SESSION_IDLE") && typeof window !== "undefined") endSession(code);
  if (status < 200 || status >= 300 || !json) {
    throw new ApiError(json?.message ?? "Server sedang bermasalah.", status, json?.error?.details, json?.error?.code ?? "SERVER");
  }
  return json.data;
}

export function toApiError(err: unknown): ApiError {
  return err instanceof ApiError ? err : new ApiError("Terjadi kesalahan.", 0, [], "UNKNOWN");
}

/** Terisi kalau sesi berakhir karena sudah sehari; dihapus saat login lagi. */
export const EXPIRED_KEY = "lockinspace.expired";

/** Diisi alasan sesi admin diakhiri server, dibaca halaman login untuk menjelaskannya. */
export const REPLACED_KEY = "lockinspace.replaced";

function endSession(reason: string) {
  localStorage.setItem(REPLACED_KEY, reason);
  setSession(null);
  if (toWeb(window.location.pathname) !== "/admin/login") window.location.assign("/admin/login");
}

// Yang disimpan hanya data untuk tampilan (nama, role). Hak akses ditentukan backend dari cookie login.
const SESSION_KEY = "lockinspace.session";

export function getSession(): Session | null {
  try {
    const raw = localStorage.getItem(SESSION_KEY);
    const session = raw ? (JSON.parse(raw) as Session) : null;
    if (!session) return null;
    if ("access_token" in session) return dropLegacySession();
    // Sesi dari versi lama memakai nama role yang sudah tidak berlaku di backend.
    if ((session.expires_at ?? 0) <= Date.now()) {
      // Sehari sejak login: dibuang, dan halaman login menjelaskan sebabnya.
      localStorage.removeItem(SESSION_KEY);
      localStorage.setItem(EXPIRED_KEY, "1");
      return null;
    }
    return ROLES.includes(session.user.role) ? session : null;
  } catch {
    return null;
  }
}

/** Versi lama menyimpan token di localStorage dan cookie biasa. Keduanya dibuang, dan user masuk sekali lagi. */
function dropLegacySession(): null {
  localStorage.removeItem(SESSION_KEY);
  document.cookie = "lockinspace.token=; path=/; max-age=0";
  return null;
}

/** Menyamakan data user di navbar setelah profilnya berubah. */
export function patchSessionUser(changes: Partial<User>) {
  const s = getSession();
  if (s) setSession({ ...s, user: { ...s.user, ...changes } });
}

export function setSession(session: Session | null) {
  if (session) {
    const { user, expires_in, expires_at = Date.now() + expires_in * 1000 } = session;
    localStorage.setItem(SESSION_KEY, JSON.stringify({ user, expires_in, expires_at }));
    localStorage.removeItem(EXPIRED_KEY);
  } else localStorage.removeItem(SESSION_KEY);
  window.dispatchEvent(new Event("lockinspace:session"));
}

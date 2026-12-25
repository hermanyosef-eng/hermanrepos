/** Salinan access token untuk server Next.js, yang memeriksanya di lib/guard.ts. Sumbernya tetap sesi di localStorage. */
export const TOKEN_COOKIE = "lockinspace.token";

/** Waktu kedaluwarsa JWT dalam detik, atau null jika tidak terbaca. */
export function tokenExpiry(token: string): number | null {
  try {
    const payload = JSON.parse(atob(token.split(".")[1].replace(/-/g, "+").replace(/_/g, "/"))) as { exp?: unknown };
    return typeof payload.exp === "number" ? payload.exp : null;
  } catch {
    return null;
  }
}

const hasCookie = (token: string) => document.cookie.split("; ").includes(`${TOKEN_COOKIE}=${token}`);

export function writeTokenCookie(token: string | null) {
  const exp = token && tokenExpiry(token);
  const age = !token ? "; max-age=0" : exp ? `; max-age=${Math.max(0, Math.floor(exp - Date.now() / 1000))}` : "";
  const secure = window.location.protocol === "https:" ? "; secure" : "";
  document.cookie = `${TOKEN_COOKIE}=${token ?? ""}; path=/; samesite=lax${age}${secure}`;
}

/** Memasang lagi cookie yang hilang. true hanya kalau tadinya tidak ada dan sekarang benar-benar tersimpan. */
export function restoreTokenCookie(token: string): boolean {
  if (hasCookie(token)) return false;
  writeTokenCookie(token);
  return hasCookie(token);
}

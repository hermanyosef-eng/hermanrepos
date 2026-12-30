/**
 * Ponsel memakai alamat /m/..., web tanpa awalan. Halamannya sama (rewrite di next.config.ts); yang berbeda alamat dan navigasinya.
 */
export const MOBILE_PREFIX = "/m";

// Tablet memakai tampilan web. Bot dikecualikan supaya mesin pencari hanya mengindeks satu alamat.
export const isPhone = (userAgent: string) => /iPhone|iPod|Android.+Mobile|Windows Phone|Mobile.+Firefox/.test(userAgent) && !/bot|crawl|spider/i.test(userAgent);

/** Path tanpa awalan /m. */
export const toWeb = (path: string) => (path === MOBILE_PREFIX ? "/" : path.startsWith(`${MOBILE_PREFIX}/`) ? path.slice(MOBILE_PREFIX.length) : path);

/** File, API, dan halaman offline tidak punya versi ponsel. */
const shared = (path: string) => /^\/(api|_next|offline|icons|seed)(\/|$)|\.[a-z0-9]+$/i.test(path);

export function toMobile(path: string): string {
  if (shared(path) || toWeb(path) !== path) return path;
  return path === "/" ? MOBILE_PREFIX : MOBILE_PREFIX + path;
}

/** Alamat yang benar untuk perangkat ini, atau null kalau sudah benar. */
export function routeFor(path: string, phone: boolean): string | null {
  const wanted = phone ? toMobile(path) : toWeb(path);
  return wanted === path ? null : wanted;
}

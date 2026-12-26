const KEY = "lockinspace_cookie_consent";
export const CONSENT_EVENT = "lockinspace:cookie-consent";

export type CookieConsent = "all" | "essential";

/**
 * null berarti belum memilih. Saat ini situs hanya memakai cookie esensial (login dan bahasa); skrip opsional yang ditambahkan
 * nanti baru boleh dimuat kalau hasilnya "all".
 */
export function readConsent(): CookieConsent | null {
  const saved = localStorage.getItem(KEY);
  return saved === "all" || saved === "essential" ? saved : null;
}

/** null menampilkan banner lagi, supaya pilihannya bisa diganti. */
export function saveConsent(choice: CookieConsent | null) {
  if (choice) localStorage.setItem(KEY, choice);
  else localStorage.removeItem(KEY);
  window.dispatchEvent(new Event(CONSENT_EVENT));
}

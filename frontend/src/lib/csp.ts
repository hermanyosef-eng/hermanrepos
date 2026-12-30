const origin = (url: string | undefined) => (url && URL.canParse(url) ? new URL(url).origin : "");

/**
 * Content-Security-Policy halaman. Skrip hanya jalan kalau membawa nonce dari server, jadi skrip yang disisipkan lewat isi artikel
 * atau pesan tidak dijalankan browser. Font Google disajikan next/font dari situs ini sendiri.
 */
export function contentSecurityPolicy(nonce: string, dev = false): string {
  const api = origin(process.env.NEXT_PUBLIC_API_URL);
  const wordpress = origin(process.env.NEXT_PUBLIC_WORDPRESS_API_URL);
  const https = origin(process.env.NEXT_PUBLIC_APP_URL).startsWith("https:");
  // Foto space dan sampul artikel boleh dari alamat mana pun yang diisi pemiliknya, jadi yang dibatasi hanya skemanya.
  // Peta di formulir space: OpenStreetMap selalu diizinkan karena dipakai juga saat key Google ditolak.
  const google = !!process.env.NEXT_PUBLIC_GOOGLE_MAPS_API_KEY;
  const googleApis = google ? ["https://*.googleapis.com", "https://*.google.com", "https://*.gstatic.com", "data:", "blob:"] : [];
  const media = ["'self'", "blob:", "https:", https ? "" : "http:", api, wordpress];
  const rules: Record<string, string[]> = {
    "default-src": ["'self'"],
    "script-src": ["'self'", `'nonce-${nonce}'`, "'strict-dynamic'", dev ? "'unsafe-eval'" : ""],
    "style-src": ["'self'", "'unsafe-inline'", google ? "https://fonts.googleapis.com" : ""], // Atribut style dipakai React dan warna teks di artikel.
    "font-src": ["'self'", google ? "https://fonts.gstatic.com" : ""],
    "img-src": ["data:", ...media],
    "media-src": media,
    "connect-src": ["'self'", api, "https://nominatim.openstreetmap.org", ...googleApis, dev ? "ws:" : ""],
    // Tanpa ini service worker ditolak, karena 'strict-dynamic' di script-src mengabaikan 'self'.
    "worker-src": ["'self'", google ? "blob:" : ""],
    "frame-src": ["https://www.google.com", "https://maps.google.com", "https://www.youtube.com", "https://www.youtube-nocookie.com", "https://player.vimeo.com"],
    "object-src": ["'none'"],
    "base-uri": ["'self'"],
    "form-action": ["'self'"],
    "frame-ancestors": ["'none'"],
    ...(https && { "upgrade-insecure-requests": [] }),
  };
  return Object.entries(rules)
    .map(([name, values]) => [name, ...new Set(values.filter(Boolean))].join(" "))
    .join("; ");
}

// Service worker LockinSpace. Aturannya sengaja sempit: yang dijawab dari cache hanya aset statis publik dan halaman /offline.
// Semua yang lain (/api, /admin, /owner, /my-bookings, /my-balance, /auth, dan data halaman) tidak disentuh, jadi selalu dari jaringan.
const CACHE = "lockinspace-static-v1";
const OFFLINE = "/offline";
const STATIC = /^\/(_next\/static|icons|logo|seed)\/.+\.(js|css|woff2?|png|jpe?g|webp|svg|ico)$/;
const MAX_ENTRIES = 150;

// Halaman offline disimpan bersama CSS dan font yang dirujuknya, supaya tampil utuh tanpa jaringan.
async function saveOffline() {
  const cache = await caches.open(CACHE);
  const response = await fetch(OFFLINE, { credentials: "same-origin", cache: "no-store" });
  if (!response.ok) return;
  // Skrip aplikasi tidak ikut disimpan, jadi tag-nya dibuang: kalau dibiarkan, gagal memuatnya menimpa halaman ini dengan layar error.
  // Yang dipertahankan hanya skrip kecil next-themes, supaya mode gelap tetap berlaku.
  const html = (await response.text())
    .replace(/<script\b[^>]*>[\s\S]*?<\/script>/g, (tag) => (tag.includes("classList") && !tag.includes("__next_f") ? tag : ""))
    .replace(/<link\b[^>]*(rel="modulepreload"|as="script")[^>]*>/g, "");
  const headers = new Headers(response.headers);
  headers.delete("content-length");
  headers.delete("content-encoding");
  await cache.put(OFFLINE, new Response(html, { headers }));
  const assets = [...new Set(html.match(/\/_next\/static\/[^"'\\\s)]+\.(css|woff2)/g) || [])];
  await Promise.all(assets.map((url) => cache.add(url).catch(() => {})));
}

async function fromCache(request) {
  const cache = await caches.open(CACHE);
  const hit = await cache.match(request);
  if (hit) return hit;
  const response = await fetch(request);
  if (response.ok) {
    await cache.put(request, response.clone());
    const keys = await cache.keys();
    const extra = keys.filter((key) => !key.url.endsWith(OFFLINE)).slice(0, Math.max(0, keys.length - MAX_ENTRIES));
    await Promise.all(extra.map((key) => cache.delete(key)));
  }
  return response;
}

self.addEventListener("install", (event) => {
  event.waitUntil(saveOffline().then(() => self.skipWaiting()));
});

self.addEventListener("activate", (event) => {
  event.waitUntil(
    caches
      .keys()
      .then((names) => Promise.all(names.filter((name) => name !== CACHE).map((name) => caches.delete(name))))
      .then(() => self.clients.claim()),
  );
});

self.addEventListener("message", (event) => {
  if (event.data === "refresh-offline") event.waitUntil(saveOffline().catch(() => {}));
});

self.addEventListener("fetch", (event) => {
  const { request } = event;
  const url = new URL(request.url);
  if (request.method !== "GET" || url.origin !== self.location.origin) return;
  if (request.mode === "navigate") {
    // Selalu dari jaringan dan tidak pernah disimpan; halaman offline hanya kalau jaringannya gagal.
    event.respondWith(fetch(request).catch(async () => (await caches.match(OFFLINE)) || Response.error()));
  } else if (STATIC.test(url.pathname)) {
    event.respondWith(fromCache(request));
  }
});

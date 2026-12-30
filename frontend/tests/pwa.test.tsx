import { readFileSync } from "node:fs";
import { NextRequest } from "next/server";
import { describe, expect, test, vi } from "vitest";
import manifest from "@/app/manifest";
import { contentSecurityPolicy } from "@/lib/csp";
import { isPhone, routeFor, toMobile, toWeb } from "@/lib/mobile";
import { proxy } from "@/proxy";

const IPHONE = "Mozilla/5.0 (iPhone; CPU iPhone OS 19_0 like Mac OS X) AppleWebKit/605.1.15 Mobile/15E148 Safari/604.1";
const ANDROID = "Mozilla/5.0 (Linux; Android 16; Pixel 10) AppleWebKit/537.36 Chrome/150 Mobile Safari/537.36";
const DESKTOP = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/150 Safari/537.36";
const IPAD = "Mozilla/5.0 (iPad; CPU OS 19_0 like Mac OS X) AppleWebKit/605.1.15 Mobile/15E148 Safari/604.1";
const BOT = `${ANDROID} (compatible; Googlebot/2.1)`;

describe("rute ponsel", () => {
  test("hanya ponsel yang memakai /m; tablet, desktop, dan bot memakai alamat web", () => {
    expect([IPHONE, ANDROID, DESKTOP, IPAD, BOT].map(isPhone)).toEqual([true, true, false, false, false]);
  });

  test("awalan /m dipasang dan dilepas, kecuali untuk file, API, dan halaman offline", () => {
    expect(toMobile("/")).toBe("/m");
    expect(toMobile("/owner/spaces")).toBe("/m/owner/spaces");
    expect(toMobile("/messages")).toBe("/m/messages");
    expect(toMobile("/m/explore")).toBe("/m/explore");
    for (const path of ["/api/session", "/offline", "/sw.js", "/manifest.webmanifest", "/icons/icon-192.png", "/robots.txt"]) expect(toMobile(path)).toBe(path);
    expect([toWeb("/m"), toWeb("/m/admin/users"), toWeb("/messages")]).toEqual(["/", "/admin/users", "/messages"]);
    expect(routeFor("/explore", false)).toBeNull();
  });

  const visit = (path: string, agent: string, accept = "text/html") => proxy(new NextRequest(`http://localhost:3000${path}`, { headers: { "user-agent": agent, accept } }));

  test("pemuatan halaman dialihkan sesuai perangkat dengan query utuh", () => {
    const moved = visit("/explore?city=Bandung", ANDROID);
    expect(moved.status).toBe(307);
    expect(moved.headers.get("location")).toBe("http://localhost:3000/m/explore?city=Bandung");
    expect(visit("/m/my-bookings", DESKTOP).headers.get("location")).toBe("http://localhost:3000/my-bookings");
    for (const response of [visit("/m/explore", IPHONE), visit("/explore", DESKTOP), visit("/explore", ANDROID, "text/x-component")]) {
      expect(response.status).toBe(200);
      expect(response.headers.get("content-security-policy")).toContain("worker-src 'self'");
    }
  });
});

test("manifest: standalone dengan ikon 192 dan 512 yang ukurannya benar", () => {
  const app = manifest();
  expect([app.name, app.short_name, app.display, app.start_url]).toEqual(["LockinSpace", "LockinSpace", "standalone", "/"]);
  for (const icon of app.icons!) {
    const png = readFileSync(`public${icon.src}`);
    expect(`${png.readUInt32BE(16)}x${png.readUInt32BE(20)}`).toBe(icon.sizes);
  }
  expect(contentSecurityPolicy("x")).toContain("worker-src 'self'");
});

describe("service worker", () => {
  /** Menjalankan sw.js dengan self dan fetch palsu, lalu mengembalikan permintaan mana yang ia jawab sendiri. */
  function load(network: () => Promise<Response>) {
    const listeners: Record<string, (event: unknown) => void> = {};
    const put = vi.fn();
    const cache = { match: vi.fn().mockResolvedValue(undefined), put, keys: vi.fn().mockResolvedValue([]), delete: vi.fn(), add: vi.fn() };
    const caches = { open: vi.fn().mockResolvedValue(cache), match: vi.fn().mockResolvedValue(new Response("halaman offline")), keys: vi.fn(), delete: vi.fn() };
    const self = { location: { origin: "http://localhost:3000" }, addEventListener: (name: string, fn: (event: unknown) => void) => (listeners[name] = fn) };
    new Function("self", "caches", "fetch", "Response", readFileSync("public/sw.js", "utf8"))(self, caches, network, Response);
    const handle = (url: string, mode = "cors", method = "GET") => {
      let answer: Promise<Response> | undefined;
      listeners.fetch({ request: { url, mode, method }, respondWith: (value: Promise<Response>) => (answer = value) });
      return answer;
    };
    const send = (name: string, data?: string) => {
      let done: Promise<unknown> | undefined;
      listeners[name]({ data, waitUntil: (value: Promise<unknown>) => (done = value) });
      return done;
    };
    return { handle, put, send };
  }

  const origin = "http://localhost:3000";

  test("API, halaman akun, dan data halaman tidak disentuh, jadi selalu dari jaringan", () => {
    const { handle } = load(async () => new Response("ok"));
    for (const path of ["/api/session", "/admin/users", "/owner/spaces", "/my-bookings", "/my-balance", "/auth", "/m/my-balance", "/explore?_rsc=1", "/profile"]) {
      expect(handle(origin + path), path).toBeUndefined();
    }
    expect(handle("http://localhost:8000/api/v1/wallet")).toBeUndefined();
    expect(handle(`${origin}/_next/static/a.js`, "cors", "POST")).toBeUndefined();
  });

  test("navigasi tidak pernah disimpan; offline memakai halaman /offline", async () => {
    const online = load(async () => new Response("segar"));
    await expect(online.handle(`${origin}/my-bookings`, "navigate")!.then((r) => r.text())).resolves.toBe("segar");
    expect(online.put).not.toHaveBeenCalled();
    const offline = load(() => Promise.reject(new TypeError("offline")));
    await expect(offline.handle(`${origin}/m/my-balance`, "navigate")!.then((r) => r.text())).resolves.toBe("halaman offline");
  });

  test("halaman offline disimpan tanpa skrip aplikasi, skrip tema tetap ada", async () => {
    const theme = `<script nonce="x">document.documentElement.classList.add("dark")</script>`;
    const html = `<html><link rel="preload" as="script" href="/_next/static/a.js">${theme}<script src="/_next/static/a.js"></script><script>self.__next_f.push("classList")</script><p>offline</p></html>`;
    const { send, put } = load(async () => new Response(html));
    await send("message", "refresh-offline");
    await expect(put.mock.calls[0][1].text()).resolves.toBe(`<html>${theme}<p>offline</p></html>`);
  });

  test("hanya aset statis publik yang masuk cache", async () => {
    const { handle, put } = load(async () => new Response("aset"));
    await handle(`${origin}/_next/static/chunks/a.js`);
    await handle(`${origin}/icons/icon-192.png`);
    expect(put).toHaveBeenCalledTimes(2);
    expect(handle(`${origin}/api/foto.png`)).toBeUndefined();
  });
});

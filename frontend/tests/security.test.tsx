import { render } from "@testing-library/react";
import { readdirSync, readFileSync } from "node:fs";
import { NextRequest } from "next/server";
import { expect, test, vi } from "vitest";
import { SafeHtml } from "@/components/SafeHtml";
import { safeNext } from "@/lib/safeNext";
import { proxy } from "@/proxy";
import nextConfig from "../next.config";

const html = (input: string) => render(<SafeHtml html={input} />).container.innerHTML.toLowerCase();

test.each([
  "<script>alert(1)</script>",
  "<img src=x onerror=alert(1)>",
  '<a href="javascript:alert(1)">x</a>',
  '<a href="java\tscript:alert(1)">x</a>',
  '<img src="data:image/svg+xml,<svg onload=alert(1)>">',
  "<svg><script>alert(1)</script></svg>",
  '<iframe src="https://evil.test/"></iframe>',
  '<iframe srcdoc="<script>alert(1)</script>"></iframe>',
  '<iframe src="https://www.youtube.com.evil.test/embed/x"></iframe>',
  '<form action="https://evil.test"><input name="password"></form>',
  '<math><mtext></form><form><mglyph><style></math><img src onerror=alert(1)>',
])("SafeHtml membuang %s", (payload) => {
  const out = html(`<p>Halo</p>${payload}`);
  expect(out).toContain("<p>halo</p>");
  expect(out).not.toMatch(/<script|onerror|onload|javascript|data:|<iframe|<svg|<form|<input|evil\.test/);
});

test("SafeHtml mempertahankan format editor", () => {
  const input =
    '<h2 style="text-align: center">Judul</h2><p><strong>a</strong><em>b</em><u>c</u><s>d</s><span style="color: #ff0000">e</span></p><ul><li>f</li></ul>' +
    '<a href="https://a.test" target="_blank">g</a><img src="/seed/a.jpg" alt="h"><iframe src="https://www.youtube.com/embed/x"></iframe>';
  const out = html(input);
  for (const part of ["text-align: center", "<strong>", "<em>", "<u>", "<s>", "color: #ff0000", "<li>", 'href="https://a.test"', 'target="_blank"', 'src="/seed/a.jpg"', "<iframe"]) expect(out).toContain(part);
});

test("dangerouslySetInnerHTML hanya dipakai di SafeHtml", () => {
  const files = readdirSync("src", { recursive: true, encoding: "utf8" }).filter((f) => f.endsWith(".tsx"));
  const users = files.filter((f) => readFileSync(`src/${f}`, "utf8").includes("dangerouslySetInnerHTML={"));
  expect(users.map((f) => f.replaceAll("\\", "/"))).toEqual(["components/SafeHtml.tsx"]);
});

test("CSP: nonce baru di setiap halaman, tanpa unsafe-inline untuk skrip", () => {
  vi.stubEnv("NEXT_PUBLIC_API_URL", "http://api.test/api/v1");
  const policy = () => proxy(new NextRequest("http://app.test/")).headers.get("Content-Security-Policy")!;
  const csp = policy();
  const rule = (name: string) => csp.split("; ").find((r) => r.startsWith(`${name} `));
  expect(rule("script-src")).toMatch(/'nonce-[\w=+/]+'/);
  expect(rule("script-src")).not.toMatch(/unsafe-inline|unsafe-eval|\*/);
  expect(rule("connect-src")).toBe("connect-src 'self' http://api.test https://nominatim.openstreetmap.org");
  expect(rule("frame-src")).toContain("https://www.google.com");
  expect(rule("frame-ancestors")).toBe("frame-ancestors 'none'");
  expect(rule("object-src")).toBe("object-src 'none'");
  expect(policy()).not.toBe(csp);
});

test("security header terpasang di semua halaman", async () => {
  const [{ source, headers }] = await nextConfig.headers!();
  expect(source).toBe("/:path*");
  expect(Object.fromEntries(headers.map((h) => [h.key, h.value]))).toEqual({
    "X-Content-Type-Options": "nosniff",
    "X-Frame-Options": "DENY",
    "Referrer-Policy": "strict-origin-when-cross-origin",
    "Permissions-Policy": "geolocation=(self), camera=(self), microphone=()",
  });
});

test("link notifikasi hanya boleh menuju situs ini", () => {
  expect(safeNext("/my-bookings#b1")).toBe("/my-bookings#b1");
  for (const bad of ["javascript:alert(1)", "https://evil.test", "//evil.test", "/\\evil.test", "data:text/html,x"]) expect(safeNext(bad)).toBeUndefined();
});

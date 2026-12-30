import { NextResponse, type NextRequest } from "next/server";
import { contentSecurityPolicy } from "./lib/csp";
import { isPhone, routeFor } from "./lib/mobile";

/** Membuat nonce baru untuk setiap halaman. Next.js membacanya dari header CSP di request lalu memasangnya di skripnya sendiri. */
export function proxy(request: NextRequest) {
  // Hanya pemuatan halaman penuh; navigasi di dalam aplikasi disesuaikan MobileRoute.
  if (request.method === "GET" && request.headers.get("accept")?.includes("text/html")) {
    const wanted = routeFor(request.nextUrl.pathname, isPhone(request.headers.get("user-agent") ?? ""));
    if (wanted) {
      const url = request.nextUrl.clone();
      url.pathname = wanted;
      const moved = NextResponse.redirect(url, 307);
      moved.headers.set("Vary", "User-Agent");
      return moved;
    }
  }
  const nonce = btoa(crypto.randomUUID());
  const csp = contentSecurityPolicy(nonce, process.env.NODE_ENV === "development");
  const headers = new Headers(request.headers);
  headers.set("x-nonce", nonce);
  headers.set("Content-Security-Policy", csp);
  const response = NextResponse.next({ request: { headers } });
  response.headers.set("Content-Security-Policy", csp);
  return response;
}

export const config = {
  matcher: [{ source: "/((?!api|_next/static|_next/image|seed/|favicon.ico|sw.js|icons/).*)", missing: [{ type: "header", key: "next-router-prefetch" }] }],
};

import type { NextConfig } from "next";
import createNextIntlPlugin from "next-intl/plugin";

// Content-Security-Policy dipasang di src/proxy.ts karena nonce-nya berbeda untuk setiap halaman.
const securityHeaders = [
  { key: "X-Content-Type-Options", value: "nosniff" },
  { key: "X-Frame-Options", value: "DENY" },
  { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
  { key: "Permissions-Policy", value: "geolocation=(self), camera=(self), microphone=()" },
  ...(process.env.NEXT_PUBLIC_APP_URL?.startsWith("https://") ? [{ key: "Strict-Transport-Security", value: "max-age=31536000; includeSubDomains" }] : []),
];

const nextConfig: NextConfig = {
  poweredByHeader: false,
  headers: async () => [
    { source: "/:path*", headers: securityHeaders },
    // Browser harus selalu memeriksa versi service worker terbaru.
    { source: "/sw.js", headers: [{ key: "Cache-Control", value: "no-cache" }] },
  ],
  output: "standalone",
  // Mengaktifkan forbidden() dan app/forbidden.tsx.
  experimental: { authInterrupts: true },
  // Alamat ponsel /m/... memakai halaman yang sama; lihat src/lib/mobile.ts.
  rewrites: async () => [
    { source: "/m", destination: "/" },
    { source: "/m/:path*", destination: "/:path*" },
  ],
  // Alamat lama masih ada di email dan bookmark.
  redirects: async () => [
    { source: "/login", destination: "/auth", permanent: false },
    { source: "/register", has: [{ type: "query", key: "intent", value: "spaceowner" }], destination: "/auth?mode=register&role=PROVIDER", permanent: false },
    { source: "/register", destination: "/auth?mode=register", permanent: false },
    { source: "/info/career", destination: "/careers", permanent: true },
    { source: "/info/help", destination: "/info/faqs", permanent: true },
    { source: "/bookings", destination: "/my-bookings", permanent: true },
    { source: "/admin/kyc", destination: "/admin/verifications", permanent: false },
    { source: "/admin-portal", destination: "/admin", permanent: true },
    { source: "/provider/dashboard", destination: "/owner/dashboard", permanent: true },
  ],
};

export default createNextIntlPlugin("./src/i18n/request.ts")(nextConfig);

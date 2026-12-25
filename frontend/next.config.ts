import type { NextConfig } from "next";
import createNextIntlPlugin from "next-intl/plugin";

const nextConfig: NextConfig = {
  output: "standalone",
  // Mengaktifkan forbidden() dan app/forbidden.tsx.
  experimental: { authInterrupts: true },
  // Alamat lama masih ada di email dan bookmark.
  redirects: async () => [
    { source: "/login", destination: "/auth", permanent: false },
    { source: "/info/help", destination: "/info/faqs", permanent: true },
    { source: "/bookings", destination: "/my-bookings", permanent: true },
    { source: "/admin-portal", destination: "/admin", permanent: true },
    { source: "/provider/dashboard", destination: "/owner/dashboard", permanent: true },
  ],
};

export default createNextIntlPlugin("./src/i18n/request.ts")(nextConfig);

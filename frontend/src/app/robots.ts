import type { MetadataRoute } from "next";
import { siteUrl } from "@/lib/siteUrl";

export const dynamic = "force-dynamic";

// Halaman akun, tidak ada isinya untuk mesin pencari. Area admin sengaja tidak ditulis di sini: file ini bisa dibaca siapa saja,
// sedangkan alamatnya disembunyikan. Halamannya sudah menjawab 404 untuk umum dan halaman login-nya memakai noindex.
const PRIVATE_PATHS = ["/api/", "/owner/", "/staff/", "/checkin/", "/my-bookings", "/my-balance", "/messages", "/profile", "/complete-profile", "/help/tickets", "/m/", "/offline"];

export default function robots(): MetadataRoute.Robots {
  return { rules: { userAgent: "*", allow: "/", disallow: PRIVATE_PATHS }, sitemap: siteUrl("/sitemap.xml") };
}

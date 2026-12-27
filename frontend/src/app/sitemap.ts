import type { MetadataRoute } from "next";
import { apiPage } from "@/lib/api";
import { SITE_PAGES } from "@/lib/infoPages";
import { siteUrl } from "@/lib/siteUrl";
import type { Space } from "@/lib/types";
import { getPosts } from "@/lib/wordpress";

export const dynamic = "force-dynamic";

const STATIC = ["/", "/explore", "/blog", "/careers", "/info/faqs", ...SITE_PAGES.map((slug) => `/info/${slug}`)];
/** Batas halaman per daftar, supaya satu permintaan sitemap tidak membebani backend. */
const MAX_PAGES = 100;

/** Memanggil load untuk setiap halaman. Daftar yang gagal dimuat dilewati, jadi sitemap tetap berisi halaman lainnya. */
async function every(load: (page: number) => Promise<{ paths: string[]; pages: number }>): Promise<string[]> {
  const out: string[] = [];
  try {
    for (let page = 1, pages = 1; page <= Math.min(pages, MAX_PAGES); page++) {
      const next = await load(page);
      out.push(...next.paths);
      pages = next.pages;
      if (next.paths.length === 0) break;
    }
  } catch (err) {
    console.error("sitemap: sebagian daftar tidak bisa dimuat", err);
  }
  return out;
}

/** Space yang tayang di negara bawaan server, artikel blog, dan halaman publik. */
export default async function sitemap(): Promise<MetadataRoute.Sitemap> {
  let size = 0; // Jumlah space per halaman, diketahui dari halaman pertama.
  const [spaces, posts] = await Promise.all([
    every(async (page) => {
      const { items, total } = await apiPage<Space>(`/spaces?page=${page}`);
      size ||= items.length;
      return { paths: items.map((s) => `/spaces/${s.slug}`), pages: size ? Math.ceil(total / size) : 0 };
    }),
    every(async (page) => {
      const { posts: list, totalPages } = await getPosts(page);
      return { paths: list.map((p) => `/blog/${p.slug}`), pages: totalPages };
    }),
  ]);
  return [...new Set([...STATIC, ...spaces, ...posts])].map((path) => ({ url: siteUrl(path) }));
}

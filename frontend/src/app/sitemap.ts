import type { MetadataRoute } from "next";
import { apiPage } from "@/lib/api";
import { getEvents } from "@/lib/events";
import { SITE_PAGES } from "@/lib/infoPages";
import { siteUrl } from "@/lib/siteUrl";
import type { Space } from "@/lib/types";
import { getPosts } from "@/lib/content";

export const dynamic = "force-dynamic";

const STATIC = ["/", "/explore", "/events", "/talent", "/experiences", "/community", "/promo", "/blog", "/careers", "/info/faqs", ...SITE_PAGES.map((slug) => `/info/${slug}`)];
/** Batas halaman per daftar, supaya satu permintaan sitemap tidak membebani backend. */
const MAX_PAGES = 100;

/** Daftar disimpan di memori server, supaya sitemap yang diminta berkali-kali tidak ikut memanggil backend ratusan kali. */
const FRESH_MS = 60 * 60_000;
/** Umur daftar yang sebagiannya gagal dimuat. */
const RETRY_MS = 60_000;
let cached: { paths: Promise<string[]>; until: number } | null = null;

/** Memanggil load untuk setiap halaman. Daftar yang gagal dimuat dilewati, jadi sitemap tetap berisi halaman lainnya. */
async function every(load: (page: number) => Promise<{ paths: string[]; pages: number }>): Promise<{ paths: string[]; complete: boolean }> {
  const out: string[] = [];
  let complete = true;
  try {
    for (let page = 1, pages = 1; page <= Math.min(pages, MAX_PAGES); page++) {
      const next = await load(page);
      out.push(...next.paths);
      pages = next.pages;
      if (next.paths.length === 0) break;
    }
  } catch (err) {
    complete = false;
    console.error("sitemap: sebagian daftar tidak bisa dimuat", err);
  }
  return { paths: out, complete };
}

async function dynamicPaths(entry: { until: number }): Promise<string[]> {
  let size = 0; // Jumlah space per halaman, diketahui dari halaman pertama.
  const lists = await Promise.all([
    every(async (page) => {
      const { items, total } = await apiPage<Space>(`/spaces?page=${page}`);
      size ||= items.length;
      return { paths: items.map((s) => `/spaces/${s.slug}`), pages: size ? Math.ceil(total / size) : 0 };
    }),
    every(async (page) => {
      const { posts: list, totalPages } = await getPosts(page);
      return { paths: list.map((p) => `/blog/${p.slug}`), pages: totalPages };
    }),
    // Service cms yang tidak aktif atau mati berarti tanpa event, bukan sitemap yang gagal.
    every(async (page) => {
      const list = await getEvents({ page, perPage: 100 });
      return { paths: (list?.events ?? []).map((e) => `/events/${e.slug}`), pages: list?.total_pages ?? 0 };
    }),
  ]);
  entry.until = Date.now() + (lists.every((l) => l.complete) ? FRESH_MS : RETRY_MS);
  return lists.flatMap((l) => l.paths);
}

/** Space yang tayang di negara bawaan server, artikel blog, event, dan halaman publik. */
export default async function sitemap(): Promise<MetadataRoute.Sitemap> {
  if (!cached || cached.until < Date.now()) {
    const entry = { paths: Promise.resolve<string[]>([]), until: Infinity }; // Permintaan yang bersamaan menunggu pemuatan yang sama.
    entry.paths = dynamicPaths(entry);
    cached = entry;
  }
  return [...new Set([...STATIC, ...(await cached.paths)])].map((path) => ({ url: siteUrl(path) }));
}

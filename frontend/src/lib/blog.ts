import type { BlogCategory } from "./types";

/** Labelnya ada di messages: blog.category-*. */
export const BLOG_CATEGORIES: BlogCategory[] = ["artikel", "pemberitahuan", "help", "faq", "privacy"];

/** Slug halaman /info ke kategori artikel yang ikut tampil di sana. */
export const INFO_CATEGORIES: Record<string, BlogCategory[] | undefined> = { faqs: ["faq", "help"], privacy: ["privacy"] };

/** Halaman /info tempat artikel kategori ini tampil, atau undefined kalau tampil di /blog. */
export const infoPageOf = (category: BlogCategory) => Object.keys(INFO_CATEGORIES).find((k) => INFO_CATEGORIES[k]?.includes(category));

/** Alamat publik sebuah artikel. */
export function postHref(category: BlogCategory, slug: string): string {
  const page = infoPageOf(category);
  return page ? `/info/${page}` : `/blog/${slug}`;
}

export const slugify = (title: string) =>
  title
    .normalize("NFKD")
    .replace(/[\u0300-\u036f]/g, "")
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .slice(0, 100)
    .replace(/^-|-$/g, "");

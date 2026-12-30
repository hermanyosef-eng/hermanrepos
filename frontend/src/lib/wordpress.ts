import { decodeHTML } from "entities";
import { getLocale, getMessages } from "next-intl/server";
import { cache } from "react";
import sanitizeHtml from "sanitize-html";
import type en from "../../messages/en.json";
import { api, ApiError } from "./api";
import { INFO_CATEGORIES } from "./blog";
import { FAQ_DEFAULT_CATEGORY, type FaqEntry } from "./faqs";
import { SITE_PAGES } from "./infoPages";
import type { BlogCategory, PublicFaq, PublicSitePage } from "./types";

// Khusus server. Di dalam Docker, WordPress dijangkau lewat nama service, bukan localhost.
// CMS_PROVIDER=local tidak menghubunginya sama sekali.
export const baseURL = process.env.CMS_PROVIDER === "wordpress" ? process.env.WORDPRESS_INTERNAL_API_URL || process.env.NEXT_PUBLIC_WORDPRESS_API_URL : undefined;
const PER_PAGE = 12;
export interface WpPage {
  slug: string;
  title: string;
  /** Teks biasa untuk ringkasan dan meta description. */
  excerpt: string;
  /** HTML yang sudah disanitasi, aman untuk dangerouslySetInnerHTML. */
  html: string;
  /** Bahasa isinya, jika diketahui. */
  locale?: string;
}

export interface WpPost extends WpPage {
  date: string;
  category: string | null;
  image: { url: string; alt: string } | null;
}

interface RawPage {
  slug: string;
  title: { rendered: string };
  excerpt?: { rendered: string };
  content: { rendered: string };
}

interface RawPost extends RawPage {
  date_gmt: string;
  _embedded?: {
    "wp:featuredmedia"?: { source_url?: string; alt_text?: string }[];
    "wp:term"?: { name: string; taxonomy: string }[][];
  };
}

/** Awal isi salinan artikel /admin/blog di WordPress (WordPressMarker di space-service). Aslinya sudah dibaca dari database. */
const MIRROR_MARKER = "<!-- lockinspace:";

const plain = (html: string) => decodeHTML(sanitizeHtml(html, { allowedTags: [], allowedAttributes: {} })).replace(/\s+/g, " ").trim();

function summary(html: string) {
  const text = plain(html.replaceAll("<", " <"));
  return text.length > 200 ? `${text.slice(0, 200).trimEnd()}…` : text;
}

const COLOR = /^(#[0-9a-f]{3,8}|rgba?\([\d.,% ]+\))$/i;
/** Ukurannya diatur rich-text di globals.css. */
const TITLE_CLASS = "rich-title";

/** Sesi login ada di localStorage, jadi skrip dari CMS tidak boleh ikut berjalan di halaman ini. */
export const cleanHtml = (html: string) =>
  sanitizeHtml(html, {
    allowedTags: [...sanitizeHtml.defaults.allowedTags, "img", "iframe"],
    allowedAttributes: {
      a: ["href", "target", "rel"],
      img: ["src", "srcset", "sizes", "alt", "width", "height", "loading"],
      iframe: ["src", "title", "allowfullscreen"],
      span: ["style"],
      mark: ["style"],
      ol: ["start"],
      "*": ["id"],
      ...Object.fromEntries(["p", "h1", "h2", "h3", "h4"].map((tag) => [tag, ["id", "style", "class"]])),
    },
    // Format dari editor artikel. Daftar yang sama ada di services/space-service/internal/models/sanitize.go.
    allowedClasses: { h2: [TITLE_CLASS] },
    allowedStyles: {
      span: { color: [COLOR], "font-family": [/^[\w ,"'-]+$/] },
      mark: { "background-color": [COLOR] },
      ...Object.fromEntries(["p", "h1", "h2", "h3", "h4"].map((tag) => [tag, { "text-align": [/^(left|center|right|justify)$/] }])),
    },
    allowedSchemes: ["http", "https", "mailto", "tel"],
    allowedIframeHostnames: ["www.youtube.com", "www.youtube-nocookie.com", "player.vimeo.com"],
    // Judul halaman sudah memakai h1, jadi h1 di dalam isi menjadi h2 dengan ukuran yang tetap besar.
    transformTags: { h1: (_tagName, attribs) => ({ tagName: "h2", attribs: { ...attribs, class: TITLE_CLASS } }), a: (tagName, attribs) => ({ tagName, attribs: { ...attribs, rel: "noopener noreferrer" } }) },
  });

function toPage(raw: RawPage): WpPage {
  return {
    slug: raw.slug,
    title: plain(raw.title.rendered),
    excerpt: plain(raw.excerpt?.rendered ?? "").replace(/\s*\[…\]$/, "…"),
    html: cleanHtml(raw.content.rendered),
  };
}

type Messages = typeof en;

function toPost(raw: RawPost): WpPost {
  const media = raw._embedded?.["wp:featuredmedia"]?.[0];
  const category = raw._embedded?.["wp:term"]?.flat().find((t) => t.taxonomy === "category");
  return {
    ...toPage(raw),
    date: `${raw.date_gmt}Z`,
    category: category ? plain(category.name) : null,
    image: media?.source_url ? { url: media.source_url, alt: media.alt_text ?? "" } : null,
  };
}

/** Artikel yang ditulis di wp-admin. Kosong kalau CMS_PROVIDER bukan wordpress atau WordPress tidak bisa dihubungi. */
async function wpPosts(query: string): Promise<WpPost[]> {
  if (!baseURL) return [];
  try {
    const res = await fetch(`${baseURL}/posts?_embed=1&${query}`, { cache: "no-store", signal: AbortSignal.timeout(3000) });
    const items: unknown = res.ok ? await res.json() : [];
    return Array.isArray(items) ? (items as RawPost[]).filter((p) => !p.content.rendered.includes(MIRROR_MARKER)).map(toPost) : [];
  } catch (err) {
    console.warn("WordPress tidak bisa dihubungi:", err instanceof Error ? err.message : err);
    return [];
  }
}

/** Halaman /info tambahan yang ditulis di WordPress. null berarti tidak ada atau WordPress tidak bisa dihubungi. */
async function fetchPage(slug: string): Promise<RawPage | null> {
  if (!baseURL) return null;
  try {
    const res = await fetch(`${baseURL}/pages?slug=${encodeURIComponent(slug)}`, { cache: "no-store", signal: AbortSignal.timeout(3000) });
    if (!res.ok) return null;
    const items: unknown = await res.json();
    return Array.isArray(items) ? ((items as RawPage[])[0] ?? null) : null;
  } catch (err) {
    console.warn("WordPress tidak bisa dihubungi:", err instanceof Error ? err.message : err);
    return null;
  }
}

const basePage = async (slug: string): Promise<WpPage | null> => {
  if (SITE_PAGES.some((s) => s === slug)) {
    const page = await api<PublicSitePage>(`/pages/${slug}?locale=${await getLocale()}`);
    const html = cleanHtml(page.html);
    return { slug, title: page.title, excerpt: summary(html), html, locale: page.locale };
  }
  const raw = await fetchPage(slug);
  return raw?.content.rendered.trim() ? toPage(raw) : null;
};

const escapeHtml = (s: string) => s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;");

/**
 * Halaman /info. Artikel /admin/blog berkategori Privacy ditambahkan di bawah isi utamanya, mulai dari
 * yang terlama. Melempar error kalau API mati. cache(): generateMetadata dan halamannya berbagi satu request.
 */
export const getPageBySlug = cache(async (slug: string): Promise<WpPage | null> => {
  const categories = INFO_CATEGORIES[slug];
  const [base, posts] = await Promise.all([basePage(slug), categories ? localPosts(categories.join()) : []]);
  if (!base) return null;
  const extra = posts.toReversed().map((p) => `<h2>${escapeHtml(p.title)}</h2>${cleanHtml(p.html)}`);
  return { ...base, html: [base.html, ...extra].join("") };
});

/** Pertanyaan dari /admin/pages, lalu artikel /admin/blog berkategori FAQ atau Help mulai dari yang terlama. Melempar error kalau API mati. */
export async function getFaqs(): Promise<FaqEntry[]> {
  const [items, posts] = await Promise.all([api<PublicFaq[]>(`/faqs?locale=${await getLocale()}`), localPosts((INFO_CATEGORIES.faqs ?? []).join())]);
  return [
    ...items.map(({ id, category, question, answer, html, image_url, locale }) => ({ id, category, question, html: cleanHtml(html), text: answer, image_url, locale })),
    ...posts.toReversed().map((p) => ({ id: p.slug, category: FAQ_DEFAULT_CATEGORY, question: p.title, html: cleanHtml(p.html), text: plain(p.html), image_url: null })),
  ];
}

/** Artikel terbit dari /admin/blog. */
interface LocalPost {
  title: string;
  slug: string;
  category: BlogCategory;
  html: string;
  cover_url: string;
  published_at: string;
}

const localPost = (p: LocalPost, messages: Messages): WpPost => {
  const html = cleanHtml(p.html);
  return {
    slug: p.slug,
    title: p.title,
    excerpt: summary(html),
    html,
    date: p.published_at,
    category: messages.blog[`category-${p.category}`],
    image: p.cover_url ? { url: p.cover_url, alt: "" } : null,
  };
};

const publishedPosts = (category: string) => api<LocalPost[]>(`/blog/posts?category=${category}`);

/** Pelengkap halaman /info: isi utamanya tetap tampil walau artikelnya gagal dimuat. */
async function localPosts(category: string): Promise<LocalPost[]> {
  try {
    return await publishedPosts(category);
  } catch (err) {
    console.warn("Artikel dari database tidak bisa dimuat:", err instanceof Error ? err.message : err);
    return [];
  }
}

/**
 * Artikel /blog: dari /admin/blog, ditambah tulisan wp-admin kalau CMS_PROVIDER=wordpress (100 terbaru).
 * Melempar error kalau API mati, supaya tidak terlihat seperti blog kosong.
 */
export async function getPosts(page = 1): Promise<{ posts: WpPost[]; totalPages: number }> {
  const [list, external, messages] = await Promise.all([publishedPosts("artikel,pemberitahuan"), wpPosts("per_page=100"), getMessages()]);
  const slugs = new Set(list.map((p) => p.slug));
  const all = [...list.map((p) => localPost(p, messages)), ...external.filter((p) => !slugs.has(p.slug))].sort((a, b) => Date.parse(b.date) - Date.parse(a.date));
  return { posts: all.slice((page - 1) * PER_PAGE, page * PER_PAGE), totalPages: Math.ceil(all.length / PER_PAGE) };
}

export const getPostBySlug = cache(async (slug: string): Promise<WpPost | null> => {
  try {
    return localPost(await api<LocalPost>(`/blog/posts/${encodeURIComponent(slug)}`), await getMessages());
  } catch (err) {
    if (!(err instanceof ApiError && err.status === 404)) throw err;
    return (await wpPosts(`slug=${encodeURIComponent(slug)}`))[0] ?? null;
  }
});

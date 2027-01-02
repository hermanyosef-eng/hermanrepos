import { decodeHTML } from "entities";
import { getLocale, getMessages } from "next-intl/server";
import { cache } from "react";
import sanitizeHtml from "sanitize-html";
import type en from "../../messages/en.json";
import { api, ApiError } from "./api";
import { INFO_CATEGORIES } from "./blog";
import { FAQ_DEFAULT_CATEGORY, type FaqEntry } from "./faqs";
import { SITE_PAGES } from "./infoPages";
import { keep, kept } from "./pageStore";
import type { BlogCategory, Career, PublicFaq, PublicSitePage } from "./types";

// Khusus server. Halaman /info dan artikel /admin/blog dibaca dari API. CMS_PROVIDER=payload membaca About Us, Privacy,
// FAQ, dan karier dari service cms/ (API jadi cadangan), serta menambahkan artikel dan event dari sana. Di dalam Docker, cms dijangkau lewat nama service.
/** CMS_PROVIDER=payload: blog dan event dibaca dari service cms/. */
export const payloadURL = process.env.CMS_PROVIDER === "payload" ? `${process.env.PAYLOAD_INTERNAL_URL || "http://localhost:8086"}/api/public` : undefined;
const PER_PAGE = 12;
export interface ContentPage {
  slug: string;
  title: string;
  /** Teks biasa untuk ringkasan dan meta description. */
  excerpt: string;
  /** HTML yang sudah disanitasi, aman untuk dangerouslySetInnerHTML. */
  html: string;
  /** Bahasa isinya, jika diketahui. */
  locale?: string;
}

export interface Post extends ContentPage {
  date: string;
  category: string | null;
  image: { url: string; alt: string } | null;
  details?: Details;
}

/** Isian tambahan artikel dan event dari Payload. */
export interface Details {
  space_name: string;
  city: string;
  photos: string[];
  /** ID video YouTube, "" kalau tidak ada. */
  youtube: string;
}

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

type Messages = typeof en;

type PayloadPost = Details & { slug: string; title: string; excerpt: string; html: string; date: string; category: BlogCategory; image: string };

/** Artikel yang ditulis di admin Payload. Kosong kalau CMS_PROVIDER bukan payload atau Payload tidak bisa dihubungi. */
async function payloadPosts(slug = ""): Promise<Post[]> {
  if (!payloadURL) return [];
  try {
    const res = await fetch(`${payloadURL}/posts${slug && `?slug=${encodeURIComponent(slug)}`}`, { cache: "no-store", signal: AbortSignal.timeout(3000) });
    const { posts }: { posts: PayloadPost[] } = res.ok ? await res.json() : { posts: [] };
    const messages = await getMessages();
    return posts.map(({ slug, title, excerpt, html, date, category, image, space_name, city, photos, youtube }) => {
      const safe = cleanHtml(html);
      return {
        slug, title, date, html: safe,
        excerpt: excerpt || summary(safe),
        category: messages.blog[`category-${category}`],
        image: image ? { url: image, alt: "" } : null,
        details: { space_name, city, photos, youtube },
      };
    });
  } catch (err) {
    console.warn("Payload tidak bisa dihubungi:", err instanceof Error ? err.message : err);
    return [];
  }
}

/** Jawaban cms, atau null kalau CMS_PROVIDER bukan payload, isinya belum ada, atau cms tidak bisa dihubungi. */
async function fromPayload<T>(path: string): Promise<T | null> {
  if (!payloadURL) return null;
  try {
    const res = await fetch(`${payloadURL}${path}`, { cache: "no-store", signal: AbortSignal.timeout(3000) });
    return res.ok ? ((await res.json()) as T) : null;
  } catch (err) {
    console.warn("Payload tidak bisa dihubungi:", err instanceof Error ? err.message : err);
    return null;
  }
}

const contentPage = (slug: string, page: { title: string; html: string; locale: string }): ContentPage => {
  const html = cleanHtml(page.html);
  return { slug, title: page.title, excerpt: summary(html), html, locale: page.locale };
};

const apiPage = async (slug: string) => contentPage(slug, await api<PublicSitePage>(`/pages/${slug}?locale=${await getLocale()}`));

/** Halaman yang dipindah ke Payload. Contact tetap dari API. */
async function payloadPage(slug: string): Promise<ContentPage | null> {
  if (slug !== "about-us" && slug !== "privacy") return null;
  const page = await fromPayload<{ title: string; html: string; locale: string }>(`/pages/${slug}?locale=${await getLocale()}`);
  return page?.title && page.html ? contentPage(slug, page) : null;
}

const escapeHtml = (s: string) => s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;");

/**
 * Halaman /info. Artikel /admin/blog berkategori Privacy ditambahkan di bawah isi utamanya, mulai dari
 * yang terlama. Melempar error kalau API mati. cache(): generateMetadata dan halamannya berbagi satu request.
 */
export const getPageBySlug = cache(async (slug: string): Promise<ContentPage | null> => {
  if (!SITE_PAGES.some((s) => s === slug)) return null;
  if (slug === "privacy") return privacyPage();
  const categories = INFO_CATEGORIES[slug];
  const [base, posts] = await Promise.all([payloadPage(slug).then((p) => p ?? apiPage(slug)), categories ? localPosts(categories.join()) : []]);
  return withPosts(base, posts);
});

const withPosts = (base: ContentPage, posts: LocalPost[]): ContentPage => ({
  ...base,
  html: [base.html, ...posts.toReversed().map((p) => `<h2>${escapeHtml(p.title)}</h2>${cleanHtml(p.html)}`)].join(""),
});

/**
 * Privacy harus selalu bisa dibaca. Selama sumbernya sehat, hasil lengkapnya disimpan di Redis; kalau tidak, salinan
 * itu yang dipakai, baru kemudian isi lama di API.
 */
async function privacyPage(): Promise<ContentPage> {
  const locale = await getLocale();
  const key = `privacy:${locale}`;
  const categories = (INFO_CATEGORIES.privacy ?? []).join();
  try {
    const base = payloadURL ? await payloadPage("privacy") : await apiPage("privacy");
    if (!base) throw new Error("Privacy tidak tersedia dari cms");
    const page = withPosts(base, categories ? await publishedPosts(categories) : []);
    await keep(key, page);
    return page;
  } catch (err) {
    // Bahasa yang belum pernah dibuka belum punya salinan; versi Indonesia atau Inggris lebih baik daripada halaman error.
    const copy = (await kept<ContentPage>(key)) ?? (await kept<ContentPage>("privacy:id")) ?? (await kept<ContentPage>("privacy:en"));
    if (copy) return copy;
    console.warn("Privacy memakai cadangan API:", err instanceof Error ? err.message : err);
    return withPosts((await payloadPage("privacy")) ?? (await apiPage("privacy")), categories ? await localPosts(categories) : []);
  }
}

/** Lowongan yang sedang dibuka. Melempar error kalau API mati. */
export async function getCareers(): Promise<Career[]> {
  const external = await fromPayload<{ careers: Career[] }>("/careers");
  return external?.careers ?? api<Career[]>("/careers");
}

async function faqItems(): Promise<FaqEntry[]> {
  const locale = await getLocale();
  const external = await fromPayload<{ faqs: Omit<FaqEntry, "text">[] }>(`/faqs?locale=${locale}`);
  if (external?.faqs?.length) return external.faqs.map((f) => ({ ...f, html: cleanHtml(f.html), text: plain(f.html) }));
  const items = await api<PublicFaq[]>(`/faqs?locale=${locale}`);
  return items.map(({ id, category, question, answer, html, image_url, locale }) => ({ id, category, question, html: cleanHtml(html), text: answer, image_url, locale }));
}

/** Pertanyaan dari Payload atau /admin/pages, lalu artikel /admin/blog berkategori FAQ atau Help mulai dari yang terlama. Melempar error kalau API mati. */
export async function getFaqs(): Promise<FaqEntry[]> {
  const [items, posts] = await Promise.all([faqItems(), localPosts((INFO_CATEGORIES.faqs ?? []).join())]);
  return [
    ...items,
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

const localPost = (p: LocalPost, messages: Messages): Post => {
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
 * Artikel /blog: dari /admin/blog, ditambah tulisan admin Payload kalau CMS_PROVIDER=payload (100 terbaru).
 * Melempar error kalau API mati, supaya tidak terlihat seperti blog kosong.
 */
export async function getPosts(page = 1): Promise<{ posts: Post[]; totalPages: number }> {
  const [list, external, messages] = await Promise.all([publishedPosts("artikel,pemberitahuan"), payloadPosts(), getMessages()]);
  const slugs = new Set(list.map((p) => p.slug));
  const all = [...list.map((p) => localPost(p, messages)), ...external.filter((p) => !slugs.has(p.slug))].sort((a, b) => Date.parse(b.date) - Date.parse(a.date));
  return { posts: all.slice((page - 1) * PER_PAGE, page * PER_PAGE), totalPages: Math.ceil(all.length / PER_PAGE) };
}

export const getPostBySlug = cache(async (slug: string): Promise<Post | null> => {
  try {
    return localPost(await api<LocalPost>(`/blog/posts/${encodeURIComponent(slug)}`), await getMessages());
  } catch (err) {
    if (!(err instanceof ApiError && err.status === 404)) throw err;
    return (await payloadPosts(slug))[0] ?? null;
  }
});

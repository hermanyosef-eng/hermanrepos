import { convertLexicalToHTML } from "@payloadcms/richtext-lexical/html";
import type { Endpoint, PayloadRequest, Where } from "payload";
import { youtubeId } from "./collections/fields.ts";
import { localTime } from "./schedule.ts";

// Satu-satunya pintu baca untuk website: hanya yang sudah terbit. REST bawaan Payload tetap butuh login.

type Doc = Record<string, any>;

const html = (data: Doc["content"]) => (data ? convertLexicalToHTML({ data }) : "");
const base = () => process.env.PAYLOAD_PUBLIC_URL || "http://localhost:8086";
const image = (media: Doc | number | null | undefined) => {
  const url = typeof media === "object" && media ? (media.sizes?.large?.url ?? media.url) : "";
  return url ? new URL(url, base()).toString() : "";
};
const PUBLISHED: Where = { _status: { equals: "published" } };

/** Bahasa yang diminta, lalu Inggris, lalu Indonesia; sama dengan space-service. */
const fallbacks = (locale: string) => [...new Set([locale, "en", "id"])];

async function localized(req: PayloadRequest, collection: string, where: Where[]): Promise<Doc[]> {
  for (const locale of fallbacks(param(req, "locale") || "id")) {
    const found = await req.payload.find({ collection: collection as never, where: { and: [PUBLISHED, { locale: { equals: locale } }, ...where] }, sort: collection === "faqs" ? "sortOrder" : "slug", limit: 300, depth: 1 });
    if (found.docs.length) return found.docs as Doc[];
  }
  return [];
}

const detailData = (d: Doc) => ({
  space_name: d.spaceName ?? "",
  city: d.city ?? "",
  photos: (d.photos ?? []).map(image).filter(Boolean),
  youtube: youtubeId(d.youtube ?? ""),
});

const eventData = (e: Doc) => ({
  ...detailData(e),
  slug: e.slug,
  title: e.title,
  excerpt: e.excerpt ?? "",
  html: html(e.content),
  start: localTime(e.start, e.start_tz),
  end: localTime(e.end && e.end > e.start ? e.end : e.start, e.start_tz),
  timezone: e.start_tz,
  venue: e.venue ?? "",
  space_slug: e.spaceSlug ?? "",
  link: e.link ?? "",
  pinned: !!e.pinned,
  image: image(e.poster),
});

const param = (req: PayloadRequest, name: string) => req.searchParams.get(name) ?? "";
const missing = () => Response.json({ code: "not_found" }, { status: 404 });

/** Event terbit yang belum lewat. Disematkan dulu, lalu yang tanggalnya paling dekat. */
const findEvents = (req: PayloadRequest, where: Where[], page: number, limit: number) =>
  req.payload.find({
    collection: "events",
    where: { and: [PUBLISHED, { expiresAt: { greater_than: new Date().toISOString() } }, ...where] },
    sort: ["-pinned", "start"],
    page,
    limit,
    depth: 1,
  });

export const publicEndpoints: Endpoint[] = [
  { path: "/health", method: "get", handler: () => Response.json({ status: "ok", service: "cms" }) },
  {
    path: "/public/pages/:slug",
    method: "get",
    handler: async (req) => {
      const [page] = await localized(req, "pages", [{ slug: { equals: String(req.routeParams?.slug) } }]);
      return page ? Response.json({ slug: page.slug, locale: page.locale, title: page.title, html: html(page.content) }) : missing();
    },
  },
  {
    path: "/public/faqs",
    method: "get",
    handler: async (req) =>
      Response.json({
        faqs: (await localized(req, "faqs", [])).map((f) => ({ id: `payload-${f.id}`, locale: f.locale, category: f.category, question: f.question, html: html(f.answer), image_url: image(f.image) || f.imageUrl || null })),
      }),
  },
  {
    path: "/public/careers",
    method: "get",
    handler: async (req) => {
      const found = await req.payload.find({
        collection: "careers" as never,
        where: { and: [{ isActive: { equals: true } }, { or: [{ expiresAt: { exists: false } }, { expiresAt: { greater_than: new Date().toISOString() } }] }] },
        sort: "-createdAt",
        limit: 100,
      });
      return Response.json({
        careers: (found.docs as Doc[]).map((j) => ({ id: `payload-${j.id}`, title: j.title, department: j.department ?? null, location: j.location ?? null, employment_type: j.employmentType,
          description: j.description ?? null, requirements: j.requirements, apply_url: j.applyUrl ?? null, expires_at: j.expiresAt ?? null })),
      });
    },
  },
  {
    path: "/public/events",
    method: "get",
    handler: async (req) => {
      const date = param(req, "date");
      const on: Where[] = /^\d{4}-\d{2}-\d{2}$/.test(date) ? [{ dayFrom: { less_than_equal: `${date}T00:00:00.000Z` } }, { dayTo: { greater_than_equal: `${date}T00:00:00.000Z` } }] : [];
      const limit = Math.min(100, Math.max(1, Number(param(req, "per_page")) || 12));
      const found = await findEvents(req, on, Math.max(1, Math.trunc(Number(param(req, "page"))) || 1), limit);
      return Response.json({ events: found.docs.map(eventData), total_pages: found.totalDocs ? found.totalPages : 0 });
    },
  },
  {
    path: "/public/events/:slug",
    method: "get",
    handler: async (req) => {
      const found = await findEvents(req, [{ slug: { equals: String(req.routeParams?.slug) } }], 1, 1);
      return found.docs[0] ? Response.json(eventData(found.docs[0])) : missing();
    },
  },
  {
    path: "/public/posts",
    method: "get",
    handler: async (req) => {
      const slug = param(req, "slug");
      const found = await req.payload.find({ collection: "posts", where: { and: [PUBLISHED, ...(slug ? [{ slug: { equals: slug } }] : [])] }, sort: "-publishedAt", limit: 100, depth: 1 });
      return Response.json({
        posts: found.docs.map((p: Doc) => ({ ...detailData(p), slug: p.slug, title: p.title, excerpt: p.excerpt ?? "", html: html(p.content), date: p.publishedAt, category: p.category, image: image(p.cover) })),
      });
    },
  },
];

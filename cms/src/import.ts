import { convertMarkdownToLexical, editorConfigFactory } from "@payloadcms/richtext-lexical";
import type { Payload } from "payload";
import { LOCALES, PAGE_SLUGS } from "./collections/site.ts";

type Row = Record<string, any>;

/** Jawaban API space-service, atau null kalau tidak ada. */
async function read(path: string): Promise<any> {
  const res = await fetch(`${process.env.SPACE_SERVICE_URL}/api/v1${path}`, { signal: AbortSignal.timeout(10_000) });
  if (res.status === 404) return null;
  if (!res.ok) throw new Error(`space-service membalas ${res.status} untuk ${path}`);
  return ((await res.json()) as Row).data;
}

/**
 * Memindahkan halaman, FAQ, dan lowongan yang sudah ada ke Payload. Hanya mengisi koleksi yang masih kosong, jadi
 * perubahan di Payload tidak pernah ditimpa. Gagal berarti dicoba lagi saat start berikutnya.
 */
export async function importSite(payload: Payload) {
  if (!process.env.SPACE_SERVICE_URL) return;
  const empty = async (collection: "pages" | "faqs" | "careers") => (await payload.count({ collection: collection as never })).totalDocs === 0;
  const editorConfig = await editorConfigFactory.default({ config: payload.config });
  const rich = (markdown: string) => convertMarkdownToLexical({ editorConfig, markdown });
  const add = (collection: string, data: Row) => payload.create({ collection: collection as never, data: { _status: "published", ...data } as never });
  try {
    if (await empty("pages")) {
      const rows: Row[] = [];
      for (const slug of PAGE_SLUGS) {
        for (const locale of LOCALES) {
          const page = await read(`/pages/${slug}?locale=${locale}`);
          // Bahasa yang belum ada dijawab dengan bahasa cadangan; yang itu tidak disalin.
          if (page?.locale === locale) rows.push({ slug, locale, title: page.title, content: rich(page.content) });
        }
      }
      for (const row of rows) await add("pages", row);
      payload.logger.info(`${rows.length} halaman diimpor`);
    }
    if (await empty("faqs")) {
      const rows: Row[] = [];
      for (const locale of LOCALES) {
        for (const f of ((await read(`/faqs?locale=${locale}`)) ?? []) as Row[]) {
          if (f.locale === locale) rows.push({ locale, category: f.category, question: f.question, answer: rich(f.answer), imageUrl: f.image_url ?? "", sortOrder: f.display_order });
        }
      }
      for (const row of rows) await add("faqs", row);
      payload.logger.info(`${rows.length} FAQ diimpor`);
    }
    if (await empty("careers")) {
      const jobs = ((await read("/careers")) ?? []) as Row[];
      for (const j of jobs) {
        await add("careers", { title: j.title, department: j.department, location: j.location, employmentType: j.employment_type, description: j.description,
          requirements: j.requirements, applyUrl: j.apply_url, expiresAt: j.expires_at, isActive: true });
      }
      payload.logger.info(`${jobs.length} lowongan diimpor`);
    }
  } catch (err) {
    payload.logger.warn({ err }, "impor halaman belum berhasil");
  }
}

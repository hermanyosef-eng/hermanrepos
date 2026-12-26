"use client";

import Link from "next/link";
import { useCallback, useState, type FormEvent } from "react";
import { useLocale, useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { InfoArticle } from "@/components/InfoArticle";
import { MarkdownField } from "@/components/MarkdownField";
import { Success } from "@/components/Success";
import { directionOf, isLocale, LOCALES, type AppLocale } from "@/i18n/config";
import { api } from "@/lib/api";
import { useFormat } from "@/lib/format";
import { SITE_PAGES } from "@/lib/infoPages";
import type { SitePage } from "@/lib/types";
import { useAdminActions } from "@/lib/useAdminActions";
import { useAdminSession } from "@/lib/useAdminSession";
import { useSubmit } from "@/lib/useSubmit";
import { FaqManager } from "./FaqManager";

const TABS = ["faqs", ...SITE_PAGES] as const;
type Slug = (typeof TABS)[number];
type Draft = Pick<SitePage, "title" | "content">;

export function PagesAdmin() {
  const session = useAdminSession();
  return session && <Editor />;
}

function Editor() {
  const t = useTranslations("pages");
  const common = useTranslations("common");
  const footer = useTranslations("footer");
  const f = useFormat();
  const [pages, setPages] = useState<SitePage[] | null>(null);
  const [slug, setSlug] = useState<Slug>("faqs");
  const [locale, setLocale] = useState<AppLocale>(useLocale());
  // Disimpan per halaman dan bahasa, jadi berpindah tab tidak menghilangkan tulisan.
  const [drafts, setDrafts] = useState<Record<string, Draft | undefined>>({});
  const [preview, setPreview] = useState<{ title: string; html: string } | null>(null);
  const [done, setDone] = useState<string | null>(null);
  const load = useCallback(async () => setPages(await api<SitePage[]>("/admin/pages")), []);
  const { error: loadError } = useAdminActions(load);
  const { error, busy, run } = useSubmit(setDone);

  const key = `${slug}/${locale}`;
  const saved = pages?.find((p) => p.slug === slug && p.locale === locale);
  const value: Draft = drafts[key] ?? { title: saved?.title ?? "", content: saved?.content ?? "" };
  const dirty = value.title !== (saved?.title ?? "") || value.content !== (saved?.content ?? "");
  const dir = directionOf(locale);

  function open(nextSlug: Slug, nextLocale: AppLocale) {
    setSlug(nextSlug);
    setLocale(nextLocale);
    setPreview(null);
    setDone(null);
  }

  function edit(change: Partial<Draft>) {
    setDone(null);
    setDrafts((all) => ({ ...all, [key]: { ...value, ...change } }));
  }

  function save(e: FormEvent) {
    e.preventDefault();
    void run(async () => {
      const page = await api<SitePage>(`/admin/pages/${slug}`, { method: "PUT", body: { locale, ...value } });
      setPages((list) => [...(list ?? []).filter((p) => p.slug !== slug || p.locale !== locale), page]);
      setDrafts((all) => ({ ...all, [key]: undefined }));
      return t("saved");
    });
  }

  function showPreview() {
    void run(async () => {
      const { html } = await api<{ html: string }>("/admin/blog/preview", { method: "POST", body: { content: value.content } });
      setPreview({ title: value.title, html });
      return "";
    });
  }

  function lastUpdate() {
    if (!saved) return t("missing");
    if (!saved.updated_by) return t("builtIn");
    const date = f.dateTime(saved.updated_at);
    return saved.updated_by_name ? t("updatedBy", { name: saved.updated_by_name, date }) : t("updatedUnknown", { date });
  }

  const languagePicker = (
    <label className="field">
      {t("contentLanguage")}
      <select value={locale} disabled={busy} onChange={(e) => isLocale(e.target.value) && open(slug, e.target.value)} className="glass-input">
        {LOCALES.map((l) => (
          <option key={l.code} value={l.code}>
            {l.name}
          </option>
        ))}
      </select>
    </label>
  );

  return (
    <div className="grid grid-cols-1 gap-5">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div role="group" aria-label={t("page")} className="flex flex-wrap gap-2">
          {TABS.map((s) => (
            <button
              key={s}
              type="button"
              aria-pressed={s === slug}
              disabled={busy}
              onClick={() => open(s, locale)}
              className="glass-pill px-4 py-2 font-semibold transition-all duration-300 active:scale-[0.98] aria-pressed:bg-brand aria-pressed:text-on-brand"
            >
              {s === "faqs" ? t("faqs") : footer(s)}
            </button>
          ))}
        </div>
        {slug !== "faqs" && languagePicker}
      </div>
      {slug === "faqs" && <FaqManager key={locale} locale={locale} languagePicker={languagePicker} />}
      {slug !== "faqs" && <FormError error={loadError ?? error} />}
      <Success>{done}</Success>
      {slug !== "faqs" && !pages && !loadError && <p>{t("loading")}</p>}
      {pages && preview && (
        <section aria-label={t("preview")} className="grid gap-5">
          <button type="button" className="btn-quiet justify-self-start px-6" onClick={() => setPreview(null)}>
            {t("backToEdit")}
          </button>
          <div className="mx-auto w-full max-w-3xl">
            <InfoArticle heading="h2" lang={locale} title={preview.title} html={preview.html} />
          </div>
        </section>
      )}
      {slug !== "faqs" && pages && !preview && (
        <form onSubmit={save} className="glass-panel grid grid-cols-1 gap-4 p-5 sm:p-8">
          <p className="text-sm text-zinc-500 dark:text-zinc-400">{lastUpdate()}</p>
          <label className="field">
            {common("title")}
            <input value={value.title} required maxLength={200} lang={locale} dir={dir} onChange={(e) => edit({ title: e.target.value })} className="glass-input" />
          </label>
          <MarkdownField value={value.content} rows={18} maxLength={100_000} lang={locale} dir={dir} onChange={(content) => edit({ content })} />
          <div className="flex flex-wrap items-center gap-3">
            <button className="btn" disabled={busy || !dirty}>
              {t("save")}
            </button>
            <button type="button" className="btn-quiet px-6" disabled={busy || !value.content.trim()} onClick={showPreview}>
              {t("preview")}
            </button>
            <Link href={`/info/${slug}`} className="btn-quiet px-6">
              {t("view")}
            </Link>
            {dirty && <p className="text-sm font-semibold">{t("unsaved")}</p>}
          </div>
        </form>
      )}
    </div>
  );
}

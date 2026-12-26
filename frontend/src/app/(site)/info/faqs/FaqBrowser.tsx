"use client";

import { ChevronDown, LayoutGrid, Search } from "lucide-react";
import Link from "next/link";
import { useTranslations } from "next-intl";
import { useEffect, useState } from "react";
import { ImageLightbox } from "@/components/ImageLightbox";
import { Pills } from "@/components/Pills";
import { SafeHtml } from "@/components/SafeHtml";
import { FAQ_CATEGORIES, matchesFaq, type FaqEntry } from "@/lib/faqs";

const DEBOUNCE_MS = 200;

/** Semua pertanyaan sudah ada di halaman, jadi pencarian dan filternya tidak perlu request lagi. */
export function FaqBrowser({ entries }: { entries: FaqEntry[] }) {
  const t = useTranslations();
  const [typed, setTyped] = useState("");
  const [query, setQuery] = useState("");
  const [category, setCategory] = useState("");
  const [zoomed, setZoomed] = useState<FaqEntry | null>(null);
  useEffect(() => {
    const timer = setTimeout(() => setQuery(typed.trim()), DEBOUNCE_MS);
    return () => clearTimeout(timer);
  }, [typed]);

  // Kategori tanpa pertanyaan tidak ditawarkan.
  const pills = [
    { value: "", label: t("common.all"), icon: LayoutGrid },
    ...FAQ_CATEGORIES.filter((c) => entries.some((e) => e.category === c.value)).map((c) => ({ value: c.value, label: t(`faq.category-${c.key}`), icon: c.icon })),
  ];
  const found = query ? entries.filter((e) => matchesFaq(query, e.question, e.text)) : entries;
  const shown = category ? found.filter((e) => e.category === category) : found;

  return (
    <>
      <label role="search" className="glass-pill flex items-center gap-3 px-6 has-focus-visible:outline-2 has-focus-visible:outline-brand">
        <Search strokeWidth={1.5} className="size-6 shrink-0" aria-hidden />
        <span className="sr-only">{t("faq.search")}</span>
        <input
          type="search"
          value={typed}
          maxLength={100}
          onChange={(e) => setTyped(e.target.value)}
          placeholder={t("faq.searchPlaceholder")}
          className="w-full min-w-0 bg-transparent py-5 text-lg text-ellipsis outline-none placeholder:text-zinc-500 dark:placeholder:text-zinc-400"
        />
      </label>
      {pills.length > 2 && (
        <div className="-mb-4">
          <Pills label={t("common.category")} items={pills} value={category} onChange={setCategory} />
        </div>
      )}
      <p role="status" className="sr-only">
        {query || category ? t("faq.results", { count: shown.length }) : ""}
      </p>

      {shown.length > 0 && (
        <ul className="glass-panel divide-y divide-zinc-900/10 overflow-hidden dark:divide-white/10">
          {shown.map((e) => (
            <li key={e.id} lang={e.locale}>
              <details className="group">
                <summary className="flex min-h-16 cursor-pointer list-none items-center gap-4 px-5 py-4 font-semibold transition-colors duration-300 hover:bg-zinc-900/[0.04] focus-visible:-outline-offset-4 sm:px-8 dark:hover:bg-white/5 [&::-webkit-details-marker]:hidden">
                  <span dir="auto" className="min-w-0 flex-1 text-lg leading-snug wrap-anywhere">
                    {e.question}
                  </span>
                  <ChevronDown className="size-5 shrink-0 transition-transform duration-300 group-open:rotate-180" strokeWidth={1.75} aria-hidden />
                </summary>
                <div className="grid grid-cols-1 gap-4 px-5 pb-6 sm:px-8">
                  <SafeHtml html={e.html} />
                  {e.image_url && (
                    <button
                      type="button"
                      aria-label={t("faq.zoom", { question: e.question })}
                      onClick={() => setZoomed(e)}
                      className="cursor-zoom-in justify-self-start overflow-hidden rounded-2xl border border-zinc-900/10 transition-all duration-300 active:scale-[0.98] dark:border-white/10"
                    >
                      <img src={e.image_url} alt="" loading="lazy" className="max-h-80 max-w-full object-contain" />
                    </button>
                  )}
                </div>
              </details>
            </li>
          ))}
        </ul>
      )}

      {shown.length > 0 ? (
        <div className="glass-panel flex flex-wrap items-center justify-between gap-4 p-6 sm:px-8">
          <p>{t("blog.helpNote")}</p>
          <Link href="/help" className="btn">
            {t("blog.helpAction")}
          </Link>
        </div>
      ) : (
        <div className="glass-panel grid justify-items-start gap-4 p-6 sm:p-8">
          <h2 className="wrap-anywhere">{query ? t("faq.noMatch", { query }) : t("faq.none")}</h2>
          <p>{t("faq.noMatchNote")}</p>
          <div className="flex flex-wrap gap-2">
            <Link href="/help" className="btn">
              {t("blog.helpAction")}
            </Link>
            {category && found.length > 0 && (
              <button type="button" className="btn-quiet px-6" onClick={() => setCategory("")}>
                {t("faq.searchAll")}
              </button>
            )}
          </div>
        </div>
      )}
      {zoomed?.image_url && <ImageLightbox src={zoomed.image_url} alt={zoomed.question} onClose={() => setZoomed(null)} />}
    </>
  );
}

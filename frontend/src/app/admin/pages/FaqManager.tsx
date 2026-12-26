"use client";

import { ArrowDown, ArrowUp, ChevronDown, Plus, Search } from "lucide-react";
import Link from "next/link";
import { useCallback, useState, type ReactNode } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { SafeHtml } from "@/components/SafeHtml";
import { Success } from "@/components/Success";
import { Toggle } from "@/components/Toggle";
import { directionOf, type AppLocale } from "@/i18n/config";
import { api } from "@/lib/api";
import { faqCategoryKey, matchesFaq } from "@/lib/faqs";
import type { AdminFaq } from "@/lib/types";
import { useAdminActions } from "@/lib/useAdminActions";
import { FaqForm } from "./FaqForm";

const PATH = "/admin/faqs";

/** Daftar pertanyaan satu bahasa. */
export function FaqManager({ locale, languagePicker }: { locale: AppLocale; languagePicker: ReactNode }) {
  const t = useTranslations();
  const [items, setItems] = useState<AdminFaq[] | null>(null);
  const [search, setSearch] = useState("");
  const [opened, setOpened] = useState<string | null>(null);
  const [editing, setEditing] = useState<AdminFaq | "new" | null>(null);
  const [deleting, setDeleting] = useState<AdminFaq | null>(null);
  const [busy, setBusy] = useState(false);
  const [done, setDone] = useState<string | null>(null);
  const load = useCallback(async () => setItems(await api<AdminFaq[]>(`${PATH}?locale=${locale}`)), [locale]);
  const { error, run } = useAdminActions(load);
  const dir = directionOf(locale);
  const query = search.trim();

  async function act(action: () => Promise<unknown>) {
    setBusy(true);
    setDone(null);
    await run(action);
    setBusy(false);
  }

  /** Menukar dua pertanyaan bersebelahan, lalu menyimpan urutan yang berubah saja. */
  function move(from: number, to: number) {
    const list = [...(items ?? [])];
    [list[from], list[to]] = [list[to], list[from]];
    void act(async () => {
      for (const [i, item] of list.entries()) {
        if (item.display_order !== i) await api(`${PATH}/${item.id}`, { method: "PATCH", body: { display_order: i } });
      }
    });
  }

  // Nomor dan tombol urutan mengikuti posisi di seluruh daftar, bukan di hasil pencarian.
  const shown = (items ?? []).map((item, i) => ({ item, i })).filter(({ item }) => !query || matchesFaq(query, item.question, item.answer));

  return (
    <section aria-label={t("pages.faqs")} className="grid grid-cols-1 gap-4">
      <div className="glass-panel grid gap-4 p-5 md:grid-cols-[auto_1fr_auto] md:items-end">
        {languagePicker}
        <label className="field">
          {t("faq.adminSearch")}
          <span className="relative">
            <Search className="pointer-events-none absolute start-4 top-1/2 size-5 -translate-y-1/2" strokeWidth={1.5} aria-hidden />
            <input type="search" value={search} maxLength={100} onChange={(e) => setSearch(e.target.value)} className="glass-input w-full ps-12" />
          </span>
        </label>
        <button type="button" className="btn gap-2" onClick={() => setEditing("new")}>
          <Plus className="size-5" strokeWidth={1.75} aria-hidden />
          {t("faq.add")}
        </button>
      </div>
      <FormError error={error} />
      <Success>{done}</Success>
      {!items && !error && <p role="status">{t("pages.loading")}</p>}
      {items?.length === 0 && <p className="glass-panel p-6 sm:p-8">{t("faq.empty")}</p>}
      {!!items?.length && shown.length === 0 && <p className="glass-panel p-6 wrap-anywhere sm:p-8">{t("faq.noMatch", { query })}</p>}
      <ul className="grid grid-cols-1 gap-3">
        {shown.map(({ item, i }) => {
          const open = opened === item.id;
          const title = item.question;
          return (
            <li key={item.id} className="glass-panel grid grid-cols-1 gap-3 p-4 sm:p-5">
              <div className="flex items-start gap-3">
                <span className="grid min-w-8 shrink-0 place-items-center pt-1 text-lg font-semibold tabular-nums">{i + 1}</span>
                <div className={`grid min-w-0 flex-1 justify-items-start gap-2 ${item.is_active ? "" : "opacity-60"}`}>
                  <button
                    type="button"
                    aria-expanded={open}
                    onClick={() => setOpened(open ? null : item.id)}
                    className="flex w-full items-start gap-3 text-start text-lg leading-snug font-semibold"
                  >
                    <span lang={locale} dir={dir} className="min-w-0 flex-1 pt-1 wrap-anywhere">
                      {title}
                    </span>
                    <ChevronDown className={`mt-1.5 size-5 shrink-0 transition-transform duration-300 ${open ? "rotate-180" : ""}`} strokeWidth={1.75} aria-hidden />
                  </button>
                  <span className="badge">{t(`faq.category-${faqCategoryKey(item.category)}`)}</span>
                </div>
                {item.image_url && <img src={item.image_url} alt="" loading="lazy" className="size-14 shrink-0 rounded-xl object-cover" />}
              </div>
              {open && (
                <div lang={locale} dir={dir} className="grid gap-4 border-t border-zinc-900/10 pt-4 dark:border-white/10">
                  <SafeHtml html={item.html} />
                  {item.image_url && <img src={item.image_url} alt="" className="max-h-72 max-w-full rounded-2xl object-contain" />}
                </div>
              )}
              <div className="flex flex-wrap items-center gap-2">
                <button type="button" className="btn-quiet size-11 p-0" aria-label={t("banners.moveUp", { title })} disabled={busy || i === 0} onClick={() => move(i, i - 1)}>
                  <ArrowUp className="size-5" strokeWidth={1.75} aria-hidden />
                </button>
                <button
                  type="button"
                  className="btn-quiet size-11 p-0"
                  aria-label={t("banners.moveDown", { title })}
                  disabled={busy || i === (items?.length ?? 0) - 1}
                  onClick={() => move(i, i + 1)}
                >
                  <ArrowDown className="size-5" strokeWidth={1.75} aria-hidden />
                </button>
                <button type="button" className="btn-quiet" aria-label={t("common.editItem", { name: title })} onClick={() => setEditing(item)}>
                  {t("common.edit")}
                </button>
                <button type="button" className="btn-quiet text-danger dark:text-danger-soft" aria-label={t("common.deleteItem", { name: title })} onClick={() => setDeleting(item)}>
                  {t("common.delete")}
                </button>
                <span className="ms-auto flex items-center gap-2 text-sm font-semibold">
                  <span aria-hidden>{t(item.is_active ? "faq.active" : "faq.inactive")}</span>
                  <Toggle
                    label={t("faq.show", { title })}
                    on={item.is_active}
                    disabled={busy}
                    onClick={() => void act(() => api(`${PATH}/${item.id}`, { method: "PATCH", body: { is_active: !item.is_active } }))}
                  />
                </span>
              </div>
            </li>
          );
        })}
      </ul>
      <Link href="/info/faqs" className="btn-quiet justify-self-start px-6">
        {t("pages.view")}
      </Link>
      {editing && (
        <FaqForm
          item={editing === "new" ? undefined : editing}
          locale={locale}
          onClose={() => setEditing(null)}
          onSaved={() => {
            setEditing(null);
            setSearch("");
            setDone(t("pages.saved"));
            void run();
          }}
        />
      )}
      {deleting && (
        <Modal title={t("faq.deleteTitle")} onClose={() => setDeleting(null)}>
          <p className="wrap-anywhere">{t("faq.deleteNote", { title: deleting.question })}</p>
          <div className="flex flex-wrap justify-end gap-2">
            <button type="button" className="btn-quiet px-6 py-3" onClick={() => setDeleting(null)}>
              {t("common.cancel")}
            </button>
            <button
              type="button"
              className="btn-danger"
              onClick={() => {
                setDeleting(null);
                void act(() => api(`${PATH}/${deleting.id}`, { method: "DELETE" }));
              }}
            >
              {t("common.delete")}
            </button>
          </div>
        </Modal>
      )}
    </section>
  );
}

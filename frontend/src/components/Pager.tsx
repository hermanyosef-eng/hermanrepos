"use client";

import { useTranslations } from "next-intl";

/** Tombol pindah halaman untuk daftar yang dibagi per halaman. Tidak tampil kalau semuanya muat di satu halaman. */
export function Pager({ page, total, size, onPage }: { page: number; total: number; size: number; onPage: (page: number) => void }) {
  const t = useTranslations("pager");
  const pages = Math.ceil(total / size);
  if (pages <= 1) return null;
  return (
    <nav aria-label={t("label")} className="flex flex-wrap items-center gap-3">
      <button type="button" className="btn-quiet min-h-11" disabled={page <= 1} onClick={() => onPage(page - 1)}>
        {t("previous")}
      </button>
      <span className="tabular-nums">{t("of", { page, pages })}</span>
      <button type="button" className="btn-quiet min-h-11" disabled={page >= pages} onClick={() => onPage(page + 1)}>
        {t("next")}
      </button>
    </nav>
  );
}

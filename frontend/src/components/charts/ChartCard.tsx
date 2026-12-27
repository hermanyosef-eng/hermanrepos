"use client";

import dynamic from "next/dynamic";
import { useTranslations } from "next-intl";
import { TABLE } from "@/app/owner/dashboard/Stats";

/** Recharts hanya diunduh di halaman yang menampilkan grafik. */
const Plot = dynamic(() => import("./plots"), { ssr: false, loading: () => <div className="h-60" /> });

export interface ChartProps {
  /** line = area tanpa isian, untuk garis yang saling menimpa. bars = batang mendatar, counts = batang tegak berisi jumlah. */
  kind: "area" | "line" | "columns" | "counts" | "bars";
  rows: readonly {
    label: string;
    /** Nama lengkap untuk tooltip dan tabel. */
    title?: string;
    note?: string;
    /** null = tidak ada data; garisnya terputus. */
    values: Record<string, number | null>;
  }[];
  series: readonly { key: string; label: string; color: string }[];
  format: (n: number) => string;
  /** Format angka di sumbu, kalau perlu lebih pendek. */
  axis?: (n: number) => string;
}

interface Props extends ChartProps {
  title: string;
  note: string;
  /** Judul kolom pertama di tabel. */
  by: string;
  empty: string;
  className?: string;
}

/** Angka di tooltip dan tabel. */
export const show = (value: number | null, format: ChartProps["format"]) => (value === null ? "–" : format(value));

/** Satu grafik dengan judul, legenda, dan tabel angkanya. */
export function ChartCard({ title, note, by, empty, className = "", ...chart }: Props) {
  const t = useTranslations("analytics");
  const { rows, series, format } = chart;
  const blank = rows.every((r) => series.every((s) => !r.values[s.key]));
  return (
    <section aria-label={title} className={`glass-panel grid min-w-0 content-start gap-4 p-6 sm:p-8 ${className}`}>
      <div>
        <h2>{title}</h2>
        <p className="text-sm text-zinc-600 dark:text-zinc-300">{note}</p>
      </div>
      {blank ? (
        <p>{empty}</p>
      ) : (
        <>
          {series.length > 1 && (
            <ul className="flex flex-wrap gap-x-5 gap-y-1 text-sm">
              {series.map((s) => (
                <li key={s.key} className="flex items-center gap-2">
                  <span className="size-2.5 rounded-full" style={{ background: s.color }} aria-hidden />
                  {s.label}
                </li>
              ))}
            </ul>
          )}
          <Plot {...chart} />
          <details>
            <summary className="inline-flex min-h-11 cursor-pointer items-center rounded-full text-sm font-semibold underline underline-offset-4">{t("showTable")}</summary>
            <div className="overflow-x-auto">
              <table className={`${TABLE} text-sm`}>
                <thead>
                  <tr>
                    <th scope="col">{by}</th>
                    {series.map((s) => (
                      <th key={s.key} scope="col" className="text-end">
                        {s.label}
                      </th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {rows.map((r, i) => (
                    <tr key={i}>
                      <td>
                        {r.title ?? r.label}
                        {r.note && <span className="block text-zinc-600 dark:text-zinc-300">{r.note}</span>}
                      </td>
                      {series.map((s) => (
                        <td key={s.key} className="text-end tabular-nums">
                          {show(r.values[s.key], format)}
                        </td>
                      ))}
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </details>
        </>
      )}
    </section>
  );
}

/** Pilihan mata uang. Hanya tampil kalau ada lebih dari satu, karena angkanya tidak pernah dijumlahkan lintas mata uang. */
export function CurrencyTabs<C extends string>({ list, value, onChange }: { list: C[]; value: C; onChange: (c: C) => void }) {
  const t = useTranslations("analytics");
  if (list.length < 2) return null;
  return (
    <div role="group" aria-label={t("currency")} className="flex flex-wrap gap-2">
      {list.map((c) => (
        <button
          key={c}
          type="button"
          aria-pressed={c === value}
          onClick={() => onChange(c)}
          className="glass-pill min-h-11 px-4 py-2 font-semibold transition-all duration-300 active:scale-[0.98] aria-pressed:bg-brand aria-pressed:text-on-brand"
        >
          {c}
        </button>
      ))}
    </div>
  );
}

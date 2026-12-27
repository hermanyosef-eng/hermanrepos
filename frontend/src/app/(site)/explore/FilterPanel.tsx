import { LayoutGrid, Star } from "lucide-react";
import { useTranslations } from "next-intl";
import { useId, type ChangeEvent } from "react";
import { Pills } from "@/components/Pills";
import { DURATIONS, MAX_CAPACITY, RATINGS, type Filters } from "@/lib/exploreFilters";
import { useFormat } from "@/lib/format";
import { SYMBOL, type Currency } from "@/lib/money";
import { PriceInput } from "./PriceInput";

export function FilterPanel({ filters, currency, onChange }: { filters: Filters; currency: Currency; onChange: (patch: Partial<Filters>) => void }) {
  const t = useTranslations();
  const f = useFormat();
  const warning = useId();
  const { min_duration, min_capacity, min_rating, min_price, max_price } = filters;
  const swapped = max_price > 0 && max_price < min_price;
  const symbol = SYMBOL[currency];
  const any = t("explore.any");
  return (
    <div className="glass-panel grid gap-x-6 gap-y-5 p-5 sm:grid-cols-2 lg:grid-cols-4">
      {/* Jarak bawah bawaan Pills untuk bayangannya sudah ditutup jarak grid. */}
      <div className="-mb-4 min-w-0 sm:col-span-2">
        <p className="field-label">{t("explore.minDuration")}</p>
        <Pills
          label={t("explore.minDuration")}
          items={[{ value: "0", label: any, icon: LayoutGrid }, ...DURATIONS.map((d) => ({ value: String(d), label: t("explore.durationHours", { value: f.number(d), plus: d < 4 ? "" : "+" }) }))]}
          value={String(min_duration)}
          onChange={(d) => onChange({ min_duration: Number(d) })}
        />
      </div>
      <div className="-mb-4 min-w-0 sm:col-span-2">
        <p className="field-label">{t("explore.minRating")}</p>
        <Pills
          label={t("explore.minRating")}
          items={[{ value: "0", label: t("common.all"), icon: LayoutGrid }, ...RATINGS.map((r) => ({ value: String(r), label: r < 5 ? `${f.number(r)}+` : f.number(r), icon: Star, iconAfter: true, text: "fill-amber-400 text-amber-500" }))]}
          value={String(min_rating)}
          onChange={(r) => onChange({ min_rating: Number(r) })}
        />
      </div>
      <Capacity label={t("explore.minCapacity")} value={min_capacity} any={any} text={min_capacity ? t("common.people", { count: min_capacity }) : any} onChange={(n) => onChange({ min_capacity: n })} />
      <PriceInput symbol={symbol} label={t("explore.minPrice", { currency: symbol })} value={min_price} placeholder={any} onChange={(n) => onChange({ min_price: n })} />
      <PriceInput
        symbol={symbol}
        label={t("explore.maxPrice", { currency: symbol })}
        value={max_price}
        placeholder={any}
        warningId={swapped ? warning : undefined}
        onChange={(n) => onChange({ max_price: n })}
      />
      {swapped && (
        <p id={warning} role="alert" className="text-sm text-rose-700 sm:col-span-full dark:text-rose-300">
          {t("explore.priceOrder")}
        </p>
      )}
    </div>
  );
}

/** Angka dan slider menulis ke nilai yang sama, jadi keduanya selalu sejalan. Nol berarti bebas. */
function Capacity(p: { label: string; value: number; any: string; text: string; onChange: (n: number) => void }) {
  const change = (e: ChangeEvent<HTMLInputElement>) => p.onChange(Math.min(Math.max(Math.trunc(Number(e.target.value)) || 0, 0), MAX_CAPACITY));
  return (
    <div className="grid content-start gap-1.5 sm:col-span-2">
      <span className="field-label">{p.label}</span>
      <div className="flex min-h-11 items-center gap-4">
        <input
          type="number"
          inputMode="numeric"
          min={0}
          max={MAX_CAPACITY}
          value={p.value || ""}
          placeholder={p.any}
          aria-label={p.label}
          onChange={change}
          className="min-h-11 w-24 shrink-0 rounded-2xl bg-black/[0.04] px-4 font-semibold outline-none transition-all duration-300 placeholder:font-normal placeholder:text-zinc-500 focus:ring-2 focus:ring-brand dark:bg-white/[0.07] dark:placeholder:text-zinc-400"
        />
        <input
          type="range"
          min={0}
          max={MAX_CAPACITY}
          value={p.value}
          aria-label={p.label}
          aria-valuetext={p.text}
          onChange={change}
          className="h-6 w-full min-w-0 cursor-pointer accent-brand"
        />
      </div>
    </div>
  );
}

import { LayoutGrid, Star } from "lucide-react";
import { useTranslations } from "next-intl";
import { useId } from "react";
import { Pills } from "@/components/Pills";
import { MAX_CAPACITY, MAX_DURATION, RATINGS, type Filters } from "@/lib/exploreFilters";
import { useFormat } from "@/lib/format";
import { SYMBOL, type Currency } from "@/lib/money";
import { PriceInput } from "./PriceInput";

export function FilterPanel({ filters, currency, onChange }: { filters: Filters; currency: Currency; onChange: (patch: Partial<Filters>) => void }) {
  const t = useTranslations();
  const f = useFormat();
  const warning = useId();
  const { min_duration, min_capacity, min_rating, min_price, max_price } = filters;
  const swapped = max_price > 0 && max_price < min_price;
  const atLeast = (value: string) => t("explore.atLeast", { value });
  const symbol = SYMBOL[currency];
  const any = t("explore.any");
  return (
    <div className="glass-panel grid gap-x-6 gap-y-5 p-5 sm:grid-cols-2 lg:grid-cols-4">
      <Slider
        label={t("explore.minDuration")}
        value={min_duration}
        max={MAX_DURATION}
        text={min_duration ? atLeast(t("common.hours", { count: min_duration })) : any}
        onChange={(n) => onChange({ min_duration: n })}
      />
      <Slider
        label={t("explore.minCapacity")}
        value={min_capacity}
        max={MAX_CAPACITY}
        text={min_capacity ? atLeast(t("common.people", { count: min_capacity })) : any}
        onChange={(n) => onChange({ min_capacity: n })}
      />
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
      {/* Jarak bawah bawaan Pills untuk bayangannya sudah ditutup padding panel. */}
      <div className="-mb-4 min-w-0 sm:col-span-full">
        <p className="field-label">{t("explore.minRating")}</p>
        <Pills
          label={t("explore.minRating")}
          items={[{ value: "0", label: t("common.all"), icon: LayoutGrid }, ...RATINGS.map((r) => ({ value: String(r), label: r < 5 ? `${f.number(r)}+` : f.number(r), icon: Star, iconAfter: true, text: "fill-amber-400 text-amber-500" }))]}
          value={String(min_rating)}
          onChange={(r) => onChange({ min_rating: Number(r) })}
        />
      </div>
    </div>
  );
}

function Slider(p: { label: string; value: number; max: number; text: string; onChange: (n: number) => void }) {
  return (
    <label className="grid content-start gap-1.5">
      <span className="field-label">{p.label}</span>
      <span aria-hidden className="font-semibold">
        {p.text}
      </span>
      <input
        type="range"
        min={0}
        max={p.max}
        value={p.value}
        aria-label={p.label}
        aria-valuetext={p.text}
        onChange={(e) => p.onChange(Number(e.target.value))}
        className="h-6 w-full cursor-pointer accent-brand"
      />
    </label>
  );
}

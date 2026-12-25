import { useTranslations } from "next-intl";
import { useId } from "react";
import { MAX_CAPACITY, MAX_DURATION, type Filters } from "@/lib/exploreFilters";
import { SYMBOL, type Currency } from "@/lib/money";
import { PriceInput } from "./PriceInput";

export function FilterPanel({ filters, currency, onChange }: { filters: Filters; currency: Currency; onChange: (patch: Partial<Filters>) => void }) {
  const t = useTranslations();
  const warning = useId();
  const { min_duration, min_capacity, min_price, max_price } = filters;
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

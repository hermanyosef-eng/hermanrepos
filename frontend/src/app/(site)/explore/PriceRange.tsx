import { useTranslations } from "next-intl";
import { useId } from "react";
import type { Filters } from "@/lib/exploreFilters";
import { useFormat } from "@/lib/format";
import { SYMBOL, type Currency } from "@/lib/money";
import { PriceInput } from "./PriceInput";
import { RangeSlider } from "./RangeSlider";

/** Batas atas slider dan jarak geserannya, per jam. Harga yang lebih tinggi tetap tampil kalau batas atasnya tidak diisi. */
const SCALE: Record<Currency, { max: number; step: number }> = {
  IDR: { max: 2_000_000, step: 25_000 },
  AUD: { max: 500, step: 5 },
  JPY: { max: 50_000, step: 500 },
};

/** Harga terendah dan tertinggi lewat angka atau slider. Keduanya menulis ke filter yang sama; nol berarti tidak disaring. */
export function PriceRange({ min, max, currency, onChange }: { min: number; max: number; currency: Currency; onChange: (patch: Partial<Filters>) => void }) {
  const t = useTranslations("explore");
  const f = useFormat();
  const warning = useId();
  const symbol = SYMBOL[currency];
  const scale = SCALE[currency];
  const any = t("any");
  const swapped = max > 0 && max < min;
  const low = t("minPrice", { currency: symbol });
  const high = t("maxPrice", { currency: symbol });
  const text = (n: number) => (n ? f.money(n, currency) : any);
  const setMax = (n: number) => onChange({ max_price: n >= scale.max ? 0 : n });

  // Angka yang diketik baru dirapikan setelah selesai: "500000" diawali 5, yang sesaat lebih kecil dari harga terendah.
  const commitMin = () => swapped && onChange({ min_price: max });
  const commitMax = () => {
    if (swapped) setMax(min);
    else if (max >= scale.max) onChange({ max_price: 0 });
  };
  return (
    <div className="grid grid-cols-2 content-start gap-x-4 sm:col-span-full lg:grid-cols-4 lg:gap-x-6">
      <PriceInput symbol={symbol} label={low} value={min} placeholder={any} onChange={(n) => onChange({ min_price: n })} onCommit={commitMin} />
      <PriceInput symbol={symbol} label={high} value={max} placeholder={any} warningId={swapped ? warning : undefined} onChange={(n) => onChange({ max_price: n })} onCommit={commitMax} />
      <div className="col-span-2 self-end">
        <RangeSlider
          max={scale.max}
          step={scale.step}
          thumbs={[
            { label: low, value: min, text: text(min), onChange: (n) => onChange({ min_price: max ? Math.min(n, max) : n }) },
            { label: high, value: max || scale.max, text: text(max), onChange: (n) => setMax(Math.max(n, min)) },
          ]}
        />
      </div>
      {swapped && (
        <p id={warning} role="alert" className="col-span-full text-sm text-rose-700 dark:text-rose-300">
          {t("priceOrder")}
        </p>
      )}
    </div>
  );
}

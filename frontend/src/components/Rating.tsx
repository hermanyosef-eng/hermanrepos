import { Star } from "lucide-react";
import { useTranslations } from "next-intl";
import { useFormat } from "@/lib/format";

/** Rata-rata rating dan jumlah ulasan, misalnya bintang 4,8 (12). Kosong kalau belum ada ulasan. */
export function Rating({ value, count, className = "" }: { value: number; count: number; className?: string }) {
  const t = useTranslations("reviews");
  const f = useFormat();
  if (count === 0) return null;
  return (
    <span className={`inline-flex items-center gap-1 font-semibold whitespace-nowrap tabular-nums ${className}`}>
      <Star className="size-4 shrink-0 fill-amber-400 text-amber-500" strokeWidth={1.5} aria-hidden />
      <span aria-hidden>
        {f.rating(value)} ({f.number(count)})
      </span>
      <span className="sr-only">{t("average", { rating: f.rating(value), count })}</span>
    </span>
  );
}

/** Bintang satu ulasan. */
export function Stars({ rating }: { rating: number }) {
  const t = useTranslations("reviews");
  return (
    <span role="img" aria-label={t("stars", { count: rating })} className="inline-flex gap-0.5">
      {[1, 2, 3, 4, 5].map((n) => (
        <Star key={n} className={`size-4.5 ${n <= rating ? "fill-amber-400 text-amber-500" : "text-zinc-400 dark:text-zinc-600"}`} strokeWidth={1.5} aria-hidden />
      ))}
    </span>
  );
}

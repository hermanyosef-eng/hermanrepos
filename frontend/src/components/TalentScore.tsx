import { Award, Star, Trophy } from "lucide-react";
import { useTranslations } from "next-intl";
import type { TalentCardData } from "@/lib/talent";

/** Badge Top Talent (20% poin tertinggi), rating rata-rata, jumlah ulasan, dan poin. */
export function TalentScore({ talent }: { talent: Pick<TalentCardData, "is_top" | "is_certified" | "points" | "review_count" | "rating"> }) {
  const t = useTranslations("talent");
  return (
    <span className="flex flex-wrap items-center gap-2 text-sm">
      {talent.is_top && (
        <span className="inline-flex items-center gap-1 rounded-full bg-amber-400/25 px-2.5 py-0.5 font-semibold text-amber-900 dark:text-amber-200">
          <Trophy className="size-4" strokeWidth={2} aria-hidden />
          {t("top")}
        </span>
      )}
      {talent.is_certified && (
        <span className="inline-flex items-center gap-1 rounded-full bg-emerald-500/20 px-2.5 py-0.5 font-semibold text-emerald-900 dark:text-emerald-200">
          <Award className="size-4" strokeWidth={2} aria-hidden />
          {t("certified")}
        </span>
      )}
      {talent.review_count > 0 ? (
        <span className="inline-flex items-center gap-1 tabular-nums">
          <Star className="size-4 fill-amber-400 text-amber-500" strokeWidth={1.5} aria-hidden />
          {t("score", { rating: talent.rating.toFixed(1), count: talent.review_count, points: talent.points })}
        </span>
      ) : (
        <span className="text-zinc-600 dark:text-zinc-400">{t("noReviews")}</span>
      )}
    </span>
  );
}

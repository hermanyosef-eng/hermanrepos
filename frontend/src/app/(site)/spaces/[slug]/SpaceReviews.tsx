"use client";

import { BadgeCheck } from "lucide-react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Rating } from "@/components/Rating";
import { ReviewItem } from "@/components/ReviewItem";
import type { Space } from "@/lib/types";
import { useReviews } from "@/lib/useReviews";

/** Ulasan dari customer yang bookingnya sudah selesai. */
export function SpaceReviews({ space }: { space: Pick<Space, "id" | "avg_rating" | "review_count" | "owner"> }) {
  const t = useTranslations("reviews");
  const { reviews, more, error, busy, loadMore } = useReviews(`/spaces/${space.id}/reviews`);
  return (
    <section id="reviews" aria-labelledby="reviews-title" className="glass-panel mt-4 grid scroll-mt-28 grid-cols-1 gap-5 p-6 sm:p-8">
      <div>
        <div className="flex flex-wrap items-center justify-between gap-3">
          <h2 id="reviews-title" className="flex items-center gap-2">
            <BadgeCheck className="size-6 shrink-0 text-brand" strokeWidth={1.75} aria-hidden />
            {t("title")}
          </h2>
          <Rating value={space.avg_rating} count={space.review_count} className="text-lg" />
        </div>
        <p className="text-zinc-600 dark:text-zinc-300">{t("note")}</p>
      </div>
      <FormError error={error} />
      {!reviews && !error && <p role="status">{t("loading")}</p>}
      {reviews?.length === 0 && <p>{t("empty")}</p>}
      {reviews && reviews.length > 0 && (
        <ul className="grid grid-cols-1 divide-y divide-zinc-900/10 dark:divide-white/10">
          {reviews.map((r) => (
            <li key={r.id} className="py-5 first:pt-0 last:pb-0">
              <ReviewItem review={r} host={space.owner?.name} />
            </li>
          ))}
        </ul>
      )}
      {more && (
        <button type="button" className="btn-quiet min-h-11 justify-self-start" disabled={busy} onClick={loadMore}>
          {t("more")}
        </button>
      )}
    </section>
  );
}

"use client";

import { Star } from "lucide-react";
import { useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { MediaPicker } from "@/components/MediaPicker";
import { Modal } from "@/components/Modal";
import { api } from "@/lib/api";
import type { MyBooking } from "@/lib/types";
import { checkReviewPhoto } from "@/lib/upload";
import { useSubmit } from "@/lib/useSubmit";
import { useUploads } from "@/lib/useUploads";

/** Batas yang sama ada di models/review.go. */
const MAX_PHOTOS = 3;
const MAX_COMMENT = 2000;

export function ReviewModal({ booking: b, onClose, onDone }: { booking: MyBooking; onClose: () => void; onDone: (message: string) => void }) {
  const t = useTranslations("reviews");
  const common = useTranslations("common");
  const [rating, setRating] = useState(0);
  const [hover, setHover] = useState(0);
  const [comment, setComment] = useState("");
  const photos = useUploads<{ image_url: string }>(`/bookings/${b.id}/review/photos`, { check: checkReviewPhoto });
  const { error, busy, run } = useSubmit(onDone);
  const shown = hover || rating;

  const submit = () =>
    void run(async () => {
      await api(`/spaces/${b.space_id}/reviews`, {
        method: "POST",
        body: { booking_id: b.id, rating, comment: comment.trim(), photo_urls: photos.results.map((p) => p.image_url) },
      });
      return t("done", { space: b.space_title });
    });

  return (
    <Modal title={t("write", { space: b.space_title })} onClose={onClose}>
      <form
        className="grid grid-cols-1 gap-5"
        onSubmit={(e) => {
          e.preventDefault();
          submit();
        }}
      >
        <fieldset>
          <legend className="font-semibold">{t("rating")}</legend>
          <div className="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1">
            <div className="-ms-2 flex" onPointerLeave={() => setHover(0)}>
              {[1, 2, 3, 4, 5].map((n) => (
                <label
                  key={n}
                  onPointerEnter={(e) => e.pointerType === "mouse" && setHover(n)}
                  className="grid size-12 cursor-pointer place-items-center rounded-full transition-transform duration-300 active:scale-[0.92] has-focus-visible:outline-3"
                >
                  <input type="radio" name="rating" value={n} required checked={rating === n} onChange={() => setRating(n)} aria-label={t("stars", { count: n })} className="sr-only" />
                  <Star
                    className={`size-8 transition-colors duration-200 ${n <= shown ? "fill-amber-400 text-amber-500" : "text-zinc-400 dark:text-zinc-500"}`}
                    strokeWidth={1.5}
                    aria-hidden
                  />
                </label>
              ))}
            </div>
            <p aria-hidden className="font-semibold">
              {shown > 0 && t(`rating${shown as 1 | 2 | 3 | 4 | 5}`)}
            </p>
          </div>
        </fieldset>
        <label className="field">
          {t("comment")}
          <textarea
            required
            rows={4}
            dir="auto"
            maxLength={MAX_COMMENT}
            value={comment}
            onChange={(e) => setComment(e.target.value)}
            placeholder={t("commentPlaceholder")}
            className="glass-input"
          />
        </label>
        <MediaPicker label={t("photos")} hint={t("photosHint", { max: MAX_PHOTOS })} accept="image/jpeg,image/png,image/webp" multiple max={MAX_PHOTOS} uploads={photos} />
        <FormError error={error} />
        <div className="flex flex-wrap gap-3">
          <button className="btn" disabled={busy || photos.busy || photos.failed > 0 || rating === 0 || !comment.trim()}>
            {t(photos.busy ? "waitPhotos" : "send")}
          </button>
          <button type="button" className="btn-quiet px-6" onClick={onClose}>
            {common("cancel")}
          </button>
        </div>
        {photos.failed > 0 && <p className="text-sm">{t("photoFailed")}</p>}
      </form>
    </Modal>
  );
}

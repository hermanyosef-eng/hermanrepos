"use client";

import { useState, type ReactNode } from "react";
import { useTranslations } from "next-intl";
import { useFormat } from "@/lib/format";
import type { Review } from "@/lib/types";
import { ImageLightbox } from "./ImageLightbox";
import { Stars } from "./Rating";

/** Satu ulasan beserta foto dan balasan pemilik space. host adalah nama toko pembalasnya. children adalah aksi di bawahnya. */
export function ReviewItem({ review: r, host, title, children }: { review: Review; host?: string; title?: ReactNode; children?: ReactNode }) {
  const t = useTranslations("reviews");
  const f = useFormat();
  const [open, setOpen] = useState<number | null>(null);
  const name = r.reviewer_name || t("someone");
  return (
    <article className="grid grid-cols-1 gap-3">
      <header className="grid gap-1">
        <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1">
          <h3 dir="auto" className="min-w-0 font-semibold wrap-anywhere">
            {name}
          </h3>
          <Stars rating={r.rating} />
        </div>
        <p className="flex flex-wrap gap-x-3 text-sm text-zinc-600 dark:text-zinc-300">
          <time dateTime={r.created_at}>{f.articleDate(r.created_at)}</time>
          {title}
          {r.room_name && <span dir="auto">{r.room_name}</span>}
        </p>
      </header>
      <p dir="auto" className="max-w-prose whitespace-pre-line wrap-anywhere">
        {r.comment}
      </p>
      {r.photo_urls.length > 0 && (
        <ul className="flex flex-wrap gap-2">
          {r.photo_urls.map((url, i) => (
            <li key={url}>
              <button
                type="button"
                aria-label={t("openPhoto", { number: i + 1, name })}
                onClick={() => setOpen(i)}
                className="block size-24 overflow-hidden rounded-2xl transition-all duration-300 active:scale-[0.98] sm:size-28"
              >
                <img src={url} alt="" loading="lazy" className="size-full object-cover" />
              </button>
            </li>
          ))}
        </ul>
      )}
      {r.owner_reply && (
        <div className="grid gap-1 rounded-2xl bg-zinc-900/[0.05] p-4 dark:bg-white/10">
          <p className="flex flex-wrap items-baseline justify-between gap-x-4">
            <span className="font-semibold">{host ? t("replyFrom", { name: host }) : t("ownerReply")}</span>
            {r.owner_replied_at && (
              <time dateTime={r.owner_replied_at} className="text-sm text-zinc-600 dark:text-zinc-300">
                {f.articleDate(r.owner_replied_at)}
              </time>
            )}
          </p>
          <p dir="auto" className="max-w-prose whitespace-pre-line wrap-anywhere">
            {r.owner_reply}
          </p>
        </div>
      )}
      {children}
      {open !== null && <ImageLightbox src={r.photo_urls[open]} alt={t("photoAlt", { number: open + 1, name })} onClose={() => setOpen(null)} />}
    </article>
  );
}

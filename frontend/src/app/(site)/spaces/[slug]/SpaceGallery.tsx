"use client";

import { useState, type UIEvent } from "react";
import { useTranslations } from "next-intl";
import type { Space } from "@/lib/types";

// Di ponsel setiap media selebar layar dan digeser; mulai sm menjadi video besar dengan kisi foto di bawahnya.
const SLIDE = "w-full shrink-0 snap-center overflow-hidden rounded-[24px] max-sm:aspect-[4/3] sm:w-auto";

/** Video dan foto space. Satu markup untuk ponsel dan desktop, jadi tidak ada media yang dimuat dua kali. */
export function SpaceGallery({ space }: { space: Pick<Space, "title" | "media"> }) {
  const t = useTranslations("space");
  const [current, setCurrent] = useState(1);
  const video = space.media.find((m) => m.media_type === "VIDEO");
  const images = space.media.filter((m) => m.media_type === "IMAGE");
  const total = images.length + (video ? 1 : 0);
  // scrollLeft negatif di bahasa Arab.
  const onScroll = ({ currentTarget: el }: UIEvent<HTMLDivElement>) => setCurrent(Math.min(Math.round(Math.abs(el.scrollLeft) / el.clientWidth) + 1, total));
  return (
    <section aria-label={t("gallery")} className="relative">
      <div onScroll={onScroll} tabIndex={0} className="no-scrollbar flex snap-x snap-mandatory gap-3 overflow-x-auto rounded-[24px] sm:grid sm:grid-cols-6 sm:overflow-visible">
        {video && (
          <div className={`${SLIDE} sm:col-span-6 sm:aspect-video`}>
            <video src={video.url} poster={images[0]?.url} controls muted playsInline className="size-full bg-ink object-cover" />
          </div>
        )}
        {images.map((m, i) => (
          <div key={m.url} className={`${SLIDE} sm:h-40 ${i < 2 ? "sm:col-span-3" : "sm:col-span-2"}`}>
            <img
              src={m.url}
              alt={t("photoAlt", { number: i + 1, title: space.title })}
              loading="lazy"
              className="size-full object-cover transition-transform duration-500 hover:scale-[1.02] motion-reduce:transform-none"
            />
          </div>
        ))}
      </div>
      {total > 1 && (
        <p aria-hidden className="glass-pill pointer-events-none absolute end-3 top-3 px-3 py-1 text-sm font-semibold tabular-nums sm:hidden">
          <bdi>
            {current} / {total}
          </bdi>
        </p>
      )}
    </section>
  );
}

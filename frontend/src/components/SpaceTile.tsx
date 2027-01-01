"use client";

import Link from "next/link";
import { useRef } from "react";
import { useTranslations } from "next-intl";
import { categoryStyle } from "@/lib/categories";
import { useFormat } from "@/lib/format";
import { closureOf } from "@/lib/closure";
import type { Space } from "@/lib/types";
import { useCategoryName } from "@/lib/useCategoryName";
import { AddonKinds } from "./AddonKinds";
import { Rating } from "./Rating";

interface Props {
  space: Space;
  title?: string;
  /** Tile satu kolom: caption bertint kategori. Tanpa ini, teks di atas gradient dengan badge kategori. */
  small?: boolean;
  className?: string;
}

/** Kartu foto space dengan warna kategorinya. Video tour diputar saat hover atau fokus. */
export function SpaceTile({ space, title, small = false, className = "" }: Props) {
  const t = useTranslations();
  const f = useFormat();
  const categoryName = useCategoryName();
  const style = categoryStyle(space.category_slug);
  const price = t("common.perHour", { price: f.money(space.price_per_hour, space.currency) });
  const video = useRef<HTMLVideoElement>(null);
  // Label hanya kalau semua ruangannya sedang ditutup.
  const closures = (space.rooms ?? []).map((r) => closureOf(r, space.timezone));
  const closed = closures.length > 0 && closures.every((c) => c?.now) ? closures[0] : undefined;
  const image = space.media.find((m) => m.media_type === "IMAGE");
  const tour = space.media.find((m) => m.media_type === "VIDEO");

  const play = () => {
    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    video.current?.play().catch(() => {}); // Ditolak browser atau file hilang: foto tetap tampil.
  };
  const stop = () => {
    video.current?.pause();
    if (video.current) video.current.currentTime = 0;
  };

  return (
    <Link
      href={`/spaces/${space.slug}`}
      onPointerEnter={play}
      onPointerLeave={stop}
      onFocus={play}
      onBlur={stop}
      className={`group relative block min-h-44 overflow-hidden rounded-[24px] bg-zinc-200 shadow-[0_12px_40px_rgb(0_0_0/0.06)] transition-transform duration-300 active:scale-[0.98] dark:bg-zinc-800 ${className}`}
    >
      {image && (
        // URL media berasal dari provider (domain bebas), jadi tidak lewat optimizer next/image.
        // eslint-disable-next-line @next/next/no-img-element
        <img src={image.url} alt="" loading="lazy" className="absolute inset-0 size-full object-cover transition-transform duration-500 group-hover:scale-[1.02] motion-reduce:transform-none" />
      )}
      {tour && (
        <video
          ref={video}
          src={tour.url}
          muted
          loop
          playsInline
          preload="none"
          aria-hidden
          className="absolute inset-0 size-full object-cover opacity-0 transition-opacity duration-300 group-hover:opacity-100 group-focus-visible:opacity-100 motion-reduce:hidden"
        />
      )}
      <span className="absolute start-3 top-3 z-10 flex max-w-[60%] flex-wrap gap-1.5">
        {closed && <span className="badge-shape bg-amber-200 text-amber-950">{t(`roomStatus.${closed.status}`)}</span>}
        <AddonKinds kinds={space.addon_kinds} />
      </span>
      {/* Lebih pekat dari glass-pill biasa, supaya terbaca di atas foto terang maupun gelap. */}
      <span className="glass-pill absolute end-3 top-3 inline-flex bg-white/85 px-3 py-1 text-sm font-semibold backdrop-blur-md dark:bg-black/60">
        {space.review_count > 0 ? (
          <Rating value={space.avg_rating} count={space.review_count} />
        ) : (
          <>
            <span aria-hidden>{t("reviews.new")}</span>
            <span className="sr-only">{t("reviews.empty")}</span>
          </>
        )}
      </span>
      {small ? (
        <span className={`absolute inset-x-2.5 bottom-2.5 grid rounded-2xl border border-white/60 px-3.5 py-2.5 backdrop-blur-xl backdrop-saturate-150 dark:border-white/10 ${style.caption}`}>
          <span className="leading-tight font-semibold tracking-[-0.02em]">{title || space.title}</span>
          <span className={`text-sm font-semibold ${style.text}`}>{price}</span>
        </span>
      ) : (
        <>
          <span className="absolute inset-x-0 bottom-0 h-4/5 bg-linear-to-t from-black/85 via-black/55 to-transparent" />
          <span className="@container absolute inset-x-4 bottom-4 grid justify-items-start gap-2 text-white">
            <span className={`badge-shape ${style.solid}`}>{categoryName(space.category_slug, space.category_name)}</span>
            <span className="flex w-full flex-col justify-between gap-x-3 @min-[15rem]:flex-row @min-[15rem]:items-baseline">
              <span className="text-lg leading-tight font-semibold tracking-[-0.02em]">{title || space.title}</span>
              <span className="font-semibold whitespace-nowrap">{price}</span>
            </span>
          </span>
        </>
      )}
    </Link>
  );
}

"use client";

import { CalendarDays } from "lucide-react";
import Link from "next/link";
import { useEffect, useRef, useState } from "react";
import { useTranslations } from "next-intl";
import type { AddonCategory } from "@/lib/types";
import { AddonKinds } from "./AddonKinds";
import { Rating } from "./Rating";

export interface Tile {
  href: string;
  /** Label jenis: Space, Talent, atau Event. */
  kind: string;
  images: string[];
  title: string;
  subtitle: string;
  price?: string;
  rating?: { value: number; count: number };
  addons?: AddonCategory[];
  /** Poster untuk tile tanpa foto (event). */
  date?: { day: string; month: string };
  /** Label "tutup" untuk space. */
  notice?: string;
}

/** Foto yang sedang tampil, maju sendiri. Jeda tiap tile berbeda supaya tidak berganti serentak. */
function useRotation(count: number, order: number) {
  const [index, setIndex] = useState(0);
  const paused = useRef(false);
  useEffect(() => {
    if (count < 2 || window.matchMedia?.("(prefers-reduced-motion: reduce)")?.matches) return;
    let timer = 0;
    const tick = () => {
      if (!paused.current && !document.hidden) setIndex((i) => (i + 1) % count);
      timer = window.setTimeout(tick, 5000 + order * 900);
    };
    timer = window.setTimeout(tick, 4000 + order * 1300);
    return () => window.clearTimeout(timer);
  }, [count, order]);
  return { index, paused };
}

const CHIP = "rounded-full bg-black/40 px-2.5 py-1 text-xs font-semibold text-white backdrop-blur-md";

/** Tile mozaik. Hanya yang "live" yang fotonya berganti dan membesar pelan; berhenti saat disentuh atau disorot. */
export function LiveTile({ tile, live, className = "" }: { tile: Tile; /** Urutan di antara tile yang bergerak; undefined berarti diam. */ live?: number; className?: string }) {
  const t = useTranslations("reviews");
  const moving = live !== undefined;
  const { index, paused } = useRotation(moving ? tile.images.length : 1, live ?? 0);
  // Foto berikutnya baru diunduh menjelang gilirannya.
  const [reached, setReached] = useState(1);
  if (index + 1 > reached) setReached(index + 1);
  const pause = (value: boolean) => () => {
    paused.current = value;
  };

  return (
    <Link
      href={tile.href}
      onPointerEnter={pause(true)}
      onPointerLeave={pause(false)}
      onTouchStart={pause(true)}
      onTouchEnd={pause(false)}
      onFocus={pause(true)}
      onBlur={pause(false)}
      className={`group @container relative block motion-safe:animate-[tilein_0.7s_ease-out] overflow-hidden rounded-2xl bg-zinc-800 ring-brand transition duration-300 hover:z-10 hover:scale-[1.01] hover:shadow-[0_12px_32px_rgb(0_0_0/0.18)] hover:ring-2 motion-reduce:transform-none ${className}`}
    >
      <span className="absolute inset-0 transition-transform duration-500 group-hover:scale-105 motion-reduce:transform-none">
        {tile.images.length === 0 && (
          <span className="absolute inset-0 grid content-center justify-items-center bg-linear-to-br from-purple-700 to-zinc-900 pb-12 text-white">
            {tile.date ? (
              <>
                <span className="text-6xl leading-none font-extrabold tracking-tight">{tile.date.day}</span>
                <span className="text-lg font-semibold tracking-widest uppercase">{tile.date.month}</span>
              </>
            ) : (
              <CalendarDays className="size-10" strokeWidth={1.5} aria-hidden />
            )}
          </span>
        )}
        {tile.images.slice(0, reached + 1).map((src, i) => (
          // URL media berasal dari pengguna (domain bebas), jadi tidak lewat optimizer next/image.
          // eslint-disable-next-line @next/next/no-img-element
          <img
            key={src}
            src={src}
            alt=""
            loading="lazy"
            className={`absolute inset-0 size-full object-cover transition-opacity duration-1000 ${i === index ? "opacity-100" : "opacity-0"} ${moving && i === index ? "motion-safe:animate-[kenburns_9s_ease-in-out_infinite_alternate] group-hover:[animation-play-state:paused]" : ""}`}
          />
        ))}
      </span>
      <span className="absolute inset-x-0 bottom-0 h-1/2 bg-linear-to-t from-black/80 via-black/40 to-transparent" />
      <span className="absolute start-3 top-3 flex max-w-[60%] flex-wrap gap-1.5">
        <span className={CHIP}>{tile.kind}</span>
        <AddonKinds kinds={tile.addons} />
        {tile.notice && <span className="rounded-full bg-amber-200 px-2.5 py-1 text-xs font-semibold text-amber-950">{tile.notice}</span>}
      </span>
      {tile.rating && (
        <span className={`absolute end-3 top-3 inline-flex ${CHIP}`}>
          {tile.rating.count > 0 ? (
            <Rating value={tile.rating.value} count={tile.rating.count} />
          ) : (
            <>
              <span aria-hidden>{t("new")}</span>
              <span className="sr-only">{t("empty")}</span>
            </>
          )}
        </span>
      )}
      <span className="absolute inset-x-3 bottom-3 flex flex-col gap-x-3 text-white @min-[17rem]:flex-row @min-[17rem]:items-end @min-[17rem]:justify-between">
        <span className="grid min-w-0">
          <span dir="auto" className="line-clamp-2 leading-tight font-semibold">
            {tile.title}
          </span>
          <span dir="auto" className="truncate text-xs text-white/80">
            {tile.subtitle}
          </span>
        </span>
        {tile.price && <span className="text-sm font-medium whitespace-nowrap">{tile.price}</span>}
      </span>
    </Link>
  );
}

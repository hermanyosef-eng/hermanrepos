"use client";

import { ChevronLeft, ChevronRight } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { useTranslations } from "next-intl";
import { closureOf } from "@/lib/closure";
import { useFormat } from "@/lib/format";
import type { Space } from "@/lib/types";
import { useCategoryName } from "@/lib/useCategoryName";
import { LiveTile, type Tile } from "./LiveTile";

const PHOTOS = 4;
const PAGE = 10;
const SLIDE_MS = 9000;

export interface MosaicSpace {
  space: Space;
  /** Judul pengganti dari sematan admin. */
  title?: string;
}

interface Props {
  spaces: MosaicSpace[];
  talents: Omit<Tile, "kind">[];
  events: Omit<Tile, "kind">[];
}

const BIG = "col-span-2 row-span-2";
// Bentuk tile tiap kelompok berisi 1-5, supaya setiap baris grid (2 kolom di ponsel, 4 di layar lebar) selalu penuh.
const LAYOUTS = [
  [BIG + " md:col-span-4"],
  [BIG, BIG],
  [BIG, "col-span-1 md:col-span-2", "col-span-1 md:col-span-2"],
  [BIG, "col-span-2", "col-span-1", "col-span-1"],
  [BIG, "col-span-1", "col-span-1", "col-span-1", "col-span-1"],
];

/** Kelas tiap tile; di layar lebar tile besar kelompok genap pindah ke kanan. */
function spans(count: number): string[] {
  const out: string[] = [];
  for (let block = 0; out.length < count; block++) {
    const layout = LAYOUTS[Math.min(count - out.length, LAYOUTS.length) - 1]!;
    out.push(...layout.map((c, i) => (i === 0 && block % 2 === 1 && layout.length === 5 ? `${c} md:col-start-3` : c)));
  }
  return out;
}

/** Mencampur ketiga jenis: space paling sering, diselingi talent dan event. */
function mix<T>(spaces: T[], talents: T[], events: T[]): T[] {
  const queues = [[...spaces], [...talents], [...events]];
  const out: T[] = [];
  while (queues.some((q) => q.length)) {
    for (const kind of [0, 1, 0, 2, 0, 1]) {
      const next = queues[kind]!.shift();
      if (next) out.push(next);
    }
  }
  return out;
}

const ARROW = "grid size-9 place-items-center rounded-full border border-zinc-200 bg-white text-zinc-900 transition hover:border-brand active:scale-95 dark:border-white/10 dark:bg-zinc-900 dark:text-white";

/** Satu mozaik Live Tile berisi space, talent, dan event. */
export function Mosaic({ spaces, talents, events }: Props) {
  const t = useTranslations();
  const f = useFormat();
  const categoryName = useCategoryName();
  const [offset, setOffset] = useState(0);
  // Mozaik diam selagi disorot, disentuh, atau difokus, supaya tile tidak pindah saat mau diklik.
  const paused = useRef(false);

  const spaceTiles: Tile[] = spaces.map(({ space, title }) => {
    // Label hanya kalau semua ruangannya sedang ditutup.
    const closures = (space.rooms ?? []).map((r) => closureOf(r, space.timezone));
    const closed = closures.length > 0 && closures.every((c) => c?.now) ? closures[0] : undefined;
    return {
      href: `/spaces/${space.slug}`,
      kind: t("landing.typeSpace"),
      images: space.media.filter((m) => m.media_type === "IMAGE").slice(0, PHOTOS).map((m) => m.url),
      title: title || space.title,
      subtitle: categoryName(space.category_slug, space.category_name),
      price: t("common.perHour", { price: f.money(space.price_per_hour, space.currency) }),
      rating: { value: space.avg_rating, count: space.review_count },
      addons: space.addon_kinds,
      notice: closed && t(`roomStatus.${closed.status}`),
    };
  });
  const items = mix(
    spaceTiles,
    talents.map((x) => ({ ...x, kind: t("landing.typeTalent") })),
    events.map((x) => ({ ...x, kind: t("landing.typeEvent") })),
  );
  const total = items.length;
  useEffect(() => {
    if (total <= PAGE || window.matchMedia?.("(prefers-reduced-motion: reduce)")?.matches) return;
    // offset ikut jadi dependensi, jadi hitungan mulai lagi setelah digeser manual.
    const timer = window.setInterval(() => {
      if (!paused.current && !document.hidden) setOffset((o) => (o + 5) % total);
    }, SLIDE_MS);
    return () => window.clearInterval(timer);
  }, [total, offset]);
  const hold = () => {
    paused.current = true;
  };
  const release = () => {
    paused.current = false;
  };

  if (total === 0) return null;

  const size = Math.min(items.length, PAGE);
  // Jendela geser yang memutar, jadi grid tetap penuh di posisi mana pun.
  const shown = Array.from({ length: size }, (_, i) => items[(offset + i) % items.length]!);
  const classes = spans(size);
  // Supaya tenang, hanya tiga tile berfoto banyak yang bergerak: yang pertama, tengah, dan terakhir.
  const many = shown.flatMap((tile, i) => (tile.images.length > 1 ? [i] : []));
  const live = [...new Set([many[0], many[Math.floor(many.length / 2)], many.at(-1)])];
  const move = (step: 1 | -1) => setOffset((o) => (o + step * 5 + items.length) % items.length);

  return (
    <section aria-labelledby="showcase" className="grid min-w-0 grid-cols-1 gap-4">
      <div className="flex items-center justify-between gap-3">
        <h2 id="showcase" className="text-2xl">
          {t("landing.showcase")}
        </h2>
          {items.length > size && (
            <span className="flex shrink-0 gap-2">
              <button type="button" aria-label={t("landing.previous")} onClick={() => move(-1)} className={ARROW}>
                <ChevronLeft className="size-4 rtl:rotate-180" strokeWidth={1.75} aria-hidden />
              </button>
              <button type="button" aria-label={t("landing.next")} onClick={() => move(1)} className={ARROW}>
                <ChevronRight className="size-4 rtl:rotate-180" strokeWidth={1.75} aria-hidden />
              </button>
            </span>
          )}
      </div>
      <div
        onPointerEnter={hold}
        onPointerLeave={release}
        onTouchStart={hold}
        onTouchEnd={release}
        onFocus={hold}
        onBlur={release}
        className="grid grid-flow-dense auto-rows-[180px] grid-cols-2 gap-3 md:auto-rows-[210px] md:grid-cols-4 md:gap-4">
        {shown.map((tile, i) => (
          <LiveTile key={tile.href} tile={tile} live={live.includes(i) ? live.indexOf(i) : undefined} className={classes[i]} />
        ))}
      </div>
    </section>
  );
}

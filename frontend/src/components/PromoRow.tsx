"use client";

import { TicketPercent } from "lucide-react";
import Link from "next/link";
import { useTranslations } from "next-intl";
import { useFormat } from "@/lib/format";
import type { Promo } from "@/lib/types";
import { PromoPeriod } from "./PromoPeriod";

/** Kartu mendatar: gambar di sisi awal, isi di sampingnya. */
function PromoCard({ promo }: { promo: Promo }) {
  const t = useTranslations("promo");
  const freeItem = useTranslations("addons");
  const f = useFormat();
  const image = promo.image_url || promo.spaces[0]?.image_url;
  return (
    <li className="w-[88%] shrink-0 snap-start sm:w-[30rem]">
      <Link href={`/promo/${promo.code}`} className="glass-panel flex h-full min-h-44 overflow-hidden transition-all duration-300 hover:bg-white/85 active:scale-[0.99] dark:hover:bg-zinc-900/75">
        <span className="relative grid w-32 shrink-0 place-items-center bg-brand text-on-brand sm:w-44">
          <TicketPercent className="size-10" strokeWidth={1.5} aria-hidden />
          {/* URL media berasal dari provider (domain bebas), jadi tidak lewat optimizer next/image. */}
          {image && <img src={image} alt="" loading="lazy" className="absolute inset-0 size-full object-cover" />}
          <span className="absolute start-2 top-2 rounded-full bg-white px-3 py-1 text-sm font-semibold text-ink shadow-sm">{[promo.discount_percent > 0 && t("off", { percent: f.percent(promo.discount_percent) }), promo.free_addon_name && freeItem("freeItem", { name: promo.free_addon_name })].filter(Boolean).join(" + ")}</span>
        </span>
        <span className="grid min-w-0 flex-1 content-between gap-2 p-4">
          <span className="grid gap-1">
            <span dir="auto" className="line-clamp-2 text-lg font-semibold">
              {promo.name}
            </span>
            <span className="truncate text-sm text-zinc-600 dark:text-zinc-300">
              {promo.spaces[0].title}
              {promo.spaces.length > 1 && ` ${t("moreSpaces", { count: promo.spaces.length - 1 })}`}
            </span>
          </span>
          <span className="grid gap-1 text-sm">
            <bdi className="w-fit rounded-xl border border-dashed border-zinc-500/60 px-3 py-1 font-semibold tracking-wide">{promo.code}</bdi>
            <PromoPeriod promo={promo} />
          </span>
        </span>
      </Link>
    </li>
  );
}

/** Satu baris promo yang digeser ke samping. */
export function PromoRow({ title, promos }: { title: string; promos: Promo[] }) {
  if (promos.length === 0) return null;
  return (
    <section className="grid grid-cols-1 gap-4">
      <h2>{title}</h2>
      <ul className="-mx-3 flex snap-x scroll-px-3 gap-4 overflow-x-auto px-3 pb-3 sm:-mx-6 sm:scroll-px-6 sm:px-6 xl:mx-0 xl:scroll-px-0 xl:px-0">
        {promos.map((p) => (
          <PromoCard key={p.code} promo={p} />
        ))}
      </ul>
    </section>
  );
}

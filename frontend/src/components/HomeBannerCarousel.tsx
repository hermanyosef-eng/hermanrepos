"use client";

import { ChevronLeft, ChevronRight } from "lucide-react";
import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { useEffect, useRef, useState, type FocusEvent, type ReactNode, type TouchEvent } from "react";
import { directionOf, type AppLocale } from "@/i18n/config";
import { isExpired } from "@/lib/banners";
import type { Banner } from "@/lib/types";

const INTERVAL = 5000;
/** Geseran jari sependek ini masih dianggap ketukan. */
const SWIPE = 40;
/** setTimeout tidak bisa menunggu lebih dari sekitar 24 hari. */
const MAX_DELAY = 2 ** 31 - 1;

/** Banner promo di atas halaman utama. Bergeser sendiri kecuali kursor atau fokus sedang di dalamnya, atau tab tidak dilihat. */
export function HomeBannerCarousel({ banners: all }: { banners: Banner[] }) {
  const t = useTranslations("banners");
  const rtl = directionOf(useLocale() as AppLocale) === "rtl";
  const banners = useUnexpired(all);
  const [index, setCurrent] = useState(0);
  const [hovered, setHovered] = useState(false);
  const [focused, setFocused] = useState(false);
  const still = useStill();
  const touchX = useRef<number | null>(null);
  const count = banners.length;
  const current = Math.min(index, count - 1); // Banner terakhir bisa kedaluwarsa saat sedang tampil.
  const paused = hovered || focused || still;

  useEffect(() => {
    if (paused || count < 2) return;
    const timer = setTimeout(() => setCurrent((i) => (i + 1) % count), INTERVAL);
    return () => clearTimeout(timer);
  }, [current, paused, count]);

  if (count === 0) return null;
  const move = (step: number) => setCurrent((i) => (i + step + count) % count);

  function swipe(e: TouchEvent) {
    const distance = e.changedTouches[0].clientX - (touchX.current ?? e.changedTouches[0].clientX);
    touchX.current = null;
    if (count > 1 && Math.abs(distance) >= SWIPE) move(distance < 0 === rtl ? -1 : 1);
  }

  return (
    <section
      aria-roledescription="carousel"
      aria-label={t("label")}
      className="group relative mb-6 overflow-hidden rounded-[28px] bg-white/70 dark:bg-zinc-900/70 shadow-[0_12px_40px_rgba(0,0,0,0.06)] dark:shadow-[0_16px_48px_rgba(0,0,0,0.45)]"
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
      // Hanya fokus keyboard; klik mouse di panah tidak boleh menghentikan geseran selamanya.
      onFocus={(e: FocusEvent) => setFocused(e.target.matches(":focus-visible"))}
      onBlur={() => setFocused(false)}
      onTouchStart={(e) => void (touchX.current = e.touches[0].clientX)}
      onTouchEnd={swipe}
    >
      <ul
        aria-live={paused ? "polite" : "off"}
        className="flex touch-pan-y transition-transform duration-500 ease-out"
        // Pada bahasa Arab slide berikutnya ada di sebelah kiri.
        style={{ transform: `translateX(${current * (rtl ? 100 : -100)}%)` }}
      >
        {banners.map((b, i) => (
          <li
            key={b.id}
            aria-roledescription="slide"
            aria-hidden={i !== current}
            inert={i !== current}
            className="w-full shrink-0"
          >
            <Slide banner={b}>
              <img
                src={b.image_url}
                alt={b.title}
                width={b.image_width}
                height={b.image_height}
                // Slide berikutnya dimuat lebih dulu, sisanya menunggu giliran.
                loading={i === current || i === (current + 1) % count ? "eager" : "lazy"}
                fetchPriority={i === 0 ? "high" : "auto"}
                draggable={false}
                className="aspect-[3/1] w-full object-cover lg:aspect-[4/1]"
              />
              {/* Di ponsel tulisan di dalam gambar terlalu kecil, jadi judulnya ditulis lagi di bawahnya. */}
              <p aria-hidden dir="auto" className="line-clamp-2 px-5 pt-3 font-semibold text-balance sm:hidden">
                {b.title}
              </p>
            </Slide>
          </li>
        ))}
      </ul>
      {count > 1 && (
        <>
          <Arrow label={t("previous")} side="start-4" icon={<ChevronLeft className="size-5 rtl:rotate-180" strokeWidth={1.75} aria-hidden />} onClick={() => move(-1)} />
          <Arrow label={t("next")} side="end-4" icon={<ChevronRight className="size-5 rtl:rotate-180" strokeWidth={1.75} aria-hidden />} onClick={() => move(1)} />
          <div className="mx-auto flex w-fit px-1.5 py-2 sm:glass-pill sm:absolute sm:inset-x-0 sm:bottom-3 sm:py-0">
            {banners.map((b, i) => (
              <button
                key={b.id}
                type="button"
                aria-label={t("goTo", { number: i + 1, title: b.title })}
                aria-current={i === current}
                onClick={() => setCurrent(i)}
                className="group/dot grid h-11 min-w-11 place-items-center rounded-full"
              >
                <span className="h-2 w-2 rounded-full bg-zinc-500 transition-all duration-300 group-aria-[current=true]/dot:w-5 group-aria-[current=true]/dot:bg-brand dark:bg-zinc-400" />
              </button>
            ))}
          </div>
        </>
      )}
    </section>
  );
}

function Slide({ banner, children }: { banner: Banner; children: ReactNode }) {
  const style = "block w-full -outline-offset-4";
  if (!banner.link_url) return <div className={`${style} cursor-default`}>{children}</div>;
  if (banner.open_in_new_tab) {
    return (
      <a href={banner.link_url} target="_blank" rel="noopener noreferrer" className={style}>
        {children}
      </a>
    );
  }
  return (
    <Link href={banner.link_url} className={style}>
      {children}
    </Link>
  );
}

function Arrow({ label, side, icon, onClick }: { label: string; side: string; icon: ReactNode; onClick: () => void }) {
  return (
    <button
      type="button"
      aria-label={label}
      onClick={onClick}
      className={`glass-pill absolute top-1/2 grid size-11 -translate-y-1/2 place-items-center opacity-0 transition-all duration-300 group-hover:opacity-100 focus-visible:opacity-100 active:scale-[0.98] max-md:hidden pointer-coarse:hidden ${side}`}
    >
      {icon}
    </button>
  );
}

/** Membuang banner yang kedaluwarsa saat komponen dipasang, lalu lagi tepat ketika banner berikutnya berakhir. */
function useUnexpired(banners: Banner[]) {
  const [now, setNow] = useState(0); // Render pertama harus sama dengan hasil server.
  useEffect(() => {
    const time = Date.now();
    setNow(time);
    const ends = banners.flatMap((b) => (b.ends_at ? [Date.parse(b.ends_at)] : [])).filter((end) => end > time);
    if (ends.length === 0) return;
    const timer = setTimeout(() => setNow(Date.now()), Math.min(...ends, time + MAX_DELAY) - time);
    return () => clearTimeout(timer);
  }, [banners, now]);
  return banners.filter((b) => !isExpired(b, now));
}

/** true kalau tab sedang tidak dilihat, atau pengunjung meminta animasi dikurangi di sistemnya. */
function useStill() {
  const [still, setStill] = useState(false);
  useEffect(() => {
    const motion = window.matchMedia?.("(prefers-reduced-motion: reduce)");
    const update = () => setStill(document.hidden || (motion?.matches ?? false));
    update();
    document.addEventListener("visibilitychange", update);
    return () => document.removeEventListener("visibilitychange", update);
  }, []);
  return still;
}

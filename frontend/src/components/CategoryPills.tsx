"use client";

import { ChevronLeft, ChevronRight } from "lucide-react";
import { useTranslations } from "next-intl";
import { useEffect, useRef, useState } from "react";
import { categoryStyle } from "@/lib/categories";
import type { Category } from "@/lib/types";
import { useCategoryName } from "@/lib/useCategoryName";

interface Props {
  categories: Category[];
  /** Slug terpilih; kosong berarti semua kategori. */
  value: string;
  onChange: (slug: string) => void;
  className?: string;
}

// --edge: ruang untuk tombol geser. Chip sudah hilang sebelum sampai ke bawah tombolnya.
const EDGE = "var(--edge)";
const FADE = `calc(${EDGE} + 48px)`;

/** Sisi mana yang masih menyimpan chip di luar layar. Kiri dan kanan fisik, jadi sama untuk LTR dan RTL. */
function useHiddenSides(categories: Category[]) {
  const ref = useRef<HTMLDivElement>(null);
  const [hidden, setHidden] = useState({ left: false, right: false });

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const measure = () => {
      const max = el.scrollWidth - el.clientWidth;
      // Di RTL scrollLeft bernilai 0 di ujung kanan, lalu negatif ke kiri.
      const fromLeft = getComputedStyle(el).direction === "rtl" ? max + el.scrollLeft : el.scrollLeft;
      const next = { left: fromLeft > 1, right: max - fromLeft > 1 };
      setHidden((now) => (now.left === next.left && now.right === next.right ? now : next));
    };
    // Lebar chip ikut berubah saat bahasa diganti atau font selesai dimuat.
    const observer = new ResizeObserver(measure);
    observer.observe(el);
    for (const chip of el.children) observer.observe(chip);
    el.addEventListener("scroll", measure, { passive: true });
    measure();
    return () => {
      observer.disconnect();
      el.removeEventListener("scroll", measure);
    };
  }, [categories]);

  return { ref, hidden };
}

/** Chip kategori. Yang aktif memakai warna penuh kategorinya, sisanya hanya ikon yang berwarna. */
export function CategoryPills({ categories, value, onChange, className = "" }: Props) {
  const t = useTranslations();
  const categoryName = useCategoryName();
  const { ref, hidden } = useHiddenSides(categories);
  const mask =
    hidden.left || hidden.right
      ? `linear-gradient(to right, ${hidden.left ? `transparent ${EDGE}, #000 ${FADE}` : "#000 0"}, ${hidden.right ? `#000 calc(100% - ${FADE}), transparent calc(100% - ${EDGE})` : "#000 100%"})`
      : undefined;
  const scroll = (side: -1 | 1) => ref.current?.scrollBy({ left: side * ref.current.clientWidth * 0.6 });

  return (
    <div className="relative">
      <div
        ref={ref}
        role="group"
        aria-label={t("categories.label")}
        style={{ maskImage: mask }}
        className={`no-scrollbar flex scroll-px-12 gap-2 [--edge:0px] pointer-fine:scroll-px-24 pointer-fine:[--edge:36px] overflow-x-auto scroll-smooth pt-1 pb-4 motion-reduce:scroll-auto ${className}`}
      >
        {[{ slug: "", name: t("common.all") }, ...categories].map((c) => {
          const { icon: Icon, solid, text } = categoryStyle(c.slug);
          const active = value === c.slug;
          return (
            <button
              key={c.slug}
              type="button"
              aria-pressed={active}
              onClick={(e) => {
                e.currentTarget.scrollIntoView?.({ block: "nearest", inline: "nearest" });
                onChange(c.slug);
              }}
              className={`flex shrink-0 items-center gap-2 rounded-full px-4 py-2 text-sm font-semibold whitespace-nowrap transition-all duration-300 active:scale-[0.98] ${
                active ? `border border-transparent ${solid}` : "glass-pill hover:bg-white/90 dark:hover:bg-white/15"
              }`}
            >
              <Icon strokeWidth={1.75} className={`size-4 shrink-0 ${active ? "" : text}`} aria-hidden />
              {categoryName(c.slug, c.name)}
            </button>
          );
        })}
      </div>
      {hidden.left && <ScrollButton side="left" onClick={() => scroll(-1)} />}
      {hidden.right && <ScrollButton side="right" onClick={() => scroll(1)} />}
    </div>
  );
}

/** Untuk mouse tanpa scroll horizontal. Sentuhan dan keyboard sudah bisa menggeser barisnya langsung. */
function ScrollButton({ side, onClick }: { side: "left" | "right"; onClick: () => void }) {
  const Icon = side === "left" ? ChevronLeft : ChevronRight;
  return (
    <button
      type="button"
      aria-hidden
      tabIndex={-1}
      onClick={onClick}
      style={{ [side]: 0 }}
      className="glass-pill absolute bottom-4 hidden size-[38px] place-items-center transition-all duration-300 hover:bg-white active:scale-[0.94] pointer-fine:grid dark:hover:bg-zinc-800"
    >
      <Icon className="size-4" strokeWidth={1.75} aria-hidden />
    </button>
  );
}

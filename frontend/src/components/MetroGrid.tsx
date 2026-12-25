import Link from "next/link";
import { useTranslations } from "next-intl";
import type { Highlight, LandingTile } from "@/lib/types";
import { SpaceTile } from "./SpaceTile";

// Ditulis utuh supaya Tailwind menemukannya saat build. Nilai span dibatasi 1-2 oleh space-service.
const COL: Record<number, string> = { 1: "col-span-1", 2: "col-span-2" };
const ROW: Record<number, string> = { 1: "row-span-1", 2: "row-span-2" };

interface Props {
  tiles: LandingTile[];
  highlights: Highlight[];
}

/** Grid 6 kolom (desktop), 4 (tablet), 2 (mobile). `dense` mengisi celah antar tile. */
export function MetroGrid({ tiles, highlights }: Props) {
  const t = useTranslations("landing");
  const highlight = highlights[0];
  return (
    <div className="grid auto-rows-[minmax(11rem,auto)] grid-flow-dense grid-cols-2 gap-3 sm:gap-4 md:grid-cols-4 lg:grid-cols-6">
      {tiles.map((t) => (
        <SpaceTile
          key={t.id}
          space={t.space}
          title={t.title_override}
          small={t.col_span === 1}
          className={`${COL[t.col_span] ?? COL[1]} ${ROW[t.row_span] ?? ROW[1]}`}
        />
      ))}

      {highlight && (
        <article className="glass-panel col-span-2 bg-gold/25 p-6 dark:bg-gold/15">
          <h2 dir="auto">{highlight.title}</h2>
          <p dir="auto" className="mt-2">{highlight.content}</p>
        </article>
      )}

      <Link
        href="/auth?mode=register&role=PROVIDER"
        className="col-span-2 flex flex-col gap-6 md:col-span-4 justify-between rounded-[28px] bg-brand p-6 text-on-brand shadow-[0_12px_40px_rgba(0,0,0,0.06)] hover:bg-brand-hover transition-all duration-300 active:scale-[0.98]"
      >
        <span className="text-lg font-semibold tracking-[-0.02em]">{t("hostTitle")}</span>
        <span>{t("hostBody")}</span>
      </Link>
    </div>
  );
}

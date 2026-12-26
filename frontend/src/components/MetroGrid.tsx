import { useTranslations } from "next-intl";
import type { LandingTile, Space } from "@/lib/types";
import { OwnerCta } from "./OwnerCta";
import { SpaceTile } from "./SpaceTile";

// Ditulis utuh supaya Tailwind menemukannya saat build. Nilai span dibatasi 1-2 oleh space-service.
const COL: Record<number, string> = { 1: "col-span-1", 2: "col-span-2" };
const ROW: Record<number, string> = { 1: "row-span-1", 2: "row-span-2" };

interface Props {
  tiles: LandingTile[];
  /** Space dengan rating tertinggi, diurutkan backend. */
  highlights: Space[];
}

/** Grid 6 kolom (desktop), 4 (tablet), 2 (mobile). `dense` mengisi celah antar tile. */
export function MetroGrid({ tiles, highlights }: Props) {
  const t = useTranslations("landing");
  const top = new Set(highlights.map((s) => s.id));
  return (
    <>
      {highlights.length > 0 && (
        <section aria-labelledby="top-rated" className="mb-6 grid gap-3 sm:mb-8 sm:gap-4">
          <h2 id="top-rated">{t("topRated")}</h2>
          <div className="grid gap-3 sm:auto-rows-[15rem] sm:grid-cols-2 sm:gap-4 lg:grid-cols-3">
            {highlights.map((s) => (
              <SpaceTile key={s.id} space={s} />
            ))}
          </div>
        </section>
      )}
      <div className="grid auto-rows-[minmax(11rem,auto)] grid-flow-dense grid-cols-2 gap-3 sm:gap-4 md:grid-cols-4 lg:grid-cols-6">
        {tiles.filter((tile) => !top.has(tile.space.id)).map((tile) => (
          <SpaceTile
            key={tile.id}
            space={tile.space}
            title={tile.title_override}
            small={tile.col_span === 1}
            className={`${COL[tile.col_span] ?? COL[1]} ${ROW[tile.row_span] ?? ROW[1]}`}
          />
        ))}

        <OwnerCta />
      </div>
    </>
  );
}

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
  booked?: Space[];
  visited?: Space[];
}

/** Sematan admin, lalu tiga sorotan berfoto besar. Satu space hanya muncul di satu sorotan. */
export function MetroGrid({ tiles, highlights, booked = [], visited = [] }: Props) {
  const t = useTranslations("landing");
  const shown = new Set<string>();
  const take = (list: Space[]) => {
    const out = list.filter((s) => !shown.has(s.id)).slice(0, 3);
    out.forEach((s) => shown.add(s.id));
    return out;
  };
  const sections = [
    { id: "most-booked", title: t("booked"), spaces: take(booked) },
    { id: "most-visited", title: t("visited"), spaces: take(visited) },
    { id: "top-rated", title: t("topRated"), spaces: take(highlights) },
  ];
  // Yang disematkan admin selalu tampil; tile yang sudah ada di sorotan tidak diulang.
  return (
    <>
      <div className="grid auto-rows-[minmax(13rem,auto)] grid-flow-dense grid-cols-2 gap-3 sm:auto-rows-[minmax(17rem,auto)] sm:gap-4 md:grid-cols-4">
        {tiles.filter((tile) => !shown.has(tile.space.id)).map((tile) => (
          <SpaceTile
            key={tile.id}
            space={tile.space}
            title={tile.title_override}
            small={tile.col_span === 1}
            className={`${COL[tile.col_span] ?? COL[1]} ${ROW[tile.row_span] ?? ROW[1]}`}
          />
        ))}
      </div>
      <OwnerCta />
      {sections.map(
        ({ id, title, spaces }) =>
          spaces.length > 0 && (
            <section key={id} aria-labelledby={id} className="grid gap-4">
              <h2 id={id}>{title}</h2>
              <div className="grid gap-3 sm:auto-rows-[17rem] sm:grid-cols-2 sm:gap-4 lg:grid-cols-4">
                {spaces.map((s, i) => (
                  <SpaceTile key={s.id} space={s} className={i === 0 ? "min-h-80 sm:col-span-2 sm:row-span-2" : "min-h-64 lg:row-span-2"} />
                ))}
              </div>
            </section>
          ),
      )}
    </>
  );
}

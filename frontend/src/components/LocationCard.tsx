import { useTranslations } from "next-intl";
import { fullAddress } from "@/lib/address";
import { mapsLink, spacePoint } from "@/lib/maps";
import type { Space } from "@/lib/types";
import { MapEmbed } from "./MapEmbed";

/** Lokasi di halaman detail. Tanpa koordinat petanya tidak ditampilkan, supaya tidak menunjuk tempat yang salah. */
export function LocationCard({ space }: { space: Space }) {
  const t = useTranslations("space");
  const point = spacePoint(space);
  return (
    <section aria-labelledby="lokasi" className="glass-panel mt-4 grid gap-4 p-6 sm:p-8">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 id="lokasi">{t("location")}</h2>
          <p dir="auto">{fullAddress(space)}</p>
        </div>
        <a href={mapsLink(space)} target="_blank" rel="noopener noreferrer" className="btn-quiet">
          {t("openMaps")}
        </a>
      </div>
      {point && <MapEmbed point={point} title={t("mapTitle", { title: space.title })} />}
    </section>
  );
}

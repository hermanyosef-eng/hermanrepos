import { getLocale, getTranslations } from "next-intl/server";
import { Ecosystem } from "@/components/Ecosystem";
import { HomeBannerCarousel } from "@/components/HomeBannerCarousel";
import { Mosaic, type MosaicSpace } from "@/components/Mosaic";
import { RegionBadge, RegionNotice } from "@/components/Region";
import { api } from "@/lib/api";
import { eventWhen, getEvents } from "@/lib/events";
import type { Banner, LandingTile, Space } from "@/lib/types";
import { getRegion, visitorApi } from "@/lib/visitor";

// Isi grid diatur admin, jadi dirender per request.
export const dynamic = "force-dynamic";

interface Work {
  slug: string;
  name: string;
  media_url: string;
  caption: string;
}

export default async function LandingPage() {
  const [region, banners, tiles, highlights, popular, works, events, t, search, locale] = await Promise.all([
    getRegion(),
    api<Banner[]>("/banners/active").catch(() => []),
    visitorApi<LandingTile[]>("/landing/tiles").catch(() => null),
    visitorApi<Space[]>("/highlights").catch(() => []),
    visitorApi<{ booked: Space[]; visited: Space[] }>("/highlights/popular").catch(() => null),
    api<Work[]>("/talents/showcase").catch(() => []),
    getEvents({ perPage: 4 }),
    getTranslations("landing"),
    getTranslations("search"),
    getLocale(),
  ]);
  // Sematan admin dulu, lalu yang terlaris, paling dilihat, dan rating tertinggi; tiap space sekali saja.
  const spaces = new Map<string, MosaicSpace>();
  for (const tile of tiles ?? []) spaces.set(tile.space.id, { space: tile.space, title: tile.title_override });
  for (const space of [...(popular?.booked ?? []), ...(popular?.visited ?? []), ...(highlights ?? [])]) {
    if (!spaces.has(space.id)) spaces.set(space.id, { space });
  }
  const talents = (Array.isArray(works) ? works : []).map((w) => ({ href: `/talent/${w.slug}`, images: [w.media_url], title: w.name, subtitle: w.caption }));
  const upcoming = (events?.events ?? []).map((e) => ({ href: `/events/${e.slug}`, images: e.image ? [e.image] : [], title: e.title, subtitle: [eventWhen(e, locale), e.city].filter(Boolean).join(" · ") }));
  return (
    // Satu wadah untuk seluruh halaman, supaya tepi kiri dan kanan semua bagian sejajar.
    <div className="mx-auto w-full max-w-7xl xl:px-6">
      <HomeBannerCarousel banners={banners} />
      <header className="grid min-w-0 grid-cols-1 justify-items-center gap-3 pt-4 pb-6 text-center sm:pt-8">
        <h1>{search("heading")}</h1>
        <RegionBadge region={region} />
        {region?.supported === false && <RegionNotice region={region} className="mx-auto" />}
      </header>
      <div className="grid grid-cols-1 gap-10">
        <Mosaic spaces={[...spaces.values()]} talents={talents} events={upcoming} />
        {tiles === null && (
          <p role="status" className="glass-panel p-5">
            {t("failed")}
          </p>
        )}
        <Ecosystem />
      </div>
    </div>
  );
}

import Link from "next/link";
import { getLocale, getTranslations } from "next-intl/server";
import { HomeBannerCarousel } from "@/components/HomeBannerCarousel";
import { HomeCategories } from "@/components/HomeCategories";
import { HomePromos } from "@/components/HomePromos";
import { HomeEvents, HomeTalents, type Work } from "@/components/HomeShowcase";
import { MetroGrid } from "@/components/MetroGrid";
import { RegionBadge, RegionNotice } from "@/components/Region";
import { api } from "@/lib/api";
import { getCategories } from "@/lib/categories";
import { getEvents } from "@/lib/events";
import type { Banner, LandingTile, Space } from "@/lib/types";
import { getRegion, visitorApi } from "@/lib/visitor";

// Isi grid diatur admin, jadi dirender per request.
export const dynamic = "force-dynamic";

export default async function LandingPage() {
  const [region, banners, tiles, highlights, popular, works, events, categories, t, search, locale] = await Promise.all([
    getRegion(),
    api<Banner[]>("/banners/active").catch(() => []),
    visitorApi<LandingTile[]>("/landing/tiles").catch(() => null),
    visitorApi<Space[]>("/highlights").catch(() => []),
    visitorApi<{ booked: Space[]; visited: Space[] }>("/highlights/popular").catch(() => null),
    api<Work[]>("/talents/showcase").catch(() => []),
    getEvents({ perPage: 4 }),
    getCategories(true).catch(() => []),
    getTranslations("landing"),
    getTranslations("search"),
    getLocale(),
  ]);
  return (
    <>
      <HomeBannerCarousel banners={banners} />
      <header className="grid min-w-0 grid-cols-1 justify-items-center gap-3 pt-4 pb-8 text-center sm:pt-10">
        <h1>{search("heading")}</h1>
        <RegionBadge region={region} />
        {region?.supported === false ? (
          <RegionNotice region={region} className="mx-auto" />
        ) : (
          <>
            <div className="w-full min-w-0">
              <HomeCategories categories={categories} />
            </div>
            <Link href="/explore" className="btn min-h-11 px-6">
              {t("explore")}
            </Link>
          </>
        )}
      </header>
      <div className="grid gap-10">
        <HomePromos />
        <MetroGrid tiles={tiles ?? []} highlights={highlights ?? []} booked={popular?.booked ?? []} visited={popular?.visited ?? []} />
        {tiles === null && (
          <p role="status" className="glass-panel p-5">
            {t("failed")}
          </p>
        )}
        <HomeTalents works={Array.isArray(works) ? works : []} />
        <HomeEvents events={events?.events ?? []} locale={locale} />
      </div>
    </>
  );
}

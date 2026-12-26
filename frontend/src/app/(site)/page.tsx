import { useTranslations } from "next-intl";
import { HomeBannerCarousel } from "@/components/HomeBannerCarousel";
import { HomeSearch } from "@/components/HomeSearch";
import { MetroGrid } from "@/components/MetroGrid";
import { api } from "@/lib/api";
import { getCategories } from "@/lib/categories";
import type { Banner, Highlight, LandingTile } from "@/lib/types";
import { getRegion, visitorApi } from "@/lib/visitor";

// Isi grid diatur admin, jadi dirender per request.
export const dynamic = "force-dynamic";

export default async function LandingPage() {
  const [region, banners, tiles, highlights, categories] = await Promise.all([
    getRegion(),
    api<Banner[]>("/banners/active").catch(() => []),
    visitorApi<LandingTile[]>("/landing/tiles").catch(() => null),
    api<Highlight[]>("/highlights").catch(() => []),
    getCategories(true).catch(() => []),
  ]);
  return (
    <>
      <HomeBannerCarousel banners={banners} />
      <HomeSearch region={region} categories={categories}>
        <MetroGrid tiles={tiles ?? []} highlights={highlights} />
        {tiles === null && (
          <p role="status" className="glass-panel mt-4 p-5">
            <LoadFailed />
          </p>
        )}
      </HomeSearch>
    </>
  );
}

function LoadFailed() {
  return useTranslations("landing")("failed");
}

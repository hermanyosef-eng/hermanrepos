import { getCategories } from "@/lib/categories";
import { fromParams } from "@/lib/exploreFilters";
import { titled } from "@/lib/meta";
import type { City } from "@/lib/types";
import { getRegion, visitorApi } from "@/lib/visitor";
import { ExploreClient } from "./ExploreClient";

export const generateMetadata = titled("explore");

export default async function ExplorePage({ searchParams }: { searchParams: Promise<Record<string, string | string[] | undefined>> }) {
  const [params, region, categories, cities] = await Promise.all([
    searchParams,
    getRegion(),
    getCategories().catch(() => []),
    visitorApi<City[]>("/cities").catch(() => []),
  ]);
  return <ExploreClient region={region} categories={categories} cities={cities} initial={fromParams(params, cities)} />;
}

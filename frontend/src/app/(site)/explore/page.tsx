import { api } from "@/lib/api";
import { fromParams } from "@/lib/exploreFilters";
import { titled } from "@/lib/meta";
import type { Category, City } from "@/lib/types";
import { getRegion, visitorApi } from "@/lib/visitor";
import { ExploreClient } from "./ExploreClient";

export const generateMetadata = titled("explore");

export default async function ExplorePage({ searchParams }: { searchParams: Promise<Record<string, string | string[] | undefined>> }) {
  const [params, region, categories, cities] = await Promise.all([
    searchParams,
    getRegion(),
    api<Category[]>("/categories").catch(() => []),
    visitorApi<City[]>("/cities").catch(() => []),
  ]);
  return <ExploreClient region={region} categories={categories} cities={cities} initial={fromParams(params, cities)} />;
}

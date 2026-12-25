import { api } from "@/lib/api";
import { fromParams } from "@/lib/exploreFilters";
import { titled } from "@/lib/meta";
import type { Category, City } from "@/lib/types";
import { ExploreClient } from "./ExploreClient";

export const generateMetadata = titled("explore");

export default async function ExplorePage({ searchParams }: { searchParams: Promise<Record<string, string | string[] | undefined>> }) {
  const [params, categories, cities] = await Promise.all([
    searchParams,
    api<Category[]>("/categories").catch(() => []),
    api<City[]>("/cities").catch(() => []),
  ]);
  return <ExploreClient categories={categories} cities={cities} initial={fromParams(params, cities)} />;
}

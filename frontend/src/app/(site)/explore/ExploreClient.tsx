"use client";

import { RotateCcw, SlidersHorizontal } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { useTranslations } from "next-intl";
import { CategoryPills } from "@/components/CategoryPills";
import { FormError } from "@/components/FormError";
import { RegionBadge, RegionNotice } from "@/components/Region";
import { useRegionConfig } from "@/components/RegionConfig";
import { appendSpaces, MoreSpaces } from "@/components/MoreSpaces";
import { SpaceTile } from "@/components/SpaceTile";
import { apiPage, toApiError, type ApiError } from "@/lib/api";
import { EMPTY_FILTERS, isFiltered, toQuery, type Filters } from "@/lib/exploreFilters";
import type { Category, City, Region, Space } from "@/lib/types";
import { FilterPanel } from "./FilterPanel";
import { SearchBar } from "./SearchBar";
import { TalentTabs } from "@/components/TalentTabs";

/** Jeda untuk ketikan dan slider, supaya tidak ada request di setiap huruf atau geseran. */
const TYPING_DELAY = 300;

interface Props {
  /** null kalau GET /geo/me tidak terjawab. */
  region: Region | null;
  categories: Category[];
  cities: City[];
  initial: Filters;
}

export function ExploreClient(props: Props) {
  const t = useTranslations("explore");
  return (
    <>
      <div className="mt-4">
        <TalentTabs current="spaces" />
      </div>
      <div className="mt-4 mb-5 flex flex-wrap items-center gap-x-4 gap-y-2">
        <h1>{t("title")}</h1>
        <RegionBadge region={props.region} />
      </div>
      {props.region?.supported === false ? <RegionNotice region={props.region} /> : <Results {...props} />}
    </>
  );
}

function Results({ region, categories, cities, initial }: Props) {
  const t = useTranslations("explore");
  const { currency: home } = useRegionConfig();
  const [filters, setFilters] = useState(initial);
  const [spaces, setSpaces] = useState<Space[] | null>(null);
  const [found, setFound] = useState({ query: "", total: 0 });
  const [error, setError] = useState<ApiError | null>(null);
  const [loading, setLoading] = useState(true);
  const delay = useRef(0);
  const [panel, setPanel] = useState(false);
  // Jumlah filter yang tersembunyi di panel, supaya tetap kelihatan saat panel ditutup.
  const hidden = [filters.min_duration, filters.min_capacity, filters.min_price || filters.max_price].filter(Boolean).length;

  function set(patch: Partial<Filters>, wait = 0) {
    delay.current = wait;
    setFilters((f) => ({ ...f, ...patch }));
  }
  const setSlowly = (patch: Partial<Filters>) => set(patch, TYPING_DELAY);

  useEffect(() => {
    const ctrl = new AbortController();
    const query = toQuery(filters);
    const timer = setTimeout(() => {
      window.history.replaceState(null, "", query.size ? `?${query}` : window.location.pathname);
      setLoading(true);
      apiPage<Space>(`/spaces?${query}`, { signal: ctrl.signal })
        .then(({ items, total }) => {
          if (ctrl.signal.aborted) return;
          setSpaces(items);
          setFound({ query: String(query), total });
          setError(null);
          setLoading(false);
        })
        .catch((err: unknown) => {
          if (ctrl.signal.aborted) return;
          setError(toApiError(err));
          setLoading(false);
        });
    }, delay.current);
    return () => {
      clearTimeout(timer);
      ctrl.abort();
    };
  }, [filters]);

  return (
    <>
      <SearchBar filters={filters} cities={cities} onType={setSlowly} onPick={set} />
      <div className="mt-3 flex items-start gap-2">
        <div className="min-w-0 flex-1">
          <CategoryPills categories={categories} value={filters.category} onChange={(category) => set({ category })} className="px-1" />
        </div>
        <button type="button" aria-expanded={panel} onClick={() => setPanel(!panel)} className="glass-pill mt-1 flex min-h-9 shrink-0 items-center gap-2 px-4 py-2 text-sm font-semibold transition-all duration-300 hover:bg-white/90 aria-expanded:bg-brand aria-expanded:text-on-brand dark:hover:bg-white/15">
          <SlidersHorizontal className="size-4" strokeWidth={1.75} aria-hidden />
          {t("filters")}
          {hidden > 0 && <span className="grid size-5 place-items-center rounded-full bg-brand text-xs text-on-brand">{hidden}</span>}
        </button>
      </div>
      {panel && <FilterPanel filters={filters} currency={region?.currency || home} onChange={setSlowly} />}

      <div className="mt-3 mb-4 flex min-h-11 flex-wrap items-center justify-between gap-3">
        <p role="status" className="font-semibold">
          {!error && (spaces ? (found.total > spaces.length ? t("showingOf", { count: spaces.length, total: found.total }) : t("showing", { count: spaces.length })) : t("loading"))}
        </p>
        <button type="button" className="btn-quiet gap-2 text-sm" disabled={!isFiltered(filters)} onClick={() => set(EMPTY_FILTERS)}>
          <RotateCcw className="size-4 rtl:-scale-x-100" strokeWidth={1.75} aria-hidden />
          {t("reset")}
        </button>
      </div>

      <FormError error={error} />
      {!error && spaces?.length === 0 && <p className="glass-panel p-6">{t("empty")}</p>}
      {!error && spaces && spaces.length > 0 && (
        <div aria-busy={loading} className="grid gap-4 transition-opacity duration-300 aria-busy:opacity-60 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
          {spaces.map((s) => (
            <SpaceTile key={s.id} space={s} className="aspect-[4/5]" />
          ))}
        </div>
      )}
      {!error && !loading && spaces && (
        <MoreSpaces key={found.query} query={found.query} shown={spaces.length} total={found.total} onLoaded={(next) => setSpaces(appendSpaces(spaces, next))} />
      )}
    </>
  );
}

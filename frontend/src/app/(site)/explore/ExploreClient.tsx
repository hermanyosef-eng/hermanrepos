"use client";

import { RotateCcw } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { useTranslations } from "next-intl";
import { CategoryPills } from "@/components/CategoryPills";
import { FormError } from "@/components/FormError";
import { SpaceTile } from "@/components/SpaceTile";
import { api, toApiError, type ApiError } from "@/lib/api";
import { currencyOf, EMPTY_FILTERS, isFiltered, toQuery, type Filters } from "@/lib/exploreFilters";
import type { Category, City, Space } from "@/lib/types";
import { FilterPanel } from "./FilterPanel";
import { SearchBar } from "./SearchBar";

/** Jeda untuk ketikan dan slider, supaya tidak ada request di setiap huruf atau geseran. */
const TYPING_DELAY = 300;

export function ExploreClient({ categories, cities, initial }: { categories: Category[]; cities: City[]; initial: Filters }) {
  const t = useTranslations("explore");
  const [filters, setFilters] = useState(initial);
  const [spaces, setSpaces] = useState<Space[] | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [loading, setLoading] = useState(true);
  const delay = useRef(0);

  function set(patch: Partial<Filters>, wait = 0) {
    delay.current = wait;
    setFilters((f) => ({ ...f, ...patch }));
  }
  const setSlowly = (patch: Partial<Filters>) => set(patch, TYPING_DELAY);

  /** Rentang harga dikosongkan kalau mata uangnya berganti, karena angkanya tidak dikonversi. */
  function pick(patch: Partial<Filters>) {
    const changed = currencyOf({ ...filters, ...patch }, cities) !== currencyOf(filters, cities);
    set(changed ? { ...patch, min_price: 0, max_price: 0 } : patch);
  }

  useEffect(() => {
    const ctrl = new AbortController();
    const query = toQuery(filters);
    const timer = setTimeout(() => {
      window.history.replaceState(null, "", query.size ? `?${query}` : window.location.pathname);
      setLoading(true);
      api<Space[]>(`/spaces?${query}`, { signal: ctrl.signal })
        .then((list) => {
          if (ctrl.signal.aborted) return;
          setSpaces(list);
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
      <h1 className="mt-4 mb-5">{t("title")}</h1>
      <SearchBar filters={filters} cities={cities} onType={setSlowly} onPick={pick} />
      <CategoryPills categories={categories} value={filters.category} onChange={(category) => set({ category })} className="-mx-3 mt-4 px-3 sm:mx-0 sm:px-1" />
      <FilterPanel filters={filters} currency={currencyOf(filters, cities)} onChange={setSlowly} />

      <div className="mt-6 mb-4 flex min-h-11 flex-wrap items-center justify-between gap-3">
        <p role="status" className="font-semibold">
          {!error && (spaces ? t("showing", { count: spaces.length }) : t("loading"))}
        </p>
        <button type="button" className="btn-quiet gap-2 text-sm" disabled={!isFiltered(filters)} onClick={() => set(EMPTY_FILTERS)}>
          <RotateCcw className="size-4 rtl:-scale-x-100" strokeWidth={1.75} aria-hidden />
          {t("reset")}
        </button>
      </div>

      <FormError error={error} />
      {!error && spaces?.length === 0 && <p className="glass-panel p-6">{t("empty")}</p>}
      {!error && spaces && spaces.length > 0 && (
        <div aria-busy={loading} className="grid gap-4 transition-opacity duration-300 aria-busy:opacity-60 sm:grid-cols-2 lg:grid-cols-3">
          {spaces.map((s) => (
            <SpaceTile key={s.id} space={s} className="h-64" />
          ))}
        </div>
      )}
    </>
  );
}
